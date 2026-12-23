package main

import (
	"strings"
	"time"

	// Embed the IANA time zone database so daylight saving conversions work
	// on platforms without a system zoneinfo (notably Windows).
	_ "time/tzdata"
)

// legacyTimeZoneAliases maps the old friendly Settings keys to the IANA IDs
// now stored in settings.json, so existing files migrate on load.
var legacyTimeZoneAliases = map[string]string{
	"Newfoundland":    TimeZoneNewfoundland,
	"Atlantic":        TimeZoneAtlantic,
	"Eastern":         TimeZoneEastern,
	"Central":         TimeZoneCentral,
	"Mountain":        TimeZoneMountain,
	"Pacific":         TimeZonePacific,
	"Alaska":          TimeZoneAlaska,
	"Hawaii-Aleutian": TimeZoneHawaiiAleutian,
	"Saskatchewan":    TimeZoneSaskatchewan,
	"Alberta":         TimeZoneAlberta,
	"BritishColumbia": TimeZoneBritishColumbia,
	"Yukon":           TimeZoneYukon,
	"Arizona":         TimeZoneArizona,
}

// canonicalTimeZone returns the canonical IANA ID for a stored or legacy
// time-zone value, or "" when the value is not a valid IANA zone.
func canonicalTimeZone(value string) string {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return ""
	}
	if mapped, ok := legacyTimeZoneAliases[trimmed]; ok {
		return mapped
	}
	if strings.EqualFold(trimmed, "Local") {
		return ""
	}
	if _, err := time.LoadLocation(trimmed); err != nil {
		return ""
	}
	return trimmed
}

// timeZoneFallbackOffsets is used only if loading the embedded IANA database
// fails for a configured zone.
var timeZoneFallbackOffsets = map[string]int{
	TimeZoneUTC:             0,
	TimeZoneNewfoundland:    -210,
	TimeZoneAtlantic:        -240,
	TimeZoneEastern:         -300,
	TimeZoneCentral:         -360,
	TimeZoneMountain:        -420,
	TimeZonePacific:         -480,
	TimeZoneAlaska:          -540,
	TimeZoneHawaiiAleutian:  -600,
	TimeZoneSaskatchewan:    -360,
	TimeZoneAlberta:         -360,
	TimeZoneBritishColumbia: -420,
	TimeZoneYukon:           -420,
	TimeZoneArizona:         -420,
}

// timeZoneLocation resolves a Settings time-zone value to its IANA Location.
// An empty or unknown value falls back to UTC.
func timeZoneLocation(zone string) *time.Location {
	canonical := canonicalTimeZone(zone)
	if canonical == "" {
		return time.UTC
	}
	loc, err := time.LoadLocation(canonical)
	if err != nil {
		// Should not happen with time/tzdata embedded, but keep working.
		if minutes, ok := timeZoneFallbackOffsets[canonical]; ok {
			return time.FixedZone(canonical, minutes*60)
		}
		return time.UTC
	}
	return loc
}

// utcToZoneDateTime converts a logging's stored UTC date_heard/time_heard to
// wall-clock date/time in the selected time zone, following daylight saving
// time. Unparsable values are returned unchanged.
func utcToZoneDateTime(dateHeard, timeHeard, zone string) (string, string) {
	dateStr := strings.TrimSpace(dateHeard)
	timeStr := strings.TrimSpace(timeHeard)
	if dateStr == "" {
		return dateStr, timeStr
	}
	t, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		return dateStr, timeStr
	}
	hour, minute := 0, 0
	if h, m, ok := parseImportTime(timeStr); ok {
		hour, minute = h, m
	}
	utc := time.Date(t.Year(), t.Month(), t.Day(), hour, minute, 0, 0, time.UTC)
	local := utc.In(timeZoneLocation(zone))
	return local.Format("2006-01-02"), local.Format("1504")
}
