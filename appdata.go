package main

import (
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"

	gap "github.com/muesli/go-app-paths"
)

// logDatabaseFile is the SQLite database of loggings in the per-user data
// directory.
const logDatabaseFile = "mwlog.db"

// legacyLogDatabaseFile is the database's previous name. It is migrated to
// logDatabaseFile on startup (both next to the executable and in the data
// directory) so existing logs are kept.
const legacyLogDatabaseFile = "radio_log.db"

// legacyDataFiles are the files the application used to keep next to the
// executable (the Wails 2 layout). On startup each one that exists there but
// not yet in the per-user data directory is copied over, so a long-time user
// keeps their log database, FCC database and settings.
var legacyDataFiles = []struct {
	from string
	to   string
}{
	{"settings.json", "settings.json"},
	{legacyLogDatabaseFile, logDatabaseFile},
	{"FCCData.json", "FCCData.json"},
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

// dbSidecarSuffixes are the files SQLite keeps beside a database when it is
// in WAL or rollback-journal mode. They move with the database so the renamed
// file is not silently reset to an older state.
var dbSidecarSuffixes = []string{"", "-wal", "-shm", "-journal"}

// migrateLogDatabaseName renames the database's old file name in the per-user
// data directory to logDatabaseFile, moving SQLite's sidecar files (-wal,
// -shm, -journal) with it. An existing mwlog.db wins, so this never
// overwrites newer data.
func migrateLogDatabaseName() {
	source, err := appDataPath(legacyLogDatabaseFile)
	if err != nil {
		log.Printf("Settings: %v", err)
		return
	}
	target, err := appDataPath(logDatabaseFile)
	if err != nil {
		log.Printf("Settings: %v", err)
		return
	}

	if renameLogDatabase(source, target) {
		log.Printf("Settings: renamed %s to %s", source, target)
	}
}

// renameLogDatabase renames source to target, taking the SQLite sidecar files
// along. It reports whether anything was renamed. An existing target always
// wins, so a database that has already been renamed (or created) is never
// overwritten.
func renameLogDatabase(source, target string) bool {
	if _, err := os.Stat(target); err == nil {
		return false // already renamed, or created fresh by this version
	}

	renamed := false
	for _, suffix := range dbSidecarSuffixes {
		from := source + suffix
		if _, err := os.Stat(from); err != nil {
			continue // no such file (the sidecars usually do not exist)
		}
		if err := os.Rename(from, target+suffix); err != nil {
			log.Printf("Settings: could not rename %s: %v", from, err)
			return renamed
		}
		renamed = true
	}
	return renamed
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
	migrateLegacyDataFrom(filepath.Dir(exePath))
}

// migrateLegacyDataFrom copies the legacy data files found in exeDir into the
// per-user data directory, renaming them where the current file name differs.
// It returns the number of files copied.
func migrateLegacyDataFrom(exeDir string) int {
	copied := 0

	for _, entry := range legacyDataFiles {
		legacy := filepath.Join(exeDir, entry.from)
		if _, err := os.Stat(legacy); err != nil {
			continue
		}
		target, err := appDataPath(entry.to)
		if err != nil {
			log.Printf("Settings: %v", err)
			return copied
		}
		if _, err := os.Stat(target); err == nil {
			continue // already migrated (or created) earlier
		}
		if err := copyFile(legacy, target); err != nil {
			log.Printf("Settings: could not migrate %s: %v", entry.from, err)
			continue
		}
		copied++
		log.Printf("Settings: migrated %s to %s", entry.from, target)
	}

	return copied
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
