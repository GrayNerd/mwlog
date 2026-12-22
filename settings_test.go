package main

import (
	"os"
	"path/filepath"
	"testing"
)

// TestDialogDefaultDirectory checks that a valid configured directory is used
// and an empty/invalid one falls back to the user's home directory.
func TestDialogDefaultDirectory(t *testing.T) {
	dir := t.TempDir()
	if got := dialogDefaultDirectory(dir); got != dir {
		t.Errorf("dialogDefaultDirectory(dir) = %q, want %q", got, dir)
	}

	home, err := os.UserHomeDir()
	if err != nil {
		t.Skipf("home directory unavailable: %v", err)
	}
	expected := existingDirectory(home)
	if expected == "" {
		t.Skip("home directory does not exist")
	}
	if got := dialogDefaultDirectory(""); got != expected {
		t.Errorf("dialogDefaultDirectory(\"\") = %q, want home %q", got, expected)
	}
	if got := dialogDefaultDirectory(filepath.Join(dir, "missing")); got != expected {
		t.Errorf("dialogDefaultDirectory(missing) = %q, want home %q", got, expected)
	}
}

// TestValidateQSLLocation checks that the QSL Attach directory setting accepts
// an empty value or an existing directory and rejects missing paths and files.
func TestValidateQSLLocation(t *testing.T) {
	if err := validateQSLLocation(""); err != nil {
		t.Errorf("empty location should be valid: %v", err)
	}

	dir := t.TempDir()
	if err := validateQSLLocation(dir); err != nil {
		t.Errorf("existing directory should be valid: %v", err)
	}
	if got := (Settings{QSLAttachLocation: "  " + dir + "  "}).normalized().QSLAttachLocation; got != dir {
		t.Errorf("normalized location = %q, want %q", got, dir)
	}

	if err := validateQSLLocation(filepath.Join(dir, "missing")); err == nil {
		t.Error("expected an error for a nonexistent directory")
	}

	file := filepath.Join(dir, "file.txt")
	if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
		t.Fatalf("could not create file: %v", err)
	}
	if err := validateQSLLocation(file); err == nil {
		t.Error("expected an error for a file path")
	}

	if err := validateAudioLoadLocation(""); err != nil {
		t.Errorf("empty audio location should be valid: %v", err)
	}
	if err := validateAudioLoadLocation(dir); err != nil {
		t.Errorf("existing audio directory should be valid: %v", err)
	}
	if err := validateAudioLoadLocation(filepath.Join(dir, "missing")); err == nil {
		t.Error("expected an error for a nonexistent audio directory")
	}
	if got := (Settings{AudioLoadLocation: " " + dir + " "}).normalized().AudioLoadLocation; got != dir {
		t.Errorf("normalized audio location = %q, want %q", got, dir)
	}

	if err := validateImportCSVLocation(dir); err != nil {
		t.Errorf("existing import CSV directory should be valid: %v", err)
	}
	if err := validateImportCSVLocation(filepath.Join(dir, "missing")); err == nil {
		t.Error("expected an error for a nonexistent import CSV directory")
	}
	if err := validateExportCSVLocation(dir); err != nil {
		t.Errorf("existing export CSV directory should be valid: %v", err)
	}
	if err := validateExportCSVLocation(filepath.Join(dir, "missing")); err == nil {
		t.Error("expected an error for a nonexistent export CSV directory")
	}
	settings := Settings{
		ImportCSVLocation: " " + dir + " ",
		ExportCSVLocation: " " + dir + " ",
	}.normalized()
	if settings.ImportCSVLocation != dir || settings.ExportCSVLocation != dir {
		t.Errorf("normalized CSV locations = %q, %q; want %q",
			settings.ImportCSVLocation, settings.ExportCSVLocation, dir)
	}
}
