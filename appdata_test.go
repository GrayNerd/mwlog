package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// writeTestFile creates name inside dir with the given contents.
func writeTestFile(t *testing.T, dir, name, contents string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(contents), 0o644); err != nil {
		t.Fatalf("could not create %s: %v", path, err)
	}
	return path
}

// readTestFile returns the contents of path, failing the test if it cannot be
// read.
func readTestFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("could not read %s: %v", path, err)
	}
	return string(data)
}

// requireMissing fails when path exists.
func requireMissing(t *testing.T, path string) {
	t.Helper()
	if _, err := os.Stat(path); err == nil {
		t.Errorf("expected %s not to exist, but it does", path)
	} else if !os.IsNotExist(err) {
		t.Errorf("unexpected error checking %s: %v", path, err)
	}
}

// The per-user data directory is named by appDataScopeName, not by the bundle
// identifier in build/config.yml. appDataPath resolves through gap.NewScope,
// which joins only the scope type and the app name, so changing productIdentifier
// (com.ken.mwlog -> com.graynerd.mwlog) must not move an existing install's data.
// A switch to gap.NewVendorScope, or passing the identifier in, would silently
// relocate everyone's database and settings; this test fails if that happens.
func TestAppDataPathUsesScopeNameOnly(t *testing.T) {
	path, err := appDataPath(logDatabaseFile)
	if err != nil {
		t.Fatalf("appDataPath returned an error: %v", err)
	}

	// The directory holding the file must be named after the scope, and the
	// file must sit directly inside it.
	dir := filepath.Dir(path)
	if want := appDataScopeName(); filepath.Base(dir) != want {
		t.Errorf("data directory = %q, want its last element to be %q", dir, want)
	}
	if base := filepath.Base(path); base != logDatabaseFile {
		t.Errorf("data path = %q, want it to end in %q", path, logDatabaseFile)
	}

	// A reverse-DNS bundle id in the path means the identifier leaked into the
	// data location; that would move everyone's data when it changes.
	for _, part := range strings.Split(filepath.ToSlash(dir), "/") {
		if strings.Contains(part, "com.ken") || strings.Contains(part, "com.graynerd") {
			t.Fatalf("data directory %q contains a bundle identifier; the data path must not depend on productIdentifier", dir)
		}
	}
}

// TestRenameLogDatabaseMovesDatabaseAndSidecars checks that the old database
// name and its SQLite sidecar files all move to the new name, keeping their
// contents, so a user upgrading keeps their loggings.
func TestRenameLogDatabaseMovesDatabaseAndSidecars(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, legacyLogDatabaseFile)
	target := filepath.Join(dir, logDatabaseFile)

	// Every sidecar the app knows about is present.
	want := map[string]string{
		"":         "database contents",
		"-wal":     "write-ahead log",
		"-shm":     "shared memory",
		"-journal": "rollback journal",
	}
	for suffix, contents := range want {
		writeTestFile(t, dir, legacyLogDatabaseFile+suffix, contents)
	}

	if !renameLogDatabase(source, target) {
		t.Fatalf("expected renameLogDatabase to report a rename")
	}

	for suffix, contents := range want {
		if got := readTestFile(t, target+suffix); got != contents {
			t.Errorf("%s = %q, want %q", filepath.Base(target+suffix), got, contents)
		}
		requireMissing(t, source+suffix)
	}
}

// TestRenameLogDatabaseOnlyMovesExistingSidecars checks that missing sidecars
// are skipped without error: a cleanly closed database usually has none.
func TestRenameLogDatabaseOnlyMovesExistingSidecars(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, legacyLogDatabaseFile)
	target := filepath.Join(dir, logDatabaseFile)

	writeTestFile(t, dir, legacyLogDatabaseFile, "database contents")

	if !renameLogDatabase(source, target) {
		t.Fatalf("expected renameLogDatabase to report a rename")
	}

	if got := readTestFile(t, target); got != "database contents" {
		t.Errorf("database = %q, want %q", got, "database contents")
	}
	requireMissing(t, source)
	requireMissing(t, target+"-wal")
	requireMissing(t, target+"-journal")
}

// TestRenameLogDatabaseDoesNotOverwriteTarget checks that an existing new-name
// database wins: the old file is left untouched so no data is ever lost.
func TestRenameLogDatabaseDoesNotOverwriteTarget(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, legacyLogDatabaseFile)
	target := filepath.Join(dir, logDatabaseFile)

	writeTestFile(t, dir, legacyLogDatabaseFile, "old database")
	writeTestFile(t, dir, legacyLogDatabaseFile+"-wal", "old wal")
	writeTestFile(t, dir, logDatabaseFile, "new database")

	if renameLogDatabase(source, target) {
		t.Fatalf("expected renameLogDatabase to report no rename")
	}

	if got := readTestFile(t, target); got != "new database" {
		t.Errorf("target database = %q, want %q", got, "new database")
	}
	// The legacy files must still be there, untouched.
	if got := readTestFile(t, source); got != "old database" {
		t.Errorf("source database = %q, want %q", got, "old database")
	}
	if got := readTestFile(t, source+"-wal"); got != "old wal" {
		t.Errorf("source wal = %q, want %q", got, "old wal")
	}
	requireMissing(t, target+"-wal")
}

// TestRenameLogDatabaseNothingToRename checks that a fresh installation (no
// legacy database) reports no rename and creates no files.
func TestRenameLogDatabaseNothingToRename(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, legacyLogDatabaseFile)
	target := filepath.Join(dir, logDatabaseFile)

	if renameLogDatabase(source, target) {
		t.Fatalf("expected renameLogDatabase to report no rename")
	}
	requireMissing(t, target)

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Errorf("expected the data directory to stay empty, got %d entries", len(entries))
	}
}

// TestMigrateLogDatabaseNameUsesDataDirectory checks that the startup migration
// resolves the per-user data directory and moves the database there. The data
// directory is redirected with XDG_DATA_HOME so the test never touches the
// real one.
func TestMigrateLogDatabaseNameUsesDataDirectory(t *testing.T) {
	// Redirect the per-user data directory into a temporary directory so the
	// developer's real database is never touched.
	t.Setenv("XDG_DATA_HOME", t.TempDir())

	legacyPath, err := appDataPath(legacyLogDatabaseFile)
	if err != nil {
		t.Fatalf("could not resolve the legacy database path: %v", err)
	}
	targetPath, err := appDataPath(logDatabaseFile)
	if err != nil {
		t.Fatalf("could not resolve the database path: %v", err)
	}

	// The scope's app directory does not exist yet, like a first upgrade.
	if err := os.MkdirAll(filepath.Dir(legacyPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(legacyPath, []byte("loggings"), 0o644); err != nil {
		t.Fatal(err)
	}

	migrateLogDatabaseName()

	if got := readTestFile(t, targetPath); got != "loggings" {
		t.Errorf("migrated database = %q, want %q", got, "loggings")
	}
	requireMissing(t, legacyPath)

	// Running again is a no-op: the new name already exists.
	migrateLogDatabaseName()
	if got := readTestFile(t, targetPath); got != "loggings" {
		t.Errorf("database after a second migration = %q, want %q", got, "loggings")
	}
}

// TestMigrateLegacyDataFromCopiesAndRenames checks that files left next to the
// executable are copied into the data directory, and that the database is
// written under its current name rather than the legacy one.
func TestMigrateLegacyDataFromCopiesAndRenames(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())

	exeDir := t.TempDir()
	writeTestFile(t, exeDir, "settings.json", `{"theme":"dark"}`)
	writeTestFile(t, exeDir, legacyLogDatabaseFile, "legacy loggings")
	writeTestFile(t, exeDir, "FCCData.json", "[]")
	// A file that is not part of the legacy set must be ignored.
	writeTestFile(t, exeDir, "unrelated.txt", "ignore me")

	if got := migrateLegacyDataFrom(exeDir); got != 3 {
		t.Fatalf("migrated %d files, want 3", got)
	}

	for _, entry := range legacyDataFiles {
		path, err := appDataPath(entry.to)
		if err != nil {
			t.Fatalf("could not resolve %s: %v", entry.to, err)
		}
		want := readTestFile(t, filepath.Join(exeDir, entry.from))
		if got := readTestFile(t, path); got != want {
			t.Errorf("%s = %q, want %q", entry.to, got, want)
		}
	}

	// The database is migrated under its new name, not the legacy one.
	dbPath, err := appDataPath(logDatabaseFile)
	if err != nil {
		t.Fatal(err)
	}
	if got := readTestFile(t, dbPath); got != "legacy loggings" {
		t.Errorf("%s = %q, want %q", logDatabaseFile, got, "legacy loggings")
	}
	legacyDB, err := appDataPath(legacyLogDatabaseFile)
	if err != nil {
		t.Fatal(err)
	}
	requireMissing(t, legacyDB)

	unrelated, err := appDataPath("unrelated.txt")
	if err != nil {
		t.Fatal(err)
	}
	requireMissing(t, unrelated)
}

// TestMigrateLegacyDataFromKeepsExistingFiles checks that a file already in the
// data directory wins over the legacy copy, so re-running on every start never
// reverts newer data.
func TestMigrateLegacyDataFromKeepsExistingFiles(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())

	dbPath, err := appDataPath(logDatabaseFile)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dbPath, []byte("current loggings"), 0o644); err != nil {
		t.Fatal(err)
	}

	exeDir := t.TempDir()
	writeTestFile(t, exeDir, legacyLogDatabaseFile, "stale loggings")

	if got := migrateLegacyDataFrom(exeDir); got != 0 {
		t.Fatalf("migrated %d files, want 0", got)
	}
	if got := readTestFile(t, dbPath); got != "current loggings" {
		t.Errorf("%s = %q, want %q", logDatabaseFile, got, "current loggings")
	}
}

// TestMigrateLegacyDataFromEmptyDirectory checks that a fresh installation with
// nothing beside the executable is a quiet no-op.
func TestMigrateLegacyDataFromEmptyDirectory(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())

	if got := migrateLegacyDataFrom(t.TempDir()); got != 0 {
		t.Fatalf("migrated %d files, want 0", got)
	}
}

// TestCopyFileWritesContents checks the copy helper used by the legacy
// migration, including that no .tmp file is left behind.
func TestCopyFileWritesContents(t *testing.T) {
	dir := t.TempDir()
	src := writeTestFile(t, dir, "source.txt", "hello")
	dst := filepath.Join(dir, "nested", "target.txt")

	if err := copyFile(src, dst); err != nil {
		t.Fatalf("copyFile returned an error: %v", err)
	}
	if got := readTestFile(t, dst); got != "hello" {
		t.Errorf("copied contents = %q, want %q", got, "hello")
	}
	requireMissing(t, dst+".tmp")
	// The source is copied, not moved.
	if got := readTestFile(t, src); got != "hello" {
		t.Errorf("source contents = %q, want %q", got, "hello")
	}
}

// TestCopyFileMissingSource checks that a missing source is reported rather
// than silently creating an empty file.
func TestCopyFileMissingSource(t *testing.T) {
	dir := t.TempDir()
	err := copyFile(filepath.Join(dir, "nope.txt"), filepath.Join(dir, "out.txt"))
	if err == nil {
		t.Fatal("expected an error for a missing source file")
	}
	requireMissing(t, filepath.Join(dir, "out.txt"))
}
