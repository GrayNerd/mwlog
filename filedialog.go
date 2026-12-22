package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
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

// existingDirectory returns path trimmed when it is an existing directory,
// otherwise "".
func existingDirectory(path string) string {
	path = strings.TrimSpace(path)
	if path == "" {
		return ""
	}
	info, err := os.Stat(path)
	if err != nil || !info.IsDir() {
		return ""
	}
	return path
}

// dialogDefaultDirectory returns path when it is an existing directory. When
// path is empty (or invalid), it falls back to the user's home directory so
// the file dialogs open somewhere predictable instead of the process working
// directory.
func dialogDefaultDirectory(path string) string {
	if dir := existingDirectory(path); dir != "" {
		return dir
	}
	if home, err := os.UserHomeDir(); err == nil {
		return existingDirectory(home)
	}
	return ""
}

// chooseFile opens a file picker and returns the chosen path ("" when the user
// cancels). defaultDir, when it is an existing directory, is the directory the
// dialog opens in. On Linux it prefers zenity when available: the Wails GTK
// dialog runs inside the app process on the GTK main loop and can be slow to
// appear, while zenity is a separate process and opens immediately. Other
// platforms (and Linux without zenity) use the native Wails dialog.
func chooseFile(title, defaultDir string, filters []fileDialogFilter) (string, error) {
	dir := dialogDefaultDirectory(defaultDir)
	if runtime.GOOS == "linux" {
		if zenity, err := exec.LookPath("zenity"); err == nil {
			args := []string{"--file-selection", "--title=" + title}
			if dir != "" {
				args = append(args, "--filename="+withTrailingSeparator(dir))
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
				// zenity ran but failed (bad filter, no display, ...): fall
				// through to the Wails dialog.
			} else {
				return "", fmt.Errorf("could not open file dialog: %w", err)
			}
		}
	}

	dialog := application.Get().Dialog.OpenFile().SetTitle(title)
	if dir != "" {
		dialog = dialog.SetDirectory(dir)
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

// withTrailingSeparator adds the path separator so zenity's --filename opens
// the directory itself rather than its parent.
func withTrailingSeparator(dir string) string {
	separator := string(os.PathSeparator)
	if strings.HasSuffix(dir, separator) || strings.HasSuffix(dir, "/") {
		return dir
	}
	return dir + separator
}

// chooseDirectory opens a directory picker and returns the chosen path ("" when
// the user cancels). defaultPath, when it is an existing directory, is where the
// dialog opens.
func chooseDirectory(title, defaultPath string) (string, error) {
	dir := dialogDefaultDirectory(defaultPath)
	if runtime.GOOS == "linux" {
		if zenity, err := exec.LookPath("zenity"); err == nil {
			args := []string{"--file-selection", "--directory", "--title=" + title}
			if dir != "" {
				args = append(args, "--filename="+withTrailingSeparator(dir))
			}
			cmd := exec.Command(zenity, args...)
			var stderr bytes.Buffer
			cmd.Stderr = &stderr
			output, err := cmd.Output()
			if err == nil {
				selected := strings.TrimSpace(string(output))
				if selected == "" {
					return "", nil
				}
				if existingDirectory(selected) == "" {
					return "", fmt.Errorf("the selected location is not a directory")
				}
				return selected, nil
			}
			var exitErr *exec.ExitError
			if errors.As(err, &exitErr) {
				if exitErr.ExitCode() == 1 && stderr.Len() == 0 {
					return "", nil // cancelled
				}
			} else {
				return "", fmt.Errorf("could not open directory dialog: %w", err)
			}
		}
	}

	dialog := application.Get().Dialog.OpenFile().
		SetTitle(title).
		CanChooseDirectories(true).
		CanChooseFiles(false)
	if dir != "" {
		dialog = dialog.SetDirectory(dir)
	}
	path, err := dialog.PromptForSingleSelection()
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "cancel") {
			return "", nil
		}
		return "", fmt.Errorf("could not open directory dialog: %w", err)
	}
	if path == "" {
		return "", nil
	}
	if existingDirectory(path) == "" {
		return "", fmt.Errorf("the selected location is not a directory")
	}
	return path, nil
}

// ChooseDirectory opens a directory picker for the Settings window's File
// Locations fields. defaultPath is the directory to open in, when valid.
func (a *App) ChooseDirectory(title, defaultPath string) (string, error) {
	if strings.TrimSpace(title) == "" {
		title = "Choose Directory"
	}
	return chooseDirectory(title, defaultPath)
}

// chooseSaveFile opens a save dialog for an existing or new file and returns
// the chosen path ("" when the user cancels). defaultDir, when it is an
// existing directory, is where the dialog opens. confirmOverwrite asks the
// dialog to confirm before returning a name that already exists (only zenity
// shows it; the Wails fallback never does). Like chooseFile, Linux prefers
// zenity so the dialog appears immediately; other platforms use Wails.
func chooseSaveFile(title, defaultName, defaultDir string, confirmOverwrite bool, filters []fileDialogFilter) (string, error) {
	dir := dialogDefaultDirectory(defaultDir)
	if runtime.GOOS == "linux" {
		if zenity, err := exec.LookPath("zenity"); err == nil {
			args := []string{"--file-selection", "--save", "--title=" + title}
			if confirmOverwrite {
				args = append(args, "--confirm-overwrite")
			}
			if defaultName != "" || dir != "" {
				filename := defaultName
				if dir != "" {
					filename = withTrailingSeparator(dir) + defaultName
				}
				args = append(args, "--filename="+filename)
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
	if dir != "" {
		dialog = dialog.SetDirectory(dir)
	}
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
