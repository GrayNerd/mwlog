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

func TestReportTimeZoneNormalization(t *testing.T) {
	s := Settings{TimeZone: TimeZoneCentral}.normalized()
	for i, zone := range []string{
		s.TimeZone1, s.TimeZone2, s.TimeZone3,
		s.TimeZone4, s.TimeZone5, s.TimeZone6,
	} {
		if zone != "" {
			t.Errorf("TimeZone%d = %q, want empty blank value", i+1, zone)
		}
	}

	s = Settings{
		TimeZone:  TimeZoneCentral,
		TimeZone2: TimeZoneUTC,
		TimeZone3: "Bogus",
	}.normalized()
	if s.TimeZone1 != "" {
		t.Errorf("TimeZone1 = %q, want empty", s.TimeZone1)
	}
	if s.TimeZone2 != TimeZoneUTC {
		t.Errorf("TimeZone2 = %q, want explicit UTC", s.TimeZone2)
	}
	if s.TimeZone3 != "" {
		t.Errorf("TimeZone3 = %q, want empty for invalid value", s.TimeZone3)
	}
	if got := reportOrganizationTimeZone(s, 2); got != TimeZoneUTC {
		t.Errorf("reportOrganizationTimeZone(org 2) = %q, want UTC", got)
	}
	if got := reportOrganizationTimeZone(s, 1); got != TimeZoneCentral {
		t.Errorf("reportOrganizationTimeZone(org 1) = %q, want global Central fallback", got)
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
	if err := validateReportsLocation(dir); err != nil {
		t.Errorf("existing reports directory should be valid: %v", err)
	}
	if err := validateReportsLocation(filepath.Join(dir, "missing")); err == nil {
		t.Error("expected an error for a nonexistent reports directory")
	}
	settings := Settings{
		ImportCSVLocation: " " + dir + " ",
		ExportCSVLocation: " " + dir + " ",
		ReportsLocation:   " " + dir + " ",
	}.normalized()
	if settings.ImportCSVLocation != dir || settings.ExportCSVLocation != dir ||
		settings.ReportsLocation != dir {
		t.Errorf("normalized locations = %q, %q, %q; want %q",
			settings.ImportCSVLocation, settings.ExportCSVLocation,
			settings.ReportsLocation, dir)
	}
}

// TestLoggingListModeDefaultAndNormalization checks that Dynamic is the
// default logging list mode and invalid values fall back to it.
func TestLoggingListModeDefaultAndNormalization(t *testing.T) {
	if got := defaultSettings().LoggingListMode; got != LoggingListDynamic {
		t.Errorf("default LoggingListMode = %q, want %q", got, LoggingListDynamic)
	}
	for _, tc := range []struct {
		in   string
		want string
	}{
		{"", LoggingListDynamic},
		{"bogus", LoggingListDynamic},
		{LoggingListPersistent, LoggingListPersistent},
		{LoggingListDynamic, LoggingListDynamic},
	} {
		if got := (Settings{LoggingListMode: tc.in}).normalized().LoggingListMode; got != tc.want {
			t.Errorf("normalized LoggingListMode(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

// TestReferenceListModeDefaultAndNormalization checks that Dynamic is the
// default reference list mode and invalid values fall back to it.
func TestReferenceListModeDefaultAndNormalization(t *testing.T) {
	if got := defaultSettings().ReferenceListMode; got != ReferenceListDynamic {
		t.Errorf("default ReferenceListMode = %q, want %q", got, ReferenceListDynamic)
	}
	for _, tc := range []struct {
		in   string
		want string
	}{
		{"", ReferenceListDynamic},
		{"bogus", ReferenceListDynamic},
		{ReferenceListPersistent, ReferenceListPersistent},
		{ReferenceListDynamic, ReferenceListDynamic},
	} {
		if got := (Settings{ReferenceListMode: tc.in}).normalized().ReferenceListMode; got != tc.want {
			t.Errorf("normalized ReferenceListMode(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

// TestLogbookModeDefaultAndNormalization checks that Dynamic is the default
// logbook mode and invalid values fall back to it.
func TestLogbookModeDefaultAndNormalization(t *testing.T) {
	if got := defaultSettings().LogbookMode; got != LogbookDynamic {
		t.Errorf("default LogbookMode = %q, want %q", got, LogbookDynamic)
	}
	for _, tc := range []struct {
		in   string
		want string
	}{
		{"", LogbookDynamic},
		{"bogus", LogbookDynamic},
		{LogbookPersistent, LogbookPersistent},
		{LogbookDynamic, LogbookDynamic},
	} {
		if got := (Settings{LogbookMode: tc.in}).normalized().LogbookMode; got != tc.want {
			t.Errorf("normalized LogbookMode(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

// TestLegacyTimeZoneMigration checks that old friendly zone keys migrate to
// IANA IDs while valid IANA IDs remain unchanged.
func TestLegacyTimeZoneMigration(t *testing.T) {
	s := Settings{
		TimeZone:  "Central",
		TimeZone1: "Alberta",
		TimeZone2: "BritishColumbia",
		TimeZone3: "America/New_York",
		TimeZone4: "UTC",
		TimeZone5: "Bogus",
	}.normalized()
	if s.TimeZone != "America/Chicago" {
		t.Errorf("legacy global time zone = %q, want America/Chicago", s.TimeZone)
	}
	want := []string{"America/Edmonton", "America/Vancouver", "America/New_York", "UTC", ""}
	got := []string{s.TimeZone1, s.TimeZone2, s.TimeZone3, s.TimeZone4, s.TimeZone5}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("TimeZone%d = %q, want %q", i+1, got[i], want[i])
		}
	}

	// Any valid IANA zone is accepted, not just the old curated list.
	global := Settings{TimeZone: "Europe/London", TimeZone1: "Asia/Tokyo", TimeZone2: "Africa/Nairobi"}.normalized()
	if global.TimeZone != "Europe/London" || global.TimeZone1 != "Asia/Tokyo" || global.TimeZone2 != "Africa/Nairobi" {
		t.Errorf("IANA zones not preserved: %q, %q, %q", global.TimeZone, global.TimeZone1, global.TimeZone2)
	}
}
