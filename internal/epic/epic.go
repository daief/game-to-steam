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

type clientInstallation struct {
	InstallationID   string `json:"installationId"`
	Complete         bool   `json:"complete"`
	Deleted          bool   `json:"deleted"`
	Dir              string `json:"dir"`
	Platform         string `json:"platform"`
	Namespace        string `json:"namespace"`
	ItemID           string `json:"itemId"`
	ArtifactID       string `json:"artifactId"`
	LaunchCommand    string `json:"launchCommand"`
	LaunchExecutable string `json:"launchExecutable"`
}

// clientInstallationsRoot returns the new Epic client data directory when dir is its v1-items folder.
func clientInstallationsRoot(dir string) string {
	clean := filepath.Clean(dir)
	root := filepath.Dir(filepath.Dir(clean))
	if !strings.EqualFold(filepath.Base(clean), "v1-items") ||
		!strings.EqualFold(filepath.Base(filepath.Dir(clean)), "import-scan") ||
		!strings.EqualFold(filepath.Base(root), "com.epicgames.eglv2") {
		return ""
	}
	return root
}

// joinExecutable resolves a manifest-relative executable inside installDir.
func joinExecutable(installDir, rel string) (string, bool) {
	rel = strings.ReplaceAll(rel, `\`, string(filepath.Separator))
	rel = strings.ReplaceAll(rel, "/", string(filepath.Separator))
	if filepath.IsAbs(rel) || rel == ".." || strings.HasPrefix(filepath.Clean(rel), ".."+string(filepath.Separator)) {
		return "", false
	}
	return filepath.Join(installDir, rel), true
}

// libraryTitles maps app IDs to display names from the new client's account cache.
func libraryTitles(root string) map[string]string {
	titles := map[string]string{}
	files, _ := filepath.Glob(filepath.Join(root, "cache", "prod", "account", "*", "library-cache.json"))
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			continue
		}
		var cache struct {
			Items []struct {
				Title          string `json:"title"`
				RelationshipID string `json:"relationshipId"`
				AppID          struct {
					NamespaceID string `json:"namespaceId"`
					ItemID      string `json:"itemId"`
					AppName     string `json:"appName"`
				} `json:"appId"`
			} `json:"items"`
		}
		if json.Unmarshal(data, &cache) != nil {
			continue
		}
		for _, item := range cache.Items {
			id := item.RelationshipID
			if id == "" && item.AppID.NamespaceID != "" && item.AppID.ItemID != "" && item.AppID.AppName != "" {
				id = item.AppID.NamespaceID + ":" + item.AppID.ItemID + ":" + item.AppID.AppName
			}
			if id != "" && item.Title != "" {
				if _, ok := titles[id]; !ok {
					titles[id] = item.Title
				}
			}
		}
	}
	return titles
}

// scanClientInstallations adds games installed after the new client replaced .item manifests.
func scanClientInstallations(root string, seen map[string]bool, games *[]model.Game, warnings *[]string) {
	data, err := os.ReadFile(filepath.Join(root, "installations.jsonl"))
	if err != nil {
		if !os.IsNotExist(err) {
			*warnings = append(*warnings, fmt.Sprintf("installations.jsonl: %v", err))
		}
		return
	}
	titles := libraryTitles(root)
	latest := map[string]clientInstallation{}
	ids := []string{}
	for i, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		var rec clientInstallation
		if err := json.Unmarshal([]byte(line), &rec); err != nil {
			*warnings = append(*warnings, fmt.Sprintf("installations.jsonl:%d: %v", i+1, err))
			continue
		}
		if rec.InstallationID == "" {
			continue
		}
		if rec.Deleted {
			delete(latest, rec.InstallationID)
			continue
		}
		if _, ok := latest[rec.InstallationID]; !ok {
			ids = append(ids, rec.InstallationID)
		}
		latest[rec.InstallationID] = rec
	}
	for _, installID := range ids {
		rec, ok := latest[installID]
		if !ok || !rec.Complete || (rec.Platform != "" && !strings.EqualFold(rec.Platform, "Windows")) {
			continue
		}
		if rec.Namespace == "" || rec.ItemID == "" || rec.ArtifactID == "" || rec.Dir == "" {
			*warnings = append(*warnings, installID+": 缺少游戏标识或安装路径")
			continue
		}
		id := rec.Namespace + ":" + rec.ItemID + ":" + rec.ArtifactID
		if seen[id] {
			continue
		}
		if stat, err := os.Stat(rec.Dir); err != nil || !stat.IsDir() {
			*warnings = append(*warnings, installID+": 安装目录不存在")
			continue
		}
		exe := ""
		if rec.LaunchExecutable != "" {
			var ok bool
			exe, ok = joinExecutable(rec.Dir, rec.LaunchExecutable)
			if !ok {
				*warnings = append(*warnings, installID+": 无效的可执行文件路径")
				continue
			}
		}
		name := titles[id]
		if name == "" && exe != "" {
			name = strings.TrimSuffix(filepath.Base(exe), filepath.Ext(exe))
		}
		if name == "" {
			name = filepath.Base(rec.Dir)
		}
		seen[id] = true
		*games = append(*games, model.Game{
			ID: id, Name: name, InstallDir: rec.Dir, Executable: exe, LaunchCommand: rec.LaunchCommand,
			Namespace: rec.Namespace, CatalogID: rec.ItemID, AppName: rec.ArtifactID,
			RequiresAuth: true,
		})
	}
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
	games := []model.Game{}
	warnings := []string{}
	seen := map[string]bool{}
	root := clientInstallationsRoot(dir)
	entries, err := os.ReadDir(dir)
	if err != nil && root == "" {
		return nil, nil, fmt.Errorf("无法读取 Epic 清单目录 %s: %w", dir, err)
	}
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
			var ok bool
			exe, ok = joinExecutable(m.InstallLocation, m.LaunchExecutable)
			if !ok {
				warnings = append(warnings, m.DisplayName+": 无效的可执行文件路径")
				continue
			}
		}
		id := m.CatalogNamespace + ":" + m.CatalogItemId + ":" + m.AppName
		if seen[id] {
			continue
		}
		seen[id] = true
		games = append(games, model.Game{ID: id, Name: m.DisplayName, InstallDir: m.InstallLocation, Executable: exe, LaunchCommand: m.LaunchCommand, Namespace: m.CatalogNamespace, CatalogID: m.CatalogItemId, AppName: m.AppName, Managed: m.BIsManaged, HasDLC: len(m.ExpectingDLCInstalled) > 0, RequiresAuth: m.BRequiresAuth, RequiresOwnershipToken: requiresOwnershipToken(m.OwnershipToken)})
	}
	if root != "" {
		scanClientInstallations(root, seen, &games, &warnings)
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
