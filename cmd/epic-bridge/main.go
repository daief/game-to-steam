//go:build windows

// epic-bridge launches games from Steam without opening a console.
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"slices"
	"time"

	"game-to-steam/internal/bridge"
	"game-to-steam/internal/epic"
	"game-to-steam/internal/epicauth"
	"game-to-steam/internal/model"
	"game-to-steam/internal/storage"
	"game-to-steam/internal/system"
	"golang.org/x/sys/windows"
)

// Reuse an invoking terminal for CLI commands without allocating a window in Steam.
// Go initializes its standard files before AttachConsole, so refresh missing handles.
func attachTerminal() {
	attach := windows.NewLazySystemDLL("kernel32.dll").NewProc("AttachConsole")
	if ok, _, _ := attach.Call(uintptr(^uint32(0))); ok == 0 { // ATTACH_PARENT_PROCESS
		return
	}
	for _, stream := range []struct {
		file **os.File
		id   uint32
		name string
	}{
		{&os.Stdin, windows.STD_INPUT_HANDLE, "stdin"},
		{&os.Stdout, windows.STD_OUTPUT_HANDLE, "stdout"},
		{&os.Stderr, windows.STD_ERROR_HANDLE, "stderr"},
	} {
		if _, err := windows.GetFileType(windows.Handle((*stream.file).Fd())); err == nil {
			continue
		}
		if h, err := windows.GetStdHandle(stream.id); err == nil {
			*stream.file = os.NewFile(uintptr(h), stream.name)
		}
	}
}

func main() {
	attachTerminal()
	if err := run(); err != nil {
		if _, writeErr := fmt.Fprintln(os.Stderr, "桥接失败：", err); writeErr != nil {
			message, _ := windows.UTF16PtrFromString(err.Error())
			title, _ := windows.UTF16PtrFromString("GameToSteam 启动失败")
			windows.MessageBox(0, message, title, windows.MB_ICONERROR|windows.MB_SETFOREGROUND)
		}
		os.Exit(1)
	}
}

func run() error {
	flags := flag.NewFlagSet("epic-bridge", flag.ContinueOnError)
	dir := flags.String("manifest-dir", epic.DefaultManifestPath(), "Epic 清单目录")
	id := flags.String("game", "", "Epic 游戏标识（用 --list 查看）")
	list := flags.Bool("list", false, "只读列出已安装游戏，不启动 Epic")
	launcher := flags.String("launcher", "", "EpicGamesLauncher.exe 路径；默认自动发现")
	watch := flags.String("watch-exe", "", "实际游戏 EXE 路径（可相对安装目录）；默认跟踪安装目录内与清单同名的 EXE")
	timeout := flags.Duration("startup-timeout", 5*time.Minute, "等待游戏出现的最长时间")
	grace := flags.Duration("exit-grace", 5*time.Second, "游戏进程消失后的宽限期")
	mode := flags.String("launch-mode", "launcher", "启动方式：launcher（默认）或 authenticated（实验性免启动器）")
	login := flags.Bool("auth-login", false, "浏览器独立登录桥接，不导入 Epic 客户端令牌")
	status := flags.Bool("auth-status", false, "显示桥接本地认证状态，不联网")
	forget := flags.Bool("auth-forget", false, "仅删除桥接本地认证，不注销官方 Epic")
	locale := flags.String("locale", "", "认证直启游戏语言；默认 Windows 用户语言")
	if err := flags.Parse(os.Args[1:]); err != nil {
		if err == flag.ErrHelp {
			return nil
		}
		return fmt.Errorf("启动参数无效，请检查 Steam 快捷方式的启动选项")
	}
	delimiter := slices.Index(os.Args[1:], "--") + 1
	if flags.NArg() != 0 && (*mode != "authenticated" || delimiter == 0 || !slices.Equal(flags.Args(), os.Args[delimiter+1:])) {
		return fmt.Errorf("游戏附加参数仅支持 authenticated 模式，放在 -- 之后；使用 --help 查看用法")
	}
	if *mode != "launcher" && *mode != "authenticated" {
		return fmt.Errorf("launch-mode 只能为 launcher 或 authenticated")
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	appDir, err := storage.DataDir()
	if err != nil {
		return err
	}
	store := epicauth.Store{Dir: filepath.Join(appDir, "bridge", "auth")}
	actions := 0
	for _, v := range []bool{*login, *status, *forget} {
		if v {
			actions++
		}
	}
	if actions > 1 || (actions > 0 && (*list || *id != "" || flags.NArg() != 0)) || (*list && flags.NArg() != 0) {
		return fmt.Errorf("认证操作不可互相组合或与游戏启动组合")
	}
	if actions > 0 {
		return authAction(ctx, appDir, store, *login, *status)
	}
	if !*list && *id == "" {
		return fmt.Errorf("请先运行 --list，再指定 --game 游戏标识")
	}
	games, warnings, err := epic.Scan(epic.ResolveManifestPath(system.NormalizePath(*dir)))
	if err != nil {
		return err
	}
	for _, warning := range warnings {
		fmt.Fprintln(os.Stderr, warning)
	}
	if *list {
		for _, g := range games {
			fmt.Printf("%s\n  --game %s\n  EXE: %s\n", g.Name, g.ID, g.Executable)
		}
		return nil
	}
	var selected model.Game
	for _, g := range games {
		if g.ID == *id {
			selected = g
			break
		}
	}
	if selected.ID == "" {
		return fmt.Errorf("游戏不在已安装清单中，请运行 --list 检查标识")
	}
	if *launcher == "" && *mode == "launcher" {
		*launcher = system.EpicLauncherPath()
	}
	*launcher = system.NormalizePath(*launcher)
	if *watch != "" {
		*watch = system.NormalizePath(*watch)
		if !filepath.IsAbs(*watch) {
			*watch = filepath.Join(selected.InstallDir, *watch)
		}
		info, err := os.Stat(*watch)
		if err != nil || info.IsDir() {
			return fmt.Errorf("跟踪 EXE 不存在或不是文件: %s", *watch)
		}
	}
	logDir := filepath.Join(appDir, "bridge", "logs")
	if err := os.MkdirAll(logDir, 0700); err != nil {
		return err
	}
	file, err := os.CreateTemp(logDir, "session-"+time.Now().Format("20060102-150405")+"-*.log")
	if err != nil {
		return err
	}
	defer file.Close()
	logger := log.New(io.MultiWriter(file, os.Stderr), "", log.LstdFlags|log.Lmicroseconds)
	logger.Printf("experimental bridge pid=%d log=%s", os.Getpid(), file.Name())
	cfg := bridge.Config{Game: selected, Launcher: *launcher, WatchExe: *watch, StartupTimeout: *timeout, ExitGrace: *grace}
	cfg.ExtraArgs = flags.Args()
	if *mode == "authenticated" {
		client, e := authClient(appDir)
		if e != nil {
			return e
		}
		if *locale == "" {
			*locale = epicauth.DefaultLocale()
		}
		err = bridge.RunAuthenticated(ctx, cfg, bridge.Native{Log: logger}, store, client, *locale, logger)
	} else {
		err = bridge.Run(ctx, cfg, bridge.Native{Log: logger}, logger)
	}
	if err != nil {
		logger.Printf("failed: %v", err)
	}
	return err
}
