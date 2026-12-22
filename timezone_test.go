package main

import (
	"testing"
	"time"
)

// TestConvertImportDateTimeToUTCDST checks wall-clock -> UTC conversion uses
// the daylight saving offset for the date (Central: UTC-6 winter, UTC-5
// summer).
func TestConvertImportDateTimeToUTCDST(t *testing.T) {
	cases := []struct {
		name     string
		date     string
		wantDate string
		wantTime string
	}{
		{"winter", "2026-01-15", "2026-01-15", "1800"},
		{"summer", "2026-07-15", "2026-07-15", "1700"},
		// The day before the US spring change (2026-03-08) is still CST.
		{"before spring change", "2026-03-07", "2026-03-07", "1800"},
		// The day after is CDT.
		{"after spring change", "2026-03-09", "2026-03-09", "1700"},
	}
	for _, tc := range cases {
		gotDate, gotTime := convertImportDateTimeToUTC(tc.date, "1200", TimeZoneCentral)
		if gotDate != tc.wantDate || gotTime != tc.wantTime {
			t.Errorf("%s: convertImportDateTimeToUTC(%s 1200) = %s %s, want %s %s",
				tc.name, tc.date, gotDate, gotTime, tc.wantDate, tc.wantTime)
		}
	}
}

// TestUTCToZoneDateTimeDST checks UTC -> wall-clock conversion applies DST for
// the given instant.
func TestUTCToZoneDateTimeDST(t *testing.T) {
	if d, tm := utcToZoneDateTime("2026-01-15", "1800", TimeZoneCentral); d != "2026-01-15" || tm != "1200" {
		t.Errorf("winter conversion = %s %s, want 2026-01-15 1200", d, tm)
	}
	if d, tm := utcToZoneDateTime("2026-07-15", "1700", TimeZoneCentral); d != "2026-07-15" || tm != "1200" {
		t.Errorf("summer conversion = %s %s, want 2026-07-15 1200", d, tm)
	}
	// 04:20 UTC on 1 January is still 31 December in Central (winter -6).
	if d, tm := utcToZoneDateTime("2027-01-01", "0420", TimeZoneCentral); d != "2026-12-31" || tm != "2220" {
		t.Errorf("new-year conversion = %s %s, want 2026-12-31 2220", d, tm)
	}
}

// TestNoDSTZones checks that the Saskatchewan/Alberta/BC/Yukon/Arizona choices
// keep their standard offset in summer.
func TestNoDSTZones(t *testing.T) {
	cases := []struct {
		zone     string
		wantTime string
	}{
		{TimeZoneSaskatchewan, "1800"},
		{TimeZoneAlberta, "1900"},
		{TimeZoneBritishColumbia, "2000"},
		{TimeZoneYukon, "1900"},
		{TimeZoneArizona, "1900"},
	}
	for _, tc := range cases {
		// Summer date: a DST-observing equivalent would be one hour earlier UTC.
		gotDate, gotTime := convertImportDateTimeToUTC("2026-07-15", "1200", tc.zone)
		if gotDate != "2026-07-15" || gotTime != tc.wantTime {
			t.Errorf("%s summer to UTC = %s %s, want 2026-07-15 %s",
				tc.zone, gotDate, gotTime, tc.wantTime)
		}
		if d, tm := utcToZoneDateTime("2026-07-15", tc.wantTime, tc.zone); d != "2026-07-15" || tm != "1200" {
			t.Errorf("%s summer from UTC = %s %s, want 2026-07-15 1200", tc.zone, d, tm)
		}
	}

	// The Settings validator must accept the new zone keys.
	if got := (Settings{TimeZone: TimeZoneSaskatchewan}).normalized().TimeZone; got != TimeZoneSaskatchewan {
		t.Errorf("normalized time zone = %q, want Saskatchewan", got)
	}
}

// TestFormatSunTimeDST checks sunrise/sunset times are shifted by the DST
// offset for the date.
func TestFormatSunTimeDST(t *testing.T) {
	jan := time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)
	jul := time.Date(2026, 7, 15, 0, 0, 0, 0, time.UTC)
	if got := formatSunTime(720, jan, TimeZoneCentral); got != "0600" {
		t.Errorf("winter sun time = %s, want 0600", got)
	}
	if got := formatSunTime(720, jul, TimeZoneCentral); got != "0700" {
		t.Errorf("summer sun time = %s, want 0700", got)
	}
}
