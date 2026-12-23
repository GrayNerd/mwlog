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

// TestIANAZoneOffsets checks that the fixed-offset and DST-observing zones all
// resolve through IANA data (including Alberta and British Columbia in winter
// and summer).
func TestIANAZoneOffsets(t *testing.T) {
	cases := []struct {
		zone       string
		wantSummer string
		wantWinter string
	}{
		{TimeZoneSaskatchewan, "1800", "1800"},
		{TimeZoneAlberta, "1800", "1900"},
		{TimeZoneBritishColumbia, "1900", "2000"},
		{TimeZoneYukon, "1900", "1900"},
		{TimeZoneArizona, "1900", "1900"},
	}
	for _, tc := range cases {
		for _, season := range []struct {
			name, date, want string
		}{
			{"summer", "2026-07-15", tc.wantSummer},
			{"winter", "2026-01-15", tc.wantWinter},
		} {
			gotDate, gotTime := convertImportDateTimeToUTC(season.date, "1200", tc.zone)
			if gotDate != season.date || gotTime != season.want {
				t.Errorf("%s %s to UTC = %s %s, want %s %s",
					tc.zone, season.name, gotDate, gotTime, season.date, season.want)
			}
			if d, tm := utcToZoneDateTime(season.date, season.want, tc.zone); d != season.date || tm != "1200" {
				t.Errorf("%s %s from UTC = %s %s, want %s 1200",
					tc.zone, season.name, d, tm, season.date)
			}
		}
	}

	// The Settings validator must accept the IANA zone IDs.
	if got := (Settings{TimeZone: TimeZoneSaskatchewan}).normalized().TimeZone; got != TimeZoneSaskatchewan {
		t.Errorf("normalized time zone = %q, want %q", got, TimeZoneSaskatchewan)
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
