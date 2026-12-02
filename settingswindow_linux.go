//go:build linux && cgo && !gtk3 && !purego

package main

/*
#cgo pkg-config: gtk4
#include <gtk/gtk.h>

static void configureSettingsWindow(GtkWindow *window) {
	// Present the settings window as a transient dialog. Window managers draw
	// dialogs with only a close button, so it cannot be minimised.
	GtkApplication *app = gtk_window_get_application(window);
	if (app != NULL) {
		for (GList *item = gtk_application_get_windows(app);
		     item != NULL;
		     item = item->next) {
			GtkWindow *other = GTK_WINDOW(item->data);
			if (other != window) {
				gtk_window_set_transient_for(window, other);
				break;
			}
		}
	}
}
*/
import "C"

import (
	"unsafe"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// configureSettingsWindow makes the settings window a transient dialog so the
// window manager does not offer a minimise button. It must run on the GTK main
// thread, hence the InvokeAsync hop.
func configureSettingsWindow(window *application.WebviewWindow) {
	if window == nil {
		return
	}
	application.InvokeAsync(func() {
		handle := window.NativeWindow()
		if handle == nil {
			return
		}
		C.configureSettingsWindow((*C.GtkWindow)(unsafe.Pointer(handle)))
	})
}
