package main

import (
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"

	gap "github.com/muesli/go-app-paths"
)

// legacyDataFiles are the files the application used to keep next to the
// executable (the Wails 2 layout). On startup each one that exists there but
// not yet in the per-user data directory is copied over, so a long-time user
// keeps their log database, FCC database and settings.
var legacyDataFiles = []string{
	"settings.json",
	"radio_log.db",
	"FCCData.json",
}

// appDataPath returns the full path of filename inside this application's
// per-user data directory, as resolved by the go-app-paths library. Every file
// the application creates for its own use (settings, log database, FCC data)
// is persisted there, so user files never land next to the executable.
//
// The directory name comes from appDataScopeName so development builds use a
// separate directory from production builds.
func appDataPath(filename string) (string, error) {
	scope := gap.NewScope(gap.User, appDataScopeName())
	p, err := scope.DataPath(filename)
	if err != nil {
		return "", fmt.Errorf("could not resolve app data path for %q: %w", filename, err)
	}
	return p, nil
}

// migrateLegacyData copies data files from the executable's directory (the old
// layout) into the per-user data directory, once. Files already present in the
// data directory win, so no data is ever overwritten. A failure to migrate is
// logged and otherwise ignored: the app still starts with what it has.
func migrateLegacyData() {
	exePath, err := os.Executable()
	if err != nil {
		return
	}
	exeDir := filepath.Dir(exePath)

	for _, name := range legacyDataFiles {
		legacy := filepath.Join(exeDir, name)
		if _, err := os.Stat(legacy); err != nil {
			continue
		}
		target, err := appDataPath(name)
		if err != nil {
			log.Printf("Settings: %v", err)
			return
		}
		if _, err := os.Stat(target); err == nil {
			continue // already migrated (or created) earlier
		}
		if err := copyFile(legacy, target); err != nil {
			log.Printf("Settings: could not migrate %s: %v", name, err)
			continue
		}
		log.Printf("Settings: migrated %s to %s", name, target)
	}
}

// copyFile copies src to dst, creating dst's directory when needed.
func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	tmp := dst + ".tmp"
	out, err := os.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o644)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		os.Remove(tmp)
		return err
	}
	if err := out.Close(); err != nil {
		os.Remove(tmp)
		return err
	}
	return os.Rename(tmp, dst)
}
