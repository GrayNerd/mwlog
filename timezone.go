package main

import (
	"strings"
	"time"

	// Embed the IANA time zone database so daylight saving conversions work
	// on platforms without a system zoneinfo (notably Windows).
	_ "time/tzdata"
)

// timeZoneLocations maps each Settings time zone key to an IANA zone, so
// wall-clock <-> UTC conversions follow daylight saving time.
var timeZoneLocations = map[string]string{
	TimeZoneUTC:            "UTC",
	TimeZoneNewfoundland:   "America/St_Johns",
	TimeZoneAtlantic:       "America/Halifax",
	TimeZoneEastern:        "America/New_York",
	TimeZoneCentral:        "America/Chicago",
	TimeZoneMountain:       "America/Denver",
	TimeZonePacific:        "America/Los_Angeles",
	TimeZoneAlaska:         "America/Anchorage",
	TimeZoneHawaiiAleutian: "Pacific/Honolulu",
}

// timeZoneFixedOffsets maps zones that never observe daylight saving time to
// their fixed standard offset in minutes east of UTC.
var timeZoneFixedOffsets = map[string]int{
	TimeZoneSaskatchewan:    -360, // CST year-round
	TimeZoneAlberta:         -360, // Alberta Time (permanent DST) year-round
	TimeZoneBritishColumbia: -420, // Pacific Time (permanent DST) year-round
	TimeZoneYukon:           -420, // MST year-round
	TimeZoneArizona:         -420, // MST year-round
}

// timeZoneLocation resolves a Settings time zone key to its IANA Location.
// An empty or unknown key falls back to UTC.
func timeZoneLocation(zone string) *time.Location {
	if minutes, ok := timeZoneFixedOffsets[zone]; ok {
		return time.FixedZone(zone, minutes*60)
	}
	name, ok := timeZoneLocations[zone]
	if !ok {
		return time.UTC
	}
	loc, err := time.LoadLocation(name)
	if err != nil {
		// Should not happen with time/tzdata embedded, but keep working.
		if minutes, ok := timeZoneOffsets[zone]; ok {
			return time.FixedZone(zone, minutes*60)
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
