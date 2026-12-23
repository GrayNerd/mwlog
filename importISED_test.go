package main

import (
	"math"
	"testing"
)

func TestParseDBFCoordinate(t *testing.T) {
	cases := []struct {
		raw  string
		want float64
	}{
		{"514011", 51 + 40.0/60 + 11.0/3600},
		{"1211727", 121 + 17.0/60 + 27.0/3600},
		{"805459", 80 + 54.0/60 + 59.0/3600},
		{"", 0},
		{"-453000", -(45 + 30.0/60)},
		{"48.6097", 48.6097},
	}

	for _, c := range cases {
		got := parseDBFCoordinate(c.raw)
		if math.Abs(got-c.want) > 1e-9 {
			t.Errorf("parseDBFCoordinate(%q) = %v, want %v", c.raw, got, c.want)
		}
	}
}

func TestWattsToKilowatts(t *testing.T) {
	cases := map[string]string{
		"1000": "1",
		"40":   "0.04",
		"5":    "0.005",
		"0":    "0",
		"":     "",
		"bad":  "",
	}

	for raw, want := range cases {
		if got := wattsToKilowatts(raw); got != want {
			t.Errorf("wattsToKilowatts(%q) = %q, want %q", raw, got, want)
		}
	}
}

func TestMergeISEDStation(t *testing.T) {
	first := CSVRow{
		Khz:        "  970",
		Country:    "United States",
		Station:    "WAMD",
		City:       "Aberdeen",
		State:      "MD",
		DayPower:   "0",
		NightPower: "0.5",
		Latitude:   39.5,
		Longitude:  -76.2,
	}
	second := CSVRow{
		Khz:        "  970",
		Country:    "United States",
		Station:    "WAMD",
		City:       "Hickory Hills",
		State:      "MD",
		DayPower:   "0.3",
		NightPower: "0.06",
		Latitude:   39.57,
		Longitude:  -76.35,
		Status:     "CP",
	}

	mergeISEDStation(&first, second, 0, 0)

	if first.City != "Aberdeen" {
		t.Errorf("city should keep the first listing, got %q", first.City)
	}
	if first.DayPower != "0.3" {
		t.Errorf("zero day power should take the second listing, got %q", first.DayPower)
	}
	if first.NightPower != "0.5" {
		t.Errorf("non-zero night power should be kept, got %q", first.NightPower)
	}
	if first.Latitude != 39.5 || first.Longitude != -76.2 {
		t.Errorf("present coordinates should be kept, got %v,%v", first.Latitude, first.Longitude)
	}
	if first.Status != "CP" {
		t.Errorf("missing status should take the second listing, got %q", first.Status)
	}

	empty := CSVRow{Station: "TEST", Khz: "  600", Latitude: 0, Longitude: 0}
	mergeISEDStation(&empty, CSVRow{
		City:      "Somewhere",
		Latitude:  45,
		Longitude: -75,
		Status:    "CP",
	}, 0, 0)
	if empty.City != "Somewhere" || empty.Status != "CP" {
		t.Errorf("missing fields were not filled: %+v", empty)
	}
	if empty.Latitude != 45 || empty.Longitude != -75 {
		t.Errorf("missing coordinates were not filled: %+v", empty)
	}
	if empty.Distance == 0 || empty.Bearing == 0 {
		t.Errorf("distance and bearing should follow the filled coordinates: %+v", empty)
	}
}

func TestWithCityCoordinates(t *testing.T) {
	cities := map[string]cityCoordinate{
		isedCityKey("IL", "Addison"): {latitude: 41.9, longitude: -88.0},
	}

	lat, lon := withCityCoordinates("IL", "Addison", 0, 0, cities)
	if lat != 41.9 || lon != -88.0 {
		t.Errorf("missing coordinates were not replaced: %v,%v", lat, lon)
	}

	lat, lon = withCityCoordinates("IL", "Addison", 40.1, -87.2, cities)
	if lat != 40.1 || lon != -87.2 {
		t.Errorf("present coordinates should be kept: %v,%v", lat, lon)
	}

	lat, lon = withCityCoordinates("ON", "Toronto", 0, -79.4, cities)
	if lat != 0 || lon != -79.4 {
		t.Errorf("unknown city should leave coordinates unchanged: %v,%v", lat, lon)
	}

	if isedCityKey(" il ", " addison ") != "IL|ADDISON" {
		t.Errorf("unexpected city key: %q", isedCityKey(" il ", " addison "))
	}
}

func TestISEDCountry(t *testing.T) {
	cases := map[string]string{
		"ON": "Canada",
		"NF": "Canada",
		"TX": "United States",
		"DC": "United States",
		"PR": "United States",
		"VI": "United States",
		"GU": "United States",
		"CU": "Cuba",
		"ZA": "Mexico",
		"":   "",
	}

	for code, want := range cases {
		if got := isedCountry(code); got != want {
			t.Errorf("isedCountry(%q) = %q, want %q", code, got, want)
		}
	}
}

func TestNormalizeISEDCallSign(t *testing.T) {
	cases := []struct {
		country   string
		callSign  string
		state     string
		city      string
		wantCall  string
		wantState string
		wantKeep  bool
	}{
		{"United States", "WABC", "NY", "New York", "WABC", "", true},
		{"United States", "WARF-1", "OH", "Akron", "WARF-1", "", true},
		{"United States", "KXRO-CL2667", "WA", "Aberdeen", "KXRO-CL2667", "", true},
		{"United States", "PROSSER", "WA", "Prosser", "", "", false},
		{"United States", "ADAK", "AK", "Adak", "", "", false},
		{"United States", "WC2XZZ", "OH", "Cincinnati", "", "", false},
		{"United States", "KK2XDA", "TX", "Forest Hill", "", "", false},
		{"United States", "WNML_WNOX", "TN", "Knoxville", "", "", false},
		{"United States", "1230WABC", "NY", "New York", "WABC", "CP", true},
		{"United States", "1230TXAB", "TX", "Abilene", "", "", false},
		{"United States", "1140WAAB", "WA", "Aberdeen", "", "", false},
		{"United States", "1130WAAI", "WA", "Airway Heights", "", "", false},
		{"United States", "1580WACO", "WA", "College Place", "", "", false},
		{"Canada", "CFSR", "BC", "Abbotsford", "CFSR", "", true},
		{"Canada", "VOCM", "NL", "St. John's", "VOCM", "", true},
		{"Canada", "VOWR", "NL", "St. John's", "VOWR", "", true},
		{"Canada", "PROSSER", "BC", "Abbotsford", "", "", false},
		{"Canada", "THUNDER", "ON", "Thunder Bay", "", "", false},
		{"Canada", "CFBN   1", "ON", "Toronto", "", "", false},
		{"Canada", "850CFSR", "BC", "Abbotsford", "CFSR", "CP", true},
		{"Canada", "970CBZ", "NB", "Fredericton", "CBZ", "CP", true},
		{"Canada", "1340CHVR2", "ON", "Arnprior", "CHVR2", "CP", true},
		{"Canada", "1240CFOB-1", "ON", "Atikokan", "CFOB-1", "CP", true},
		{"Canada", "1350CJLM(1)", "QC", "Joliette", "CJLM(1)", "CP", true},
		{"Canada", "740ASHCRO", "BC", "Ashcroft", "", "", false},
		{"Canada", "1360CALGAR", "AB", "Calgary", "", "", false},
		{"Mexico", "123XEQ", "ZA", "Zacatecas", "123XEQ", "", true},
		{"Mexico", "XENVA-107", "HI", "Huayacocotla", "XENVA-107", "", true},
		{"Mexico", "XEAX(1470)", "CL", "Parras", "", "", false},
		{"Mexico", "SN.CRISTOBAL", "CS", "Sn Cristobal", "", "", false},
		{"Bahamas", "ZNS-1(OP)", "BA", "Nassau", "", "", false},
	}

	for _, c := range cases {
		call, status, keep := normalizeISEDCallSign(c.country, c.callSign, c.state, c.city)
		if call != c.wantCall || status != c.wantState || keep != c.wantKeep {
			t.Errorf(
				"normalizeISEDCallSign(%q, %q, %q, %q) = (%q, %q, %v), want (%q, %q, %v)",
				c.country, c.callSign, c.state, c.city, call, status, keep,
				c.wantCall, c.wantState, c.wantKeep,
			)
		}
	}
}
