package ui

import nativeui "github.com/egoist/mygo/ui"

// Shared workbench palette for native pages and dialogs.
var midnightTheme = func() *nativeui.Theme {
	t := nativeui.DarkTheme()
	t.Background = nativeui.Hex("#171C24")
	t.Surface = nativeui.Hex("#222A35")
	t.SurfaceHover = nativeui.Hex("#232A37")
	t.SurfacePressed = nativeui.Hex("#203147")
	t.Border = nativeui.Hex("#394553")
	t.Text = nativeui.Hex("#E7EDF4")
	t.TextMuted = nativeui.Hex("#9BA6B2")
	t.Accent = nativeui.Hex("#78BCEA")
	t.AccentHover = nativeui.Hex("#93DEFF")
	t.AccentPressed = nativeui.Hex("#45B6EB")
	t.AccentText = nativeui.Hex("#09101A")
	t.Success = nativeui.Hex("#57C7A2")
	t.Warning = nativeui.Hex("#F0BE68")
	t.Danger = nativeui.Hex("#EF797E")
	t.Selection = nativeui.Hex("#203147")
	t.Focus = nativeui.RGBA(103, 201, 245, 0.4)
	t.FontSize = 13
	t.Font = "Microsoft YaHei UI"
	return t
}()

var railColor = nativeui.Hex("#1D242E")

var artworkPlaceholderIcon = nativeui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><rect x="3" y="4" width="18" height="16" rx="2" fill="none" stroke="currentColor" stroke-width="1.6"/><circle cx="9" cy="9" r="1.4" fill="currentColor"/><path d="m4 17 5-4 4 3 4-5 4 5" fill="none" stroke="currentColor" stroke-width="1.6"/></svg>`))

func badge(c *nativeui.Context, label string, color nativeui.Color) {
	nativeui.Row(c).AlignSelf(nativeui.Center).AlignItems(nativeui.Center).Justify(nativeui.Center).Padding(4, 8).Radius(4).Background(railColor).Children(func() {
		nativeui.Text(c, label).FontSize(11).TextColor(color)
	})
}

func section(c *nativeui.Context, title, description string, content func()) {
	panel := nativeui.Column(c).Label(title+"分组").WidthPercent(100).Padding(16).Gap(8).Radius(6).Background(c.Theme().Surface).Border(1, c.Theme().Border)
	if title == "Epic 认证" || title == "SteamGridDB 封面服务" {
		panel.HeightPercent(100)
	}
	panel.Children(func() {
		nativeui.Row(c).WidthPercent(100).Gap(10).AlignItems(nativeui.Center).Children(func() {
			icon := settingsNavIcon
			switch title {
			case "Epic 认证":
				icon = epicNavIcon
			case "SteamGridDB 封面服务":
				icon = artworkPlaceholderIcon
			}
			nativeui.Icon(c, icon).Size(18, 18).TextColor(c.Theme().Accent)
			nativeui.Text(c, title).FontSize(15).Bold()
		})
		if description != "" {
			nativeui.Text(c, description).FontSize(12).TextColor(c.Theme().TextMuted)
		}
		content()
	})
}

func dialogWidth(c *nativeui.Context) float32 { w, _ := c.Size(); return min(w-96, 640) }

var refreshIcon = nativeui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16.26 16.26"><g transform="translate(1.13, 1.13)"><path d="M13.5 8C13.49 10.62 11.63 12.87 9.05 13.38C6.48 13.88 3.91 12.49 2.91 10.07C1.92 7.64 2.77 4.85 4.96 3.4C7.14 1.95 10.05 2.24 11.9 4.1M13.6 2.6L13.6 5.8L10.4 5.8" fill="none" stroke="currentColor" stroke-width="1.6"/></g></svg>`))

var helpIcon = nativeui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><circle cx="12" cy="12" r="9" fill="none" stroke="currentColor" stroke-width="1.6"/><path d="M9.5 9a2.5 2.5 0 1 1 4 2c-1 .6-1.5 1-1.5 2v.5M12 17h.01" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round"/></svg>`))
