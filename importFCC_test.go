package main

import "testing"

// TestParseFCCContentMapsNFToNL checks that the retired Newfoundland
// abbreviation in the FCC feed is stored as the current NL code.
func TestParseFCCContentMapsNFToNL(t *testing.T) {
	line := "|TEST|530   kHz |AM |    |UNL |Unlimited           |C  |C  |CP     |ST JOHN'S                |NF |CA |CA_1                   |1.00   kW |           |        |-       |106054     |N |46 |31 |0.1   |W |84  |21 |0.1   |-    |   0.00 km |   0.00 mi |  0.00 deg |314616    |abc   |def   |"

	data, err := parseFCCContent([]byte(line), 0, 0)
	if err != nil {
		t.Fatalf("parseFCCContent returned an error: %v", err)
	}
	if len(data) != 1 {
		t.Fatalf("expected 1 station, got %d", len(data))
	}
	if data[0].State != "NL" {
		t.Errorf("expected state NL, got %q", data[0].State)
	}
}
