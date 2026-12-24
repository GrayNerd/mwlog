package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The MIT licence only grants anything while its permission notice and warranty
// disclaimer are shipped with the app, so check the embedded text is a complete
// MIT licence rather than an emptied or replaced file.
func TestLicenceInfoCarriesTheFullMITText(t *testing.T) {
	info := (&App{}).GetLicenceInfo()

	if info.LicenseName != "MIT License" {
		t.Errorf("LicenseName = %q, want %q", info.LicenseName, "MIT License")
	}
	if !strings.HasPrefix(info.LicenseText, "MIT License") {
		t.Errorf("licence text does not start with the MIT title:\n%s", firstLine(info.LicenseText))
	}

	// The licence file wraps its lines, so compare against a copy with the
	// whitespace collapsed; the required wording is what matters, not where the
	// author of the file chose to break a line.
	flat := strings.Join(strings.Fields(info.LicenseText), " ")

	// The required parts of the MIT text, each of which the licence says must be
	// included in all copies.
	for _, required := range []string{
		"Copyright (c)",
		"Permission is hereby granted, free of charge",
		"without limitation the rights",
		"to use, copy, modify, merge, publish, distribute, sublicense",
		"The above copyright notice and this permission notice shall be included in all",
		`THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND`,
		"IN NO EVENT SHALL THE AUTHORS OR COPYRIGHT HOLDERS BE LIABLE",
	} {
		if !strings.Contains(flat, required) {
			t.Errorf("licence text is missing %q", required)
		}
	}

	if info.Copyright == "" {
		t.Error("Copyright is empty; the About window would show no copyright line")
	}
	if info.Version == "" {
		t.Error("Version is empty; the About window would show no version")
	}
}

// GetLicenceInfo hands out a copy of the credits, so a caller that appends to
// the slice cannot corrupt the list for the next window.
func TestLicenceInfoCreditsAreACopy(t *testing.T) {
	first := (&App{}).GetLicenceInfo()
	if len(first.Credits) == 0 {
		t.Fatal("Credits is empty; the About window would list nothing")
	}
	original := first.Credits[0]

	first.Credits[0] = "mutated"
	if got := (&App{}).GetLicenceInfo().Credits[0]; got != original {
		t.Errorf("credits are shared, not copied: got %q, want %q", got, original)
	}
}

// The version and copyright shown in the About window mirror build/config.yml.
// If one is edited the other should be too, so fail when they disagree.
func TestAppVersionMatchesBuildConfig(t *testing.T) {
	config, err := readBuildConfig()
	if err != nil {
		t.Skipf("build/config.yml not readable: %v", err)
	}
	if !strings.Contains(config, `version: "`+appVersion+`"`) {
		t.Errorf("appVersion %q is not the version in build/config.yml", appVersion)
	}
	// Compare the copyright line itself rather than a copy of it, so the two
	// cannot drift apart without this test noticing.
	if !strings.Contains(config, `copyright: "`+appCopyright+`"`) {
		t.Errorf("appCopyright %q is not the copyright in build/config.yml", appCopyright)
	}
}

func firstLine(s string) string {
	if line, _, found := strings.Cut(s, "\n"); found {
		return line
	}
	return s
}

// readBuildConfig returns build/config.yml, whose `info` block holds the version
// and copyright the About window mirrors.
func readBuildConfig() (string, error) {
	data, err := os.ReadFile(filepath.Join("build", "config.yml"))
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// The About window shows the repository address and opens it in the browser, so
// the value has to be a real, absolute https URL on the project, not a leftover
// placeholder that a user would find but could not usefully follow.
func TestLicenceInfoHomepageIsTheProjectURL(t *testing.T) {
	info := (&App{}).GetLicenceInfo()

	if info.Homepage != appHomepage {
		t.Errorf("Homepage = %q, want %q", info.Homepage, appHomepage)
	}
	if !strings.HasPrefix(info.Homepage, "https://") {
		t.Errorf("Homepage = %q, want an absolute https URL", info.Homepage)
	}
	if info.Homepage != "https://github.com/GrayNerd/mwlog" {
		t.Errorf("Homepage = %q, want the MW Log repository (it is what OpenProjectHomepage opens)", info.Homepage)
	}
	// A trailing slash or whitespace would show oddly in the window and could
	// make the opened URL differ from the one displayed.
	if strings.TrimSpace(info.Homepage) != info.Homepage || strings.HasSuffix(info.Homepage, "/") {
		t.Errorf("Homepage = %q, want no surrounding space or trailing slash", info.Homepage)
	}
}
