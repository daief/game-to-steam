// Package epic reads installed games without authenticating to Epic.
package epic

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"game-to-steam/internal/model"
)

type manifest struct {
	DisplayName, InstallLocation, LaunchExecutable, LaunchCommand string
	CatalogNamespace, CatalogItemId, AppName                      string
	BIsManaged                                                    bool  `json:"bIsManaged"`
	BIsIncompleteInstall                                          bool  `json:"bIsIncompleteInstall"`
	BIsApplication                                                *bool `json:"bIsApplication"`
	ExpectingDLCInstalled                                         map[string]bool
	BRequiresAuth                                                 bool `json:"bRequiresAuth"`
	OwnershipToken                                                json.RawMessage
}

// Epic manifests may encode the ownership-token requirement as a string or bool.
func requiresOwnershipToken(raw json.RawMessage) bool {
	var flag bool
	if json.Unmarshal(raw, &flag) == nil {
		return flag
	}
	var value string
	return json.Unmarshal(raw, &value) == nil && strings.EqualFold(strings.TrimSpace(value), "true")
}

func LegacyManifestPath() string {
	base := os.Getenv("ProgramData")
	if base == "" {
		base = `C:\ProgramData`
	}
	return filepath.Join(base, "Epic", "EpicGamesLauncher", "Data", "Manifests")
}

// DefaultManifestPath detects the per-user Epic client and falls back to legacy ProgramData.
func DefaultManifestPath() string {
	legacy := LegacyManifestPath()
	local := os.Getenv("LOCALAPPDATA")
	if local == "" {
		return legacy
	}
	data := filepath.Join(local, "com.epicgames.eglv2")
	if info, err := os.Stat(data); err == nil && info.IsDir() {
		return filepath.Join(data, "import-scan", "v1-items")
	}
	exe := filepath.Join(local, "Epic Games", "Launcher", "EpicGamesLauncher.exe")
	if info, err := os.Stat(exe); err == nil && !info.IsDir() {
		return filepath.Join(data, "import-scan", "v1-items")
	}
	return legacy
}

// ResolveManifestPath redirects a missing legacy default to the migrated client location.
func ResolveManifestPath(dir string) string {
	if dir == "" {
		return DefaultManifestPath()
	}
	if info, err := os.Stat(dir); err == nil && info.IsDir() {
		return dir
	}
	if strings.EqualFold(filepath.Clean(dir), filepath.Clean(LegacyManifestPath())) {
		return DefaultManifestPath()
	}
	return dir
}

func Scan(dir string) ([]model.Game, []string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, nil, fmt.Errorf("无法读取 Epic 清单目录 %s: %w", dir, err)
	}
	games := []model.Game{}
	warnings := []string{}
	seen := map[string]bool{}
	for _, entry := range entries {
		if entry.IsDir() || !strings.EqualFold(filepath.Ext(entry.Name()), ".item") {
			continue
		}
		path := filepath.Join(dir, entry.Name())
		data, err := os.ReadFile(path)
		var m manifest
		if err == nil {
			err = json.Unmarshal(data, &m)
		}
		if err != nil {
			warnings = append(warnings, fmt.Sprintf("%s: %v", entry.Name(), err))
			continue
		}
		if m.BIsIncompleteInstall || (m.BIsApplication != nil && !*m.BIsApplication) {
			continue
		}
		if m.DisplayName == "" || m.AppName == "" || m.CatalogNamespace == "" || m.CatalogItemId == "" || m.InstallLocation == "" {
			warnings = append(warnings, entry.Name()+": 缺少游戏标识或安装路径")
			continue
		}
		if stat, err := os.Stat(m.InstallLocation); err != nil || !stat.IsDir() {
			warnings = append(warnings, m.DisplayName+": 安装目录不存在")
			continue
		}
		needsEpic := m.BIsManaged || len(m.ExpectingDLCInstalled) > 0 || m.BRequiresAuth || requiresOwnershipToken(m.OwnershipToken)
		if m.LaunchExecutable == "" && !needsEpic {
			continue
		}
		exe := ""
		if m.LaunchExecutable != "" {
			rel := strings.ReplaceAll(m.LaunchExecutable, `\`, string(filepath.Separator))
			rel = strings.ReplaceAll(rel, "/", string(filepath.Separator))
			if filepath.IsAbs(rel) || rel == ".." || strings.HasPrefix(filepath.Clean(rel), ".."+string(filepath.Separator)) {
				warnings = append(warnings, m.DisplayName+": 无效的可执行文件路径")
				continue
			}
			exe = filepath.Join(m.InstallLocation, rel)
		}
		id := m.CatalogNamespace + ":" + m.CatalogItemId + ":" + m.AppName
		if seen[id] {
			continue
		}
		seen[id] = true
		games = append(games, model.Game{ID: id, Name: m.DisplayName, InstallDir: m.InstallLocation, Executable: exe, LaunchCommand: m.LaunchCommand, Namespace: m.CatalogNamespace, CatalogID: m.CatalogItemId, AppName: m.AppName, Managed: m.BIsManaged, HasDLC: len(m.ExpectingDLCInstalled) > 0, RequiresAuth: m.BRequiresAuth, RequiresOwnershipToken: requiresOwnershipToken(m.OwnershipToken)})
	}
	sort.Slice(games, func(i, j int) bool { return strings.ToLower(games[i].Name) < strings.ToLower(games[j].Name) })
	return games, warnings, nil
}

func LaunchURL(g model.Game) string {
	return "com.epicgames.launcher://apps/" + url.QueryEscape(g.ID) + "?action=launch&silent=true"
}

func MakeShortcut(g model.Game, launcher string) (model.Shortcut, error) {
	s := model.Shortcut{Name: g.Name, Exe: quote(g.Executable), StartDir: quote(g.InstallDir), Options: g.LaunchCommand, Icon: g.Executable, Tags: []string{"Epic", "game-to-steam"}}
	if g.ViaEpic() {
		if info, err := os.Stat(launcher); err != nil || info.IsDir() {
			return s, fmt.Errorf("找不到 Epic 启动器，请在设置中指定 EpicGamesLauncher.exe")
		}
		s.Exe = quote(launcher)
		s.StartDir = quote(filepath.Dir(launcher))
		s.Options = LaunchURL(g)
	} else if info, err := os.Stat(g.Executable); err != nil || info.IsDir() {
		return s, fmt.Errorf("游戏 EXE 不存在: %s", g.Executable)
	}
	return s, nil
}

func quote(s string) string { return `"` + strings.Trim(s, `"`) + `"` }
