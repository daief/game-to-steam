package ui

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/plugins/updater"
	u "github.com/egoist/mygo/ui"
)

// The updater owns these preferences, including changes made in its own dialog.
type updatePreferences struct {
	checks, downloads       bool
	last                    time.Time
	setChecks, setDownloads func(bool)
	check                   func()
}

func (p *updatePreferences) connect() {
	p.check = updater.CheckForUpdates
	p.setChecks = updater.SetAutomaticChecks
	p.setDownloads = updater.SetAutomaticDownloads
	p.refresh()
}

func (p *updatePreferences) refresh() {
	p.checks = updater.AutomaticChecks()
	p.downloads = updater.AutomaticDownloads()
	p.last = updater.LastCheck()
}

func lastCheckText(last, now time.Time) string {
	age := now.Sub(last)
	switch {
	case last.IsZero():
		return "尚未检查更新"
	case age < 0 || age >= 24*time.Hour:
		return "上次检查于 " + last.Local().Format("2006-01-02 15:04")
	case age < time.Minute:
		return "刚刚检查过"
	case age < time.Hour:
		return fmt.Sprintf("上次检查于 %d 分钟前", int(age/time.Minute))
	default:
		return fmt.Sprintf("上次检查于 %d 小时前", int(age/time.Hour))
	}
}

func (a *app) updateSettings(c *u.Context) {
	p := &a.updates
	section(c, "应用更新", "", func() {
		u.Row(c).WidthPercent(100).Gap(12).AlignItems(u.Center).Children(func() {
			u.Text(c, "当前版本 "+Version+" · "+lastCheckText(p.last, time.Now())).Grow(1).FontSize(12).TextColor(c.Theme().TextMuted)
			u.Button(c, "检查更新").Height(30).Disabled(a.busy || p.check == nil).OnClick(func() { p.check() })
		})
		toggle := func(label, hint string, value *bool, save func(bool), disabled bool) {
			u.Row(c).Key(label).WidthPercent(100).Padding(10, 0, 2, 0).Gap(12).AlignItems(u.Center).
				Border(1, c.Theme().Border).BorderWidth(1, 0, 0, 0).Children(func() {
				u.Column(c).Grow(1).Gap(3).Children(func() {
					u.Text(c, label).FontSize(13)
					u.Text(c, hint).FontSize(12).TextColor(c.Theme().TextMuted)
				})
				u.Switch(c, value).Label(label + "开关").Disabled(disabled || save == nil).OnClick(func() { save(*value) })
			})
		}
		toggle("自动检查更新", "GameToSteam 运行期间每天检查一次。", &p.checks, p.setChecks, false)
		hint := "在后台下载并安装更新，下次启动 GameToSteam 时生效。"
		if !p.checks {
			hint = "开启自动检查更新后可用。"
		}
		toggle("自动下载并安装更新", hint, &p.downloads, p.setDownloads, !p.checks)
	})
}
