package ui

import (
	nativeui "github.com/egoist/mygo/ui"
)

func (a *app) navigation(c *nativeui.Context) {
	container := nativeui.Column(c.Key("navigation")).Width(160).Shrink(0).HeightPercent(100).Padding(8).Gap(8).Background(railColor)
	container.Children(func() {
		t := c.Theme()
		nativeui.Row(c).WidthPercent(100).Padding(6, 4).Gap(8).AlignItems(nativeui.Center).Children(func() {
			nativeui.Box(c).Size(26, 26).Radius(5).Background(t.Accent).Center().Children(func() {
				nativeui.Text(c, "G").FontSize(15).Bold().TextColor(t.AccentText)
			})
			nativeui.Text(c, "GameToSteam").FontSize(14).Bold().Tooltip("v" + Version)
		})
		for _, item := range []struct {
			page string
			icon *nativeui.SVG
		}{{"Epic 游戏", epicNavIcon}, {"Steam 快捷方式", shortcutsNavIcon}, {"设置", settingsNavIcon}} {
			page := item.page
			fill, color := railColor, t.Text
			if a.page == page {
				fill, color = t.Selection, t.Accent
			}
			nativeui.Button(c.Key(page), "").Label(page).WidthPercent(100).Height(36).Padding(0, 10).Justify(nativeui.Start).Background(fill).BorderWidth(0).Disabled(a.busy || a.adoptOpen || a.deleteOpen || a.epicAuthOpen || a.epicForgetOpen).OnClick(func() {
				a.page = page
				if page == "Epic 游戏" {
					a.query = a.epicQuery
				} else {
					a.query = a.shortcutQuery
				}
			}).Children(func() {
				nativeui.Row(c).Gap(8).AlignItems(nativeui.Center).Children(func() {
					nativeui.Icon(c, item.icon).Size(15, 15).TextColor(color)
					nativeui.Text(c, page).SingleLine().FontSize(13).TextColor(color)
				})
			})
		}
		nativeui.Box(c).Grow(1)
		label := a.snapshot.Profile.Name
		if label == "" {
			label = "未检测到账号"
		}
		nativeui.Column(c).Label("Steam 账号与操作").WidthPercent(100).Padding(9).Gap(4).Background(t.Surface).Border(1, t.Border).Radius(5).Children(func() {
			nativeui.Text(c, "Steam 当前账号").FontSize(11).TextColor(c.Theme().TextMuted)
			nativeui.Text(c, label).SingleLine().WidthPercent(100).FontSize(12).Bold()
			a.steamButtons(c)
		})
	})
}

var epicNavIcon = nativeui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path fill="none" stroke="currentColor" stroke-width="1.8" d="M3 3h7v7H3z M14 3h7v7h-7z M3 14h7v7H3z M14 14h7v7h-7z"/></svg>`))

var shortcutsNavIcon = nativeui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" d="M3 5h18 M3 12h18 M3 19h12"/></svg>`))

var settingsNavIcon = nativeui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16.6 16.6"><g transform="translate(0.8, 0.8)"><path d="M8 1L8 3M8 13L8 15M1 8L3 8M13 8L15 8M8 5.5C6.62 5.5 5.5 6.62 5.5 8C5.5 9.38 6.62 10.5 8 10.5C9.38 10.5 10.5 9.38 10.5 8C10.5 6.62 9.38 5.5 8 5.5Z" fill="none" stroke="currentColor" stroke-width="1.6"/></g></svg>`))
