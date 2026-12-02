//go:build !linux || !cgo || gtk3 || purego

package main

import "github.com/wailsapp/wails/v3/pkg/application"

// configureSettingsWindow is a no-op on platforms that do not use the GTK4
// dialog window handling.
func configureSettingsWindow(_ *application.WebviewWindow) {}
