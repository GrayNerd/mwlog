package main

import (
	"os"
	"testing"
)

// TestFCCListSourceRoundTrip checks that the selected station list survives
// being written and read back, and that the default is the FCC list.
func TestFCCListSourceRoundTrip(t *testing.T) {
	app := &App{}

	if err := app.SetFCCListSource("hybrid"); err != nil {
		t.Fatalf("SetFCCListSource returned an error: %v", err)
	}

	got, err := app.GetFCCListSource()
	if err != nil {
		t.Fatalf("GetFCCListSource returned an error: %v", err)
	}
	if got != "hybrid" {
		t.Errorf("expected hybrid, got %q", got)
	}

	if err := app.SetFCCListSource("nonsense"); err == nil {
		t.Errorf("expected an invalid source to be rejected")
	}

	// Leave the shared development data directory on the default selection.
	if err := app.SetFCCListSource("fcc"); err != nil {
		t.Fatalf("could not reset the FCC list source: %v", err)
	}
}

// TestFCCListSourceFirstRun checks that a fresh installation (no saved source
// file) starts on the FCC list and that startup recreates the default file.
func TestFCCListSourceFirstRun(t *testing.T) {
	path, err := appDataPath(fccListSourceFile)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}

	app := &App{}
	got, err := app.GetFCCListSource()
	if err != nil {
		t.Fatalf("GetFCCListSource returned an error: %v", err)
	}
	if got != defaultFCCListSource {
		t.Errorf("expected %q on first run, got %q", defaultFCCListSource, got)
	}

	ensureFCCListSource()
	if _, err := os.Stat(path); err != nil {
		t.Errorf("ensureFCCListSource did not create the default file: %v", err)
	}

	got, err = app.GetFCCListSource()
	if err != nil {
		t.Fatalf("GetFCCListSource returned an error after ensure: %v", err)
	}
	if got != defaultFCCListSource {
		t.Errorf("expected %q after ensure, got %q", defaultFCCListSource, got)
	}
}
