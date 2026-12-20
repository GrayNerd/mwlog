package main

import (
	"bytes"
	"errors"
	"fmt"
	"os/exec"
	"runtime"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// fileDialogFilter describes a file-type filter offered in a picker dialog.
type fileDialogFilter struct {
	name     string
	patterns []string
}

// chooseFile opens a file picker and returns the chosen path ("" when the user
// cancels). On Linux it prefers zenity when available: the Wails GTK dialog
// runs inside the app process on the GTK main loop and can be slow to appear,
// while zenity is a separate process and opens immediately. Other platforms
// (and Linux without zenity) use the native Wails dialog.
func chooseFile(title string, filters []fileDialogFilter) (string, error) {
	if runtime.GOOS == "linux" {
		if zenity, err := exec.LookPath("zenity"); err == nil {
			args := []string{"--file-selection", "--title=" + title}
			for _, f := range filters {
				args = append(args, "--file-filter="+f.name+" | "+strings.Join(f.patterns, " "))
			}
			cmd := exec.Command(zenity, args...)
			var stderr bytes.Buffer
			cmd.Stderr = &stderr
			output, err := cmd.Output()
			if err == nil {
				return strings.TrimSpace(string(output)), nil
			}
			var exitErr *exec.ExitError
			if errors.As(err, &exitErr) {
				// zenity exits 1 both when the user cancels and when it
				// fails; it only explains failures on stderr.
				if exitErr.ExitCode() == 1 && stderr.Len() == 0 {
					return "", nil // cancelled
				}
				// zenity ran but failed (bad filter, no display, ...): fall
				// through to the Wails dialog.
			} else {
				return "", fmt.Errorf("could not open file dialog: %w", err)
			}
		}
	}

	dialog := application.Get().Dialog.OpenFile().SetTitle(title)
	for _, f := range filters {
		dialog = dialog.AddFilter(f.name, strings.Join(f.patterns, ";"))
	}
	path, err := dialog.PromptForSingleSelection()
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "cancel") {
			return "", nil
		}
		return "", fmt.Errorf("could not open file dialog: %w", err)
	}
	return path, nil
}

// chooseSaveFile opens a save dialog for an existing or new file and returns
// the chosen path ("" when the user cancels). Like chooseFile, Linux prefers
// zenity so the dialog appears immediately; other platforms use Wails.
func chooseSaveFile(title, defaultName string, filters []fileDialogFilter) (string, error) {
	if runtime.GOOS == "linux" {
		if zenity, err := exec.LookPath("zenity"); err == nil {
			args := []string{
				"--file-selection", "--save", "--confirm-overwrite",
				"--title=" + title,
			}
			if defaultName != "" {
				args = append(args, "--filename="+defaultName)
			}
			for _, f := range filters {
				args = append(args, "--file-filter="+f.name+" | "+strings.Join(f.patterns, " "))
			}
			cmd := exec.Command(zenity, args...)
			var stderr bytes.Buffer
			cmd.Stderr = &stderr
			output, err := cmd.Output()
			if err == nil {
				return strings.TrimSpace(string(output)), nil
			}
			var exitErr *exec.ExitError
			if errors.As(err, &exitErr) {
				// zenity exits 1 both when the user cancels and when it
				// fails; it only explains failures on stderr.
				if exitErr.ExitCode() == 1 && stderr.Len() == 0 {
					return "", nil // cancelled
				}
			} else {
				return "", fmt.Errorf("could not open file dialog: %w", err)
			}
		}
	}

	dialog := application.Get().Dialog.SaveFile().SetMessage(title)
	if defaultName != "" {
		dialog = dialog.SetFilename(defaultName)
	}
	for _, f := range filters {
		dialog = dialog.AddFilter(f.name, strings.Join(f.patterns, ";"))
	}
	path, err := dialog.PromptForSingleSelection()
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "cancel") {
			return "", nil
		}
		return "", fmt.Errorf("could not open file dialog: %w", err)
	}
	return path, nil
}
