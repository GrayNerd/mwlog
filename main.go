package main

import (
	"embed"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

// Wails uses Go's `embed` package to embed the frontend files into the binary.
// Any files in the frontend/dist folder will be embedded into the binary and
// made available to the frontend.
//
//go:embed all:frontend/dist
var assets embed.FS

// Register the events the backend emits with their data types. This is not
// required, but the binding generator picks up registered events and provides
// a typed JS API for them.
func init() {
	application.RegisterEvent[float64]("frequencyUpdate")
	application.RegisterEvent[string]("modeUpdate")
	application.RegisterEvent[bool]("connectionStatus")
	application.RegisterEvent[bool]("radioRestarted")
	application.RegisterEvent[string]("themeChanged")
	application.RegisterEvent[string]("distanceUnitChanged")
	application.RegisterEvent[string]("timeZoneChanged")
	application.RegisterEvent[LocationConfig]("locationChanged")
	application.RegisterEvent[string]("dateFormatChanged")
	application.RegisterEvent[string]("loggingListModeChanged")
	application.RegisterEvent[string]("referenceListModeChanged")
	application.RegisterEvent[string]("logbookModeChanged")
	application.RegisterEvent[LogbookFormatsPayload]("logbookFormatsChanged")
	application.RegisterEvent[Logging]("editLogging")
	application.RegisterEvent[LoggingChange]("loggingsChanged")
	application.RegisterEvent[FrequencySteps]("frequencyStepsChanged")
	application.RegisterEvent[CustomFields]("customFieldsChanged")
	application.RegisterEvent[ShackChoices]("shackChoicesChanged")
	application.RegisterEvent[AudioAttachmentChange]("audioAttachmentChanged")
	application.RegisterEvent[QSLAttachmentChange]("qslAttachmentChanged")
	application.RegisterEvent[int]("audioPlayerTarget")
	application.RegisterEvent[struct{}]("audioPlayerStop")
}

// main function serves as the application's entry point. It initializes the
// application, creates a window, and runs the application.
func main() {
	// Create an instance of the app structure (app.go is in the same package)
	app := NewApp()

	// Create a new Wails application by providing the necessary options.
	// 'Name' and 'Description' are for application metadata.
	// 'Assets' configures the asset server with the 'assets' variable pointing
	// to the embedded frontend files.
	// 'Services' is a list of Go struct instances: the frontend has access to
	// the exported methods of these instances.
	// Mac options tailor the application when running on macOS.
	wailsApp := application.New(application.Options{
		Name:        "mwlog",
		Description: "AM/MW Radio DX Logger",
		Services: []application.Service{
			application.NewService(app),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})

	// The application menu is rendered as a hamburger button in the native
	// window header bar on Linux (GNOME style). Its items are wired to the
	// app menu actions and keep their accelerators.
	wailsApp.Menu.SetApplicationMenu(app.setupMenu())

	// Create a new window with the necessary options. The saved geometry, if
	// any, overrides the default size/position.
	mainOpts := application.WebviewWindowOptions{
		Name:             "main",
		Title:            "MW Log",
		Width:            1200,
		Height:           1000,
		MinWidth:         1200,
		MinHeight:        768,
		BackgroundColour: application.NewRGB(27, 38, 54),
		URL:              "/",
		// Use the application menu in this window. On Linux, the primary-menu
		// style puts it in the native header bar as a hamburger button.
		UseApplicationMenu: true,
		Linux: application.LinuxWindow{
			MenuStyle: application.LinuxMenuStylePrimaryMenu,
		},
	}
	applySavedWindowGeometry("main", &mainOpts)
	mainWindow := wailsApp.Window.NewWithOptions(mainOpts)

	// Save the geometry of all open windows before the main window (and then
	// the auxiliary ones) are destroyed. The setting decides whether this
	// happens on exit.
	mainWindow.RegisterHook(events.Common.WindowClosing, func(_ *application.WindowEvent) {
		app.saveWindowGeometryOnExit()
	})

	// Wails packs the primary menu button at the trailing edge of the GTK
	// header bar. Move it to the leading edge so it sits on the left.
	mainWindow.OnWindowEvent(events.Common.WindowShow, func(_ *application.WindowEvent) {
		movePrimaryMenuToStart(mainWindow)
	})

	// Closing the main window must take the auxiliary windows with it.
	// Otherwise the Settings window (or any future dialog) could outlive the
	// window it belongs to and keep the application running on its own.
	mainWindow.OnWindowEvent(events.Common.WindowClosing, func(_ *application.WindowEvent) {
		for _, window := range wailsApp.Window.GetAll() {
			if window.ID() != mainWindow.ID() {
				window.Close()
			}
		}
	})

	// Run the application. This blocks until the application has been exited.
	err := wailsApp.Run()

	if err != nil {
		log.Fatal(err)
	}
}
