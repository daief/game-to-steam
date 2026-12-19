package storage

import (
	"path/filepath"
	"runtime"
	"testing"
)

func TestDataDir(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("Windows application data path")
	}
	base := t.TempDir()
	t.Setenv("AppData", base)
	got, err := DataDir()
	if err != nil || got != filepath.Join(base, "GameToSteam") {
		t.Fatalf("DataDir() = %q, %v", got, err)
	}
}
