//go:build linux && cgo && !gtk3 && !purego

package main

/*
#cgo pkg-config: gtk4
#include <gtk/gtk.h>

static GtkWidget *findMenuButton(GtkWidget *widget) {
	if (GTK_IS_MENU_BUTTON(widget)) {
		return widget;
	}
	for (GtkWidget *child = gtk_widget_get_first_child(widget);
	     child != NULL;
	     child = gtk_widget_get_next_sibling(child)) {
		GtkWidget *found = findMenuButton(child);
		if (found != NULL) {
			return found;
		}
	}
	return NULL;
}

static void movePrimaryMenuToStart(GtkWindow *window) {
	GtkWidget *titlebar = gtk_window_get_titlebar(window);
	if (titlebar == NULL || !GTK_IS_HEADER_BAR(titlebar)) {
		return;
	}

	// Wails packs its primary-menu button at the trailing edge of the header
	// bar (inside the end box). Move that same button into the leading edge so
	// the hamburger appears on the left.
	GtkWidget *menuButton = findMenuButton(titlebar);
	if (menuButton == NULL) {
		return;
	}

	g_object_ref(menuButton);
	gtk_widget_unparent(menuButton);
	gtk_header_bar_pack_start(GTK_HEADER_BAR(titlebar), menuButton);
	g_object_unref(menuButton);
}
*/
import "C"

import (
	"unsafe"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// movePrimaryMenuToStart moves the native GTK primary-menu button from the
// right side of the window header bar to the left. It must run on the GTK main
// thread, hence the InvokeAsync hop.
func movePrimaryMenuToStart(window *application.WebviewWindow) {
	if window == nil {
		return
	}

	application.InvokeAsync(func() {
		handle := window.NativeWindow()
		if handle == nil {
			return
		}
		C.movePrimaryMenuToStart((*C.GtkWindow)(unsafe.Pointer(handle)))
	})
}
