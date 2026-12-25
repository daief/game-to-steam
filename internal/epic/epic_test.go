package epic

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"game-to-steam/internal/model"
)

func TestScanValidDuplicateBrokenAndStale(t *testing.T) {
	dir := t.TempDir()
	install := filepath.Join(dir, "中文 game")
	if err := os.Mkdir(install, 0700); err != nil {
		t.Fatal(err)
	}
	m := manifest{DisplayName: "游戏", InstallLocation: install, LaunchExecutable: "bin/game.exe", CatalogNamespace: "ns", CatalogItemId: "item", AppName: "app"}
	put := func(name string, m manifest) {
		t.Helper()
		b, _ := json.Marshal(m)
		if err := os.WriteFile(filepath.Join(dir, name), b, 0600); err != nil {
			t.Fatal(err)
		}
	}
	put("one.item", m)
	put("duplicate.item", m)
	m.AppName = "stale"
	m.InstallLocation = filepath.Join(dir, "missing")
	put("stale.item", m)
	_ = os.WriteFile(filepath.Join(dir, "broken.item"), []byte("{"), 0600)
	games, warnings, err := Scan(dir)
	if err != nil || len(games) != 1 || len(warnings) != 2 {
		t.Fatalf("%+v %v %v", games, warnings, err)
	}
	if games[0].ID != "ns:item:app" || games[0].Executable != filepath.Join(install, "bin", "game.exe") {
		t.Fatal(games[0])
	}
}
func TestLaunchModesAndUnicodePaths(t *testing.T) {
	dir := t.TempDir()
	exe := filepath.Join(dir, "游戏 exe.exe")
	launcher := filepath.Join(dir, "Epic launcher.exe")
	_ = os.WriteFile(exe, nil, 0600)
	_ = os.WriteFile(launcher, nil, 0600)
	base := model.Game{ID: "ns:item:app", Name: "游戏", InstallDir: dir, Executable: exe, LaunchCommand: "-flag"}
	for _, mode := range []string{"direct", "managed", "dlc", "auth", "ownership", "forced"} {
		g := base
		g.Managed = mode == "managed"
		g.HasDLC = mode == "dlc"
		g.ForceEpic = mode == "forced"
		g.RequiresAuth = mode == "auth"
		g.RequiresOwnershipToken = mode == "ownership"
		sc, err := MakeShortcut(g, launcher)
		if err != nil {
			t.Fatal(err)
		}
		if mode == "direct" {
			if sc.Exe != `"`+exe+`"` || sc.Options != "-flag" {
				t.Fatal(sc)
			}
		} else if sc.Exe != `"`+launcher+`"` || sc.Options != "com.epicgames.launcher://apps/ns%3Aitem%3Aapp?action=launch&silent=true" {
			t.Fatal(sc)
		}
	}
	base.ForceEpic = true
	if _, err := MakeShortcut(base, filepath.Join(dir, "missing.exe")); err == nil {
		t.Fatal("accepted missing launcher")
	}
}

func TestManifestPathDetectionAndLegacyRedirect(t *testing.T) {
	root := t.TempDir()
	t.Setenv("ProgramData", filepath.Join(root, "ProgramData"))
	t.Setenv("LOCALAPPDATA", filepath.Join(root, "Local"))
	legacy := LegacyManifestPath()
	if DefaultManifestPath() != legacy {
		t.Fatalf("expected legacy default, got %s", DefaultManifestPath())
	}
	newDir := filepath.Join(root, "Local", "com.epicgames.eglv2", "import-scan", "v1-items")
	if err := os.MkdirAll(newDir, 0700); err != nil {
		t.Fatal(err)
	}
	if DefaultManifestPath() != newDir || ResolveManifestPath(legacy) != newDir {
		t.Fatalf("new client not detected: default=%s resolved=%s", DefaultManifestPath(), ResolveManifestPath(legacy))
	}
	custom := filepath.Join(root, "custom")
	if err := os.MkdirAll(custom, 0700); err != nil {
		t.Fatal(err)
	}
	missing := filepath.Join(root, "missing")
	if ResolveManifestPath(custom) != custom || ResolveManifestPath(missing) != missing {
		t.Fatal("existing or custom manifest path was rewritten")
	}
}

func TestScanNewClientInstallations(t *testing.T) {
	root := filepath.Join(t.TempDir(), "com.epicgames.eglv2")
	items := filepath.Join(root, "import-scan", "v1-items")
	mustMkdir := func(dir string) {
		t.Helper()
		if err := os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
	}
	mustMkdir(items)
	oldInstall := filepath.Join(t.TempDir(), "old")
	newInstall := filepath.Join(t.TempDir(), "SeaofStarsSunsetEdition")
	fallbackInstall := filepath.Join(t.TempDir(), "fallback")
	mustMkdir(oldInstall)
	mustMkdir(newInstall)
	mustMkdir(fallbackInstall)
	mustMkdir(filepath.Join(root, "cache", "prod", "account", "account1"))
	_ = os.WriteFile(filepath.Join(newInstall, "SeaOfStars.exe"), nil, 0600)

	legacy := manifest{DisplayName: "旧游戏", InstallLocation: oldInstall, LaunchExecutable: "old.exe", CatalogNamespace: "ns", CatalogItemId: "item", AppName: "app"}
	b, _ := json.Marshal(legacy)
	if err := os.WriteFile(filepath.Join(items, "old.item"), b, 0600); err != nil {
		t.Fatal(err)
	}
	cache := `{"items":[{"title":"Sea of Stars: Sunset Edition","relationshipId":"ns2:item2:app2","appId":{"namespaceId":"ns2","itemId":"item2","appName":"app2"}}]}`
	if err := os.WriteFile(filepath.Join(root, "cache", "prod", "account", "account1", "library-cache.json"), []byte(cache), 0600); err != nil {
		t.Fatal(err)
	}
	quote := func(s string) string { q, _ := json.Marshal(s); return string(q) }
	installations := strings.Join([]string{
		`{"installationId":"1","complete":true,"dir":` + quote(oldInstall) + `,"platform":"Windows","namespace":"ns","itemId":"item","artifactId":"app","launchExecutable":"old.exe"}`,
		`{"installationId":"2","complete":false,"dir":` + quote(newInstall) + `,"platform":"Windows","namespace":"ns2","itemId":"item2","artifactId":"app2","launchExecutable":"wrong.exe"}`,
		`{"installationId":"2","complete":true,"dir":` + quote(newInstall) + `,"platform":"Windows","namespace":"ns2","itemId":"item2","artifactId":"app2","launchCommand":"-flag","launchExecutable":"SeaOfStars.exe"}`,
		`{"installationId":"3","complete":true,"dir":` + quote(newInstall) + `,"platform":"Windows","namespace":"ns3","itemId":"item3","artifactId":"app3","launchExecutable":"gone.exe"}`,
		`{"installationId":"3","deleted":true}`,
		`{"installationId":"4","complete":true,"dir":` + quote(fallbackInstall) + `,"platform":"Windows","namespace":"ns4","itemId":"item4","artifactId":"app4","launchExecutable":"FallbackGame.exe"}`,
	}, "\n")
	if err := os.WriteFile(filepath.Join(root, "installations.jsonl"), []byte(installations), 0600); err != nil {
		t.Fatal(err)
	}

	games, warnings, err := Scan(items)
	if err != nil || len(warnings) != 0 {
		t.Fatalf("games=%+v warnings=%v err=%v", games, warnings, err)
	}
	byID := map[string]model.Game{}
	for _, g := range games {
		byID[g.ID] = g
	}
	if len(games) != 3 {
		t.Fatalf("games=%+v", games)
	}
	if g := byID["ns:item:app"]; g.Name != "旧游戏" {
		t.Fatalf("legacy manifest should win on duplicate id: %+v", g)
	}
	sea, ok := byID["ns2:item2:app2"]
	if !ok || sea.Name != "Sea of Stars: Sunset Edition" || sea.InstallDir != newInstall ||
		sea.Executable != filepath.Join(newInstall, "SeaOfStars.exe") || sea.LaunchCommand != "-flag" || !sea.RequiresAuth {
		t.Fatalf("unexpected new client game: %+v", sea)
	}
	if _, ok := byID["ns3:item3:app3"]; ok {
		t.Fatal("deleted installation was scanned")
	}
	if g := byID["ns4:item4:app4"]; g.Name != "FallbackGame" {
		t.Fatalf("expected executable name fallback: %+v", g)
	}
}

func TestScanAuthenticationRequirements(t *testing.T) {
	for _, tc := range []struct {
		name, fields string
		viaEpic      bool
	}{
		{"missing", "", false},
		{"false", `,"bRequiresAuth":false,"OwnershipToken":"false"`, false},
		{"auth", `,"bRequiresAuth":true,"bCanRunOffline":true`, true},
		{"token-string", `,"OwnershipToken":"true"`, true},
		{"token-bool", `,"OwnershipToken":true`, true},
		{"token-false", `,"OwnershipToken":false`, false},
		{"token-null", `,"OwnershipToken":null`, false},
		{"hogwarts", `,"bIsManaged":false,"bRequiresAuth":true,"bCanRunOffline":true,"OwnershipToken":"true","LaunchCommand":"-SaveToUserDir -UserDir=HogwartsLegacy"`, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			install, _ := json.Marshal(dir)
			data := `{"DisplayName":"游戏","InstallLocation":` + string(install) + `,"LaunchExecutable":"game.exe","CatalogNamespace":"ns","CatalogItemId":"item","AppName":"app"` + tc.fields + `}`
			if err := os.WriteFile(filepath.Join(dir, "game.item"), []byte(data), 0600); err != nil {
				t.Fatal(err)
			}
			games, warnings, err := Scan(dir)
			if err != nil || len(warnings) != 0 || len(games) != 1 {
				t.Fatalf("games=%+v warnings=%v err=%v", games, warnings, err)
			}
			if games[0].ViaEpic() != tc.viaEpic {
				t.Fatalf("unexpected launch strategy: %+v", games[0])
			}
		})
	}
}
