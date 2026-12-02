package ui

import (
	"context"
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"testing"

	service "game-to-steam/internal/app"
	"game-to-steam/internal/artwork"
	"game-to-steam/internal/model"
	"game-to-steam/internal/system"
	"github.com/egoist/mygo/plugins/render"
	u "github.com/egoist/mygo/ui"
)

var promoCursor = u.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 25 29"><path d="M2 2 L21 17 L12 18 L8 26 Z" fill="#E7F5FF" stroke="#122032" stroke-width="2" stroke-linejoin="round"/></svg>`))

const promoFPS = 30

func TestRenderGame2SteamOverview(t *testing.T) {
	output := os.Getenv("G2S_VIDEO_OUTPUT")
	if output == "" {
		t.Skip("optional render")
	}
	assets := os.Getenv("G2S_VIDEO_ASSETS")
	load := func(name string) *image.NRGBA {
		t.Helper()
		f, err := os.Open(filepath.Join(assets, name))
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		img, err := png.Decode(f)
		if err != nil {
			t.Fatal(err)
		}
		n := image.NewNRGBA(img.Bounds())
		draw.Draw(n, n.Bounds(), img, img.Bounds().Min, draw.Src)
		return n
	}
	steamHeader := u.NewBitmap(load("flotsam-hero.png"))
	heroCovers := []*u.Bitmap{
		u.NewBitmap(load("../public/media/hogwarts-portrait.png")),
		u.NewBitmap(load("../public/media/flotsam-portrait.png")),
		u.NewBitmap(load("../public/media/bloodstained-portrait.png")),
	}
	file, err := os.Open("../../docs/images/artwork.png")
	if err != nil {
		t.Fatal(err)
	}
	reference, err := png.Decode(file)
	file.Close()
	if err != nil {
		t.Fatal(err)
	}

	covers := make([]*u.Bitmap, 0, 6)
	for _, top := range []int{210, 528} {
		for _, left := range []int{121, 523, 925} {
			crop := image.NewRGBA(image.Rect(0, 0, 190, 285))
			draw.Draw(crop, crop.Bounds(), reference, image.Pt(left, top), draw.Src)
			covers = append(covers, u.NewBitmap(crop))
		}
	}

	a := testApp(t)
	a.shortcutIcons = map[uint32]*u.Bitmap{}
	for i, exe := range []string{
		`C:\Program Files\Epic Games\BloodstainedftBhx\BloodstainedRotN.exe`,
		`C:\Program Files\Epic Games\Flotsam\Flotsam.exe`,
	} {
		iconPath := filepath.Join(assets, fmt.Sprintf("game-icon-%d.png", i))
		icon := system.FileIcon(iconPath)
		if icon == nil {
			icon = system.FileIcon(exe)
			if icon == nil {
				t.Fatalf("cannot read game icon: %s", exe)
			}
			f, err := os.OpenFile(iconPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
			if err != nil {
				t.Fatal(err)
			}
			err = png.Encode(f, icon)
			closeErr := f.Close()
			if err != nil {
				t.Fatal(err)
			}
			if closeErr != nil {
				t.Fatal(closeErr)
			}
		}
		a.shortcutIcons[uint32(9001+i)] = u.NewBitmap(icon)
	}
	a.snapshot.Profile.Name = "演示账号"
	a.steamChecked = true
	a.snapshot.Games = []model.Game{
		{ID: "bloodstained", Name: "赤痕：夜之仪式", InstallDir: "D:/Epic Games/Bloodstained"},
		{ID: "flotsam", Name: "浮游世界", InstallDir: "C:/Epic Games/Flotsam"},
		{ID: "control", Name: "Control Ultimate Edition", InstallDir: "D:/Epic Games/Control"},
		{ID: "death", Name: "Death Stranding", InstallDir: "D:/Epic Games/DeathStranding"},
	}
	a.snapshot.Shortcuts = nil
	a.status = "发现 4 个已安装游戏"
	capture := func() *u.Tester { return u.NewTester(a.view, 1120, 600) }
	snapshot := func(tt *u.Tester) *u.Bitmap { return u.NewBitmap(tt.Image()) }
	center := func(tt *u.Tester, label string) [2]float32 {
		t.Helper()
		r, ok := tt.Find(label)
		if !ok {
			t.Fatalf("missing video control %s", label)
		}
		return [2]float32{80 + r.X + r.W/2, 101 + r.Y + r.H/2}
	}
	tt := capture()
	first := center(tt, "选择 赤痕：夜之仪式")
	second := center(tt, "选择 浮游世界")
	empty := snapshot(tt)
	if err := tt.Click("选择 赤痕：夜之仪式"); err != nil {
		t.Fatal(err)
	}
	one := snapshot(tt)
	if err := tt.Click("选择 浮游世界"); err != nil {
		t.Fatal(err)
	}
	two := snapshot(tt)
	importButton := center(tt, "导入所选 (2)")

	a.selectedGames = map[string]bool{}
	for i, g := range a.snapshot.Games[:2] {
		id := uint32(9001 + i)
		a.snapshot.Managed[g.ID] = model.ManagedGame{Game: g, AppID: id}
		a.snapshot.Shortcuts = append(a.snapshot.Shortcuts, model.Shortcut{AppID: id, Name: g.Name})
		a.importArtTasks = map[string]*importArtworkTask{g.ID: {}}
	}
	a.status = "已导入 2 款游戏"
	a.importArtTotal = 2
	a.importArtDone = 2
	a.importArtTasks = nil
	tt = capture()
	imported := snapshot(tt)
	viewButton := center(tt, "查看 赤痕：夜之仪式")
	if err := tt.Click("查看 赤痕：夜之仪式"); err != nil {
		t.Fatal(err)
	}
	if a.page != "Steam 快捷方式" || a.shortcutTab != 0 || a.shortcutID != 9001 {
		t.Fatal("view did not open launch configuration")
	}
	tt = capture()
	launchScreen := snapshot(tt)
	artTab := center(tt, "封面配置")
	a.detailID, a.artQuery, a.key = "bloodstained", "Bloodstained", "demo"
	state := a.artState()
	state.loaded = true
	state.thumbs = map[int]*u.Bitmap{}
	for i, cover := range covers {
		state.artImages = append(state.artImages, artwork.Image{ID: i + 1})
		state.thumbs[i+1] = cover
	}
	a.artCurrent = map[model.ArtworkKind]*u.Bitmap{model.Portrait: covers[2]}
	a.artStatus = map[model.ArtworkKind]service.ArtworkStatus{model.Portrait: {Paths: []string{"demo-cover.png"}}}
	if err := tt.Click("封面配置"); err != nil {
		t.Fatal(err)
	}
	if a.shortcutTab != 1 || a.detailID != "bloodstained" {
		t.Fatal("artwork tab did not open the selected game")
	}
	tt = capture()
	coverButton := center(tt, "选择 #2")
	gallery := snapshot(tt)
	state.selectedID, state.selectedURL = 2, "demo"
	tt = capture()
	picked := snapshot(tt)
	saveButton := center(tt, "保存")
	state.selectedID, state.selectedURL = 0, ""
	a.artCurrent[model.Portrait] = covers[1]
	a.status = "封面已保存"
	saved := snapshot(capture())

	composition := render.Composition{
		Width: 1920, Height: 1080, Scale: 1.5, FPS: promoFPS, Frames: 780,
		Dark: true, Background: u.Hex("#101722"),
		View: func(c *u.Context, f render.Frame) {
			c.SetTheme(midnightTheme)
			f.Sequence(c, 0, 90, func(s render.Frame) {
				promoHero(c, s, heroCovers, false)
			})
			f.Sequence(c, 90, 140, func(s render.Frame) {
				screen, heading := empty, "批量导入 Epic 游戏"
				switch {
				case s.Index >= 96:
					screen, heading = imported, "导入完成，自动补齐封面"
				case s.Index >= 48:
					screen = two
				case s.Index >= 24:
					screen = one
				}
				promoScreen(c, s, "01 / 导入", heading, screen)
				points := [][2]float32{{195, 180}, first, second, importButton}
				promoPointer(c, s, points, []int{0, 24, 48, 96}, 110)
			})
			f.Sequence(c, 230, 84, func(s render.Frame) {
				screen, heading := imported, "查看已导入游戏"
				if s.Index >= 24 {
					screen, heading = launchScreen, "切换到封面配置"
				}
				if s.Index >= 66 {
					screen, heading = gallery, "挑选喜欢的封面"
				}
				promoScreen(c, s, "02 / 封面", heading, screen)
				promoPointer(c, s, [][2]float32{importButton, viewButton, artTab}, []int{0, 24, 66}, 83)
			})
			f.Sequence(c, 314, 100, func(s render.Frame) {
				screen := gallery
				if s.Index >= 36 {
					screen = picked
				}
				heading := "自动补图，也能挑你喜欢的封面"
				if s.Index >= 72 {
					screen, heading = saved, "把喜欢的封面保存到 Steam"
				}
				promoScreen(c, s, "02 / 封面", heading, screen)
				promoPointer(c, s, [][2]float32{artTab, coverButton, saveButton}, []int{0, 36, 72}, 90)
			})
			f.Sequence(c, 414, 276, func(s render.Frame) {
				promoSteam(c, s, steamHeader)
			})
			f.Sequence(c, 690, 90, func(s render.Frame) {
				promoHero(c, s, heroCovers, true)
			})
			if f.Index == 0 {
				f.Audio(promoScore())
			}
		},
	}
	if os.Getenv("G2S_VIDEO_PREVIEW") == "1" {
		for _, frame := range []int{45, 200, 270, 310, 370, 470, 495, 525, 560, 590, 735} {
			img, err := render.Still(composition, frame, render.Options{Renderer: render.CPU})
			if err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(assets, fmt.Sprintf("overview-preview-%04d.png", frame))
			f, err := os.Create(path)
			if err != nil {
				t.Fatal(err)
			}
			err = png.Encode(f, img)
			closeErr := f.Close()
			if err != nil {
				t.Fatal(err)
			}
			if closeErr != nil {
				t.Fatal(closeErr)
			}
		}
		return
	}
	if _, err := os.Stat(output); err == nil {
		t.Fatal("output already exists")
	} else if !os.IsNotExist(err) {
		t.Fatal(err)
	}
	if err := render.Video(context.Background(), composition, output, render.Options{Bitrate: 12000000, Progress: func(p render.Progress) {
		if p.Done%90 == 0 {
			fmt.Printf("render %d/%d (%s)\n", p.Done, p.Frames, p.Elapsed.Round(1000000000))
		}
	}}); err != nil {
		t.Fatal(err)
	}
}

// shortcut: only the launch states needed by this product video are drawn; use screen recordings for a live walkthrough.
func promoSteam(c *u.Context, f render.Frame, header *u.Bitmap) {
	u.Box(c).Fill().Background(u.Hex("#0D1826"))
	heading := "在 Steam 库里，找到浮游世界"
	if f.Index >= 150 {
		heading = "无需启动 Epic，直接进入游戏"
	}
	promoHeading(c, f, "03 / Steam", heading, 150)
	u.Text(c, "流程演示").Absolute().Right(80).Top(48).FontSize(14).TextColor(u.Hex("#A7BDD1"))
	u.Box(c).Absolute().Left(80).Top(100).Size(1120, 600).Radius(10).Clip().Background(u.Hex("#242A32")).Children(func() {
		u.Box(c).Absolute().Left(0).Top(0).Size(1120, 62).Background(u.Hex("#171D25"))
		u.Text(c, "Steam    查看    好友    游戏    帮助").Absolute().Left(18).Top(9).FontSize(12).TextColor(u.Hex("#89949E"))
		u.Text(c, "商店    库    社区").Absolute().Left(18).Top(30).FontSize(20).Bold().TextColor(u.Hex("#D9E1E8"))
		u.Box(c).Absolute().Left(0).Top(62).Size(225, 538).Background(u.Hex("#232830"))
		u.Text(c, "主页").Absolute().Left(16).Top(80).FontSize(18).TextColor(u.Hex("#C0C6CB"))
		u.Box(c).Absolute().Left(12).Top(122).Size(200, 32).Radius(3).Background(u.Hex("#191D23")).Children(func() {
			u.Text(c, "搜索游戏").Absolute().Left(12).Top(7).FontSize(13).TextColor(u.Hex("#7F8994"))
		})
		u.Text(c, "－ EPIC (4)").Absolute().Left(12).Top(180).FontSize(13).Bold().TextColor(u.Hex("#AFC5DB"))
		for i, name := range []string{"赤痕：夜之仪式", "浮游世界", "霍格沃茨之遗", "Sifu"} {
			y := float32(215 + i*34)
			if i == 1 {
				u.Box(c).Absolute().Left(0).Top(y-4).Size(225, 32).Background(u.Hex("#3D506A"))
				if f.Index >= 150 {
					name += " · 正在运行"
				}
			}
			u.Text(c, name).Absolute().Left(25).Top(y).FontSize(14).TextColor(u.Hex("#DCE4ED"))
		}
		u.Box(c).Absolute().Left(225).Top(62).Size(895, 257).Clip().Children(func() {
			u.Image(c, header).Fill().Fit(u.Cover)
			u.Text(c, "浮游世界").Absolute().Left(18).Bottom(14).FontSize(48).Bold().TextColor(u.Hex("#FFFFFF"))
		})
		u.Box(c).Absolute().Left(225).Top(319).Size(895, 281).LinearGradient(u.LinearGradient{Angle: 90, Stops: []u.GradientStop{{Color: u.Hex("#2F4553"), At: 0}, {Color: u.Hex("#202730"), At: 1}}})
		button, color := "▶  开始游戏", u.Hex("#2FBE36")
		if f.Index >= 150 {
			button, color = "■  停止", u.Hex("#2685DF")
		}
		if f.Index >= 150 {
			button = "■  停止"
		}
		u.Box(c).Absolute().Left(245).Top(333).Size(175, 48).Radius(3).Background(color).Center().Children(func() {
			u.Text(c, button).FontSize(23).TextColor(u.Hex("#FFFFFF"))
		})
		status := "最后运行日期         游戏时间"
		if f.Index >= 150 {
			status = "正在运行         Steam 游戏会话已开始"
		}
		u.Text(c, status).Absolute().Left(440).Top(342).FontSize(15).TextColor(u.Hex("#A3B6C4"))
		if f.Index < 150 {
			u.Box(c).Absolute().Left(245).Top(415).Size(570, 120).Border(1, u.Hex("#52606C")).Padding(24).Children(func() {
				u.Text(c, "浮游世界").FontSize(21).Bold().TextColor(u.Hex("#DDE7EF"))
				u.Text(c, "非 Steam 游戏").FontSize(14).TextColor(u.Hex("#96A5B3"))
			})
		} else {
			u.Box(c).Absolute().Left(245).Top(415).Size(570, 120).Radius(6).Background(u.Hex("#182D3C")).Padding(24).Children(func() {
				u.Text(c, "浮游世界正在运行").FontSize(23).Bold().TextColor(u.Hex("#BFE5FA"))
				u.Text(c, "接下来进入游戏").FontSize(15).TextColor(u.Hex("#96A5B3"))
			})
		}
		u.Text(c, "笔记").Absolute().Left(845).Top(416).FontSize(15).TextColor(u.Hex("#9BA8B3"))
		u.Box(c).Absolute().Left(845).Top(445).Size(250, 90).Radius(3).Background(u.Hex("#2B3641"))
	})
	promoPointer(c, f, [][2]float32{{340, 430}, {160, 350}, {410, 455}}, []int{0, 20, 60}, 74)
	if f.Index >= 150 {
		rise := float32(f.Interpolate([]float64{150, 162}, []float64{12, 0}, render.Interpolation{Easing: u.EaseOut}))
		u.Box(c).Absolute().Left(470).Top(220+rise).Size(680, 412).Radius(8).Clip().Border(1, u.Hex("#80949E")).Shadow(0, 18, 48, 0, u.RGBA(0, 0, 0, .6)).Background(u.Hex("#173D4B")).Children(func() {
			u.Box(c).Absolute().Left(0).Top(0).Size(680, 30).Background(u.Hex("#E3EEF2"))
			u.Text(c, "浮游世界 / Flotsam").Absolute().Left(12).Top(6).FontSize(13).Bold().TextColor(u.Hex("#233D49"))
			u.Text(c, "—     □     ×").Absolute().Right(12).Top(5).FontSize(14).TextColor(u.Hex("#233D49"))
			u.Box(c).Absolute().Left(0).Top(30).Size(680, 382).Clip().Children(func() {
				u.Box(c).Fill().LinearGradient(u.LinearGradient{Angle: 90, Stops: []u.GradientStop{{Color: u.Hex("#11C9E2"), At: 0}, {Color: u.Hex("#55DCE4"), At: .72}, {Color: u.Hex("#0EACC9"), At: 1}}})
				for i, x := range []float32{-35, 110, 490, 615} {
					drift := float32(math.Sin(f.Seconds()*.5+float64(i))) * 5
					u.Box(c).Absolute().Left(x+drift).Top(float32(157+i%2*36)).Size(130, 24).Radius(16).Background(u.RGBA(232, 251, 245, .75))
					u.Box(c).Absolute().Left(x+25+drift).Top(float32(140+i%2*36)).Size(68, 42).Radius(30).Background(u.RGBA(232, 251, 245, .75))
				}
				u.Box(c).Absolute().Left(0).Top(273).Size(680, 109).LinearGradient(u.LinearGradient{Angle: 90, Stops: []u.GradientStop{{Color: u.Hex("#51D6DC"), At: 0}, {Color: u.Hex("#16ACC9"), At: 1}}})
				for i := 0; i < 12; i++ {
					x := float32(i*63-20) + float32(math.Sin(f.Seconds()+float64(i)))*8
					u.Box(c).Absolute().Left(x).Top(float32(285+i%4*22)).Size(85, 2).Radius(1).Background(u.RGBA(212, 251, 244, .4))
				}
				u.Box(c).Absolute().Left(218).Top(65).Size(244, 74).Radius(20).Rotate(-2).Border(4, u.Hex("#91BBCB")).Background(u.Hex("#F8FCF7")).Center().Children(func() {
					u.Text(c, "FLOTSAM").FontSize(45).Bold().TextColor(u.Hex("#E65337"))
				})
				u.Box(c).Absolute().Left(267).Top(157).Size(146, 202).Radius(9).Border(4, u.Hex("#42445F")).Background(u.Hex("#E5F1E8")).Shadow(0, 4, 0, 0, u.RGBA(37, 63, 78, .35)).Children(func() {
					for i, label := range []string{"继续", "载入", "新游戏", "教程", "设置", "更新记录", "退出"} {
						fill := u.Hex("#79DEB2")
						if i < 2 {
							fill = u.Hex("#7BDF8D")
						}
						if i == 4 {
							fill = u.Hex("#70C7CB")
						}
						if i == 5 {
							fill = u.Hex("#80B8E1")
						}
						if i == 6 {
							fill = u.Hex("#FF8374")
						}
						u.Box(c).Absolute().Left(8).Top(float32(8+i*26)).Size(122, 23).Radius(5).Border(2, u.Hex("#394157")).Background(fill).Center().Children(func() {
							u.Text(c, label).FontSize(13).Bold().TextColor(u.Hex("#24394A"))
						})
					}
				})
			})
			u.Text(c, "游戏窗口示意").Absolute().Right(12).Bottom(9).FontSize(11).TextColor(u.Hex("#D5F4F4"))
		})
	}
	if f.Index >= 66 && f.Index < 150 {
		alpha := float32(f.Interpolate([]float64{66, 78, 138, 150}, []float64{0, 1, 1, 0}, render.Interpolation{Easing: u.EaseInOut}))
		rise := float32(f.Interpolate([]float64{66, 84}, []float64{14, 0}, render.Interpolation{Easing: u.EaseOut}))
		subtitleAlpha := float32(f.Interpolate([]float64{76, 94}, []float64{0, 1}, render.Interpolation{Easing: u.EaseOut}))
		u.Box(c).Absolute().Left(0).Top(0).Size(1280, 720).Background(u.RGBA(6, 13, 23, .87)).Opacity(alpha).Center().Children(func() {
			u.Column(c).Absolute().Left(0).Top(295 + rise).Width(1280).Gap(18).AlignItems(u.Center).Children(func() {
				u.Text(c, "无需启动 Epic").FontSize(68).Bold().TextColor(u.Hex("#8CCEF6"))
				u.Text(c, "直接从 Steam 进入游戏").FontSize(27).TextColor(u.Hex("#E6F1F7")).Opacity(subtitleAlpha)
			})
		})
	}
}

func promoHero(c *u.Context, f render.Frame, covers []*u.Bitmap, outro bool) {
	accent := u.Hex("#78BCEA")
	ink := u.Hex("#102236")
	u.Box(c).Fill().Background(ink)
	u.Box(c).Absolute().Left(0).Top(0).Size(1280, 720).LinearGradient(u.LinearGradient{
		Angle: 22,
		Stops: []u.GradientStop{{Color: u.Hex("#101722"), At: 0}, {Color: u.Hex("#193650"), At: 1}},
	})
	pictures := []int{0, 1, 2}
	for i, cover := range pictures {
		rise := float32(f.Interpolate([]float64{float64(i * 5), float64(i*5 + 28)}, []float64{28, 0}, render.Interpolation{Easing: u.EaseOut}))
		top := []float32{221, 141, 197}[i] + rise
		x := []float32{646, 811, 979}[i]
		u.Box(c).Absolute().Left(x).Top(top).Size(205, 305).Radius(12).Clip().
			Rotate([]float32{-10, 1, 10}[i]).Border(1, u.Hex("#6E98AE")).
			Shadow(0, 18, 34, 0, u.RGBA(0, 0, 0, 0.45)).Children(func() {
			u.Image(c, covers[cover]).Fill().Fit(u.Cover)
		})
	}
	textProgress := float32(f.Interpolate([]float64{0, 18}, []float64{0, 1}, render.Interpolation{Easing: u.EaseOut}))
	u.Column(c).Absolute().Left(87).Top(165 + 12*(1-textProgress)).Width(560).Gap(15).Opacity(textProgress).Children(func() {
		u.Row(c).Gap(12).AlignItems(u.Center).Children(func() {
			u.Box(c).Size(34, 34).Radius(7).Background(accent).Center().Children(func() {
				u.Text(c, "G").FontSize(22).Bold().TextColor(ink)
			})
			u.Text(c, "Game2Steam").FontSize(23).Bold()
		})
		if outro {
			u.Text(c, "无需启动 Epic，").FontSize(55).Bold()
			u.Text(c, "直接从 Steam 开始").FontSize(55).Bold().TextColor(accent)
			u.Text(c, "Windows  ·  github.com/daief/game-to-steam").FontSize(18).TextColor(u.Hex("#B9CCDD"))
		} else {
			u.Text(c, "让你的喜加一").FontSize(68).Bold()
			u.Text(c, "不再吃灰").FontSize(68).Bold().TextColor(accent)
			u.Text(c, "所有 Epic 游戏，通过 Steam 游玩").FontSize(22).TextColor(u.Hex("#B9CCDD"))
		}
	})
}

func promoScreen(c *u.Context, f render.Frame, label, heading string, screen *u.Bitmap) {
	u.Box(c).Fill().Background(u.Hex("#0D1826"))
	u.Box(c).Absolute().Left(79).Top(100).Size(1122, 602).Radius(9).
		Shadow(0, 10, 35, 0, u.RGBA(0, 0, 0, 0.55)).Border(1, u.Hex("#42647E")).Clip().Children(func() {
		u.Image(c, screen).Fill().Fit(u.Contain)
	})
	var changes []int
	switch f.Count {
	case 140:
		changes = []int{96}
	case 84:
		changes = []int{24, 66}
	case 100:
		changes = []int{72}
	}
	promoHeading(c, f, label, heading, changes...)
	u.Text(c, "Game2Steam").Absolute().Right(80).Top(48).FontSize(19).Bold().TextColor(u.Hex("#A7BDD1"))
}

func promoHeading(c *u.Context, f render.Frame, label, heading string, changes ...int) {
	start, end := 0, f.Count
	for _, at := range changes {
		if at <= f.Index {
			start = at
		} else {
			end = at
			break
		}
	}
	progress := float32(f.Interpolate([]float64{float64(start), float64(start + 10)}, []float64{0, 1}, render.Interpolation{Easing: u.EaseOut}))
	fadeOut := float32(f.Interpolate([]float64{float64(end - 6), float64(end)}, []float64{1, 0}, render.Interpolation{Easing: u.EaseInOut}))
	u.Row(c).Absolute().Left(80).Top(38 + 8*(1-progress) - 4*(1-fadeOut)).Gap(19).AlignItems(u.Center).Opacity(progress * fadeOut).Children(func() {
		u.Text(c, label).FontSize(16).Bold().TextColor(u.Hex("#78BCEA"))
		u.Text(c, heading).FontSize(32).Bold()
	})
}

func promoPointer(c *u.Context, f render.Frame, points [][2]float32, hits []int, until int) {
	if f.Index > until {
		return
	}
	next := 1
	for next < len(hits)-1 && f.Index > hits[next] {
		next++
	}
	progress := float32(f.Interpolate([]float64{float64(max(hits[next-1], hits[next]-25)), float64(hits[next])}, []float64{0, 1}, render.Interpolation{Easing: u.EaseInOut}))
	x := points[next-1][0] + progress*(points[next][0]-points[next-1][0])
	y := points[next-1][1] + progress*(points[next][1]-points[next-1][1])
	for i, hit := range hits[1:] {
		age := f.Index - hit
		if age < 0 || age >= 14 {
			continue
		}
		fraction := float32(age) / 14
		size := 14 + 43*fraction
		u.Box(c).Absolute().Left(points[i+1][0]-size/2).Top(points[i+1][1]-size/2).
			Size(size, size).Radius(size/2).Border(2, u.Hex("#78BCEA")).Opacity(1 - fraction)
	}
	u.Icon(c, promoCursor).Absolute().Left(x).Top(y).Size(25, 29)
}

var cachedPromoScore *render.Sound

func promoScore() *render.Sound {
	if cachedPromoScore != nil {
		return cachedPromoScore
	}
	const rate = 48000
	samples := make([]float32, rate*26)
	notes := []float64{146.83, 220, 293.66, 369.99, 329.63, 293.66, 220, 196}
	for beat := 0; beat < 44; beat++ {
		start := int(float64(beat) * 0.6 * rate)
		note := notes[beat%len(notes)]
		for i := 0; i < rate && start+i < len(samples); i++ {
			at := float64(i) / rate
			env := math.Min(at*90, 1) * math.Exp(-at*5.1)
			tone := math.Sin(2*math.Pi*note*at) + .22*math.Sin(4*math.Pi*note*at)
			samples[start+i] += float32(.09 * env * tone)
		}
	}
	for _, seconds := range []float64{4.2, 5.33333, 7.4, 10.66667, 11.83333, 12.8} {
		start := int(seconds * rate)
		for i := 0; i < rate/5; i++ {
			at := float64(i) / rate
			samples[start+i] += float32(.075 * math.Min(at*480, 1) * math.Exp(-at*31) * math.Sin(2*math.Pi*880*at))
		}
	}
	for i := range samples {
		fade := math.Min(1, float64(len(samples)-1-i)/float64(rate))
		samples[i] *= float32(fade)
	}
	cachedPromoScore = render.SoundOf(rate, 1, samples)
	return cachedPromoScore
}
