package storage

import (
	"os"
	"path/filepath"
)

// DataDir returns the shared client and bridge data directory.
func DataDir() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "GameToSteam"), nil
}
