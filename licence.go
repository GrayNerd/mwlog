package main

import (
	_ "embed"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// appVersion is shown in the About window. It mirrors `info.version` in
// build/config.yml; the build assets do not inject it into the binary, so it is
// declared once here rather than read from a file at run time.
const appVersion = "0.1.1-alpha"

// appCopyright is the copyright line printed above the licence text. It
// matches `info.copyright` in build/config.yml, and licence_test.go fails if the
// two drift apart.
const appCopyright = "(c) 2026, Kenneth W. Boyd"

// appHomepage is the project's repository. The About window shows it so a reader
// of an installed copy can find the source, the issues and the manual.
const appHomepage = "https://github.com/GrayNerd/mwlog"

// licenceText is the full MIT licence, embedded so the About window shows
// exactly the file shipped in the repository rather than a copy that can drift.
//
//go:embed LICENSE
var licenceText string

// thirdPartyCredits are the libraries, data sources and map data the
// application is built from. They keep their own licences, which are listed
// here so the About window can point a reader at each one.
var thirdPartyCredits = []string{
	"Wails v3 (MIT) - desktop application framework - https://wails.io/",
	"Svelte (MIT) - user interface framework - https://svelte.dev/",
	"Tabulator (MIT) - data tables - https://tabulator.info/",
	"OpenLayers (BSD-2-Clause) - map window - https://openlayers.org/",
	"Hamlib (LGPL-2.1) - radio control, used through rigctld - https://hamlib.github.io/",
	"SunCalc (BSD-2-Clause) - sunrise/sunset calculations - https://github.com/mourner/suncalc",
	"go-sqlite3 (MIT) - database driver - https://github.com/mattn/go-sqlite3",
	"Map data (c) OpenStreetMap contributors (ODbL) - https://www.openstreetmap.org/copyright",
	"FCC and ISED station data - public reference data from the respective agencies",
}

// LicenceInfo is everything the About window displays: what the application is,
// who holds the copyright, where its source lives, the full licence text and the
// third-party credits.
type LicenceInfo struct {
	Name        string   `json:"name"`
	Version     string   `json:"version"`
	Description string   `json:"description"`
	Copyright   string   `json:"copyright"`
	Homepage    string   `json:"homepage"`
	LicenseName string   `json:"licenseName"`
	LicenseText string   `json:"licenseText"`
	Credits     []string `json:"credits"`
}

// GetLicenceInfo returns the copyright and licence details for the About
// window. The licence text is the embedded LICENSE file, so the MIT permission
// notice travels with the binary as the licence requires.
func (a *App) GetLicenceInfo() LicenceInfo {
	return LicenceInfo{
		Name:        "MW Log",
		Version:     appVersion,
		Description: "AM/MW Radio DX Logger",
		Copyright:   appCopyright,
		Homepage:    appHomepage,
		LicenseName: "MIT License",
		LicenseText: strings.TrimSpace(licenceText),
		Credits:     append([]string(nil), thirdPartyCredits...),
	}
}

// OpenProjectHomepage opens the project's repository in the user's web browser.
// The About window calls this instead of the URL being a plain link, because a
// link would otherwise navigate the webview away from the application with no
// way back. It reuses the same browser helper as the attachment viewer.
func (a *App) OpenProjectHomepage() error {
	return application.Get().Browser.OpenURL(appHomepage)
}

// ShowAboutDialog opens the About window (or focuses it if already open). It
// shows the version, the copyright and the full MIT licence text, so the
// required permission notice is reachable from inside the application.
func (a *App) ShowAboutDialog() {
	if w, exists := application.Get().Window.GetByName("about"); exists {
		w.Focus()
		return
	}

	opts := application.WebviewWindowOptions{
		Name:             "about",
		Title:            "About MW Log",
		Width:            640,
		Height:           600,
		MinWidth:         480,
		MinHeight:        420,
		InitialPosition:  application.WindowCentered,
		URL:              "/#about",
		BackgroundColour: themeBackground(a.currentSettings().Theme),
		// Like the other dialogs, the About window gets an empty menu so it
		// does not fall back to the application menu.
		Linux: application.LinuxWindow{
			Menu: application.NewMenu(),
		},
	}
	applySavedWindowGeometry("about", &opts)
	application.Get().Window.NewWithOptions(opts)
}
