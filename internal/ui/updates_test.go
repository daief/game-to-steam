package ui

import (
	u "github.com/egoist/mygo/ui"
	"testing"
	"time"
)

func TestUpdatePreferences(t *testing.T) {
	a := testApp(t)
	checks, downloads, manual := true, false, 0
	a.updates = updatePreferences{
		checks:       checks,
		setChecks:    func(v bool) { checks = v },
		setDownloads: func(v bool) { downloads = v },
		check:        func() { manual++ },
	}
	tt := u.NewTester(a.updateSettings, 720, 240)
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
	}
	click("自动下载并安装更新开关")
	if !downloads {
		t.Fatal("download preference not saved")
	}
	click("自动检查更新开关")
	if checks || !downloads || !tt.HasText("开启自动检查更新后可用。") {
		t.Fatal("pausing checks should preserve download preference")
	}
	click("检查更新")
	if manual != 1 {
		t.Fatal("manual check unavailable")
	}
	click("自动检查更新开关")
	click("自动下载并安装更新开关")
	if !checks || downloads {
		t.Fatal("could not restore defaults")
	}
	a.updates.last = time.Now().Add(-42 * time.Minute)
	tt.Frame()
	if !tt.HasText("当前版本 " + Version + " · 上次检查于 42 分钟前") {
		t.Fatal("missing last check")
	}
}

func TestLastCheckText(t *testing.T) {
	now := time.Date(2026, 12, 13, 12, 0, 0, 0, time.Local)
	for last, want := range map[time.Time]string{
		{}:                       "尚未检查更新",
		now:                      "刚刚检查过",
		now.Add(-time.Minute):    "上次检查于 1 分钟前",
		now.Add(-time.Hour):      "上次检查于 1 小时前",
		now.Add(-24 * time.Hour): "上次检查于 2026-12-12 12:00",
	} {
		if got := lastCheckText(last, now); got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
}
