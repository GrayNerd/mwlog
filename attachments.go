package main

import (
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

// ClearPendingAttachments discards attachments chosen for an unsaved logging.
func (a *App) ClearPendingAttachments() {
	a.pendingAttachMu.Lock()
	a.pendingQSL = nil
	a.pendingQSLSet = false
	a.pendingAudio = nil
	a.pendingAudioSet = false
	a.pendingAttachMu.Unlock()
}

// pendingAttachments returns copies of the attachments chosen for the next
// logging. They are only cleared (ClearPendingAttachments) once the logging
// has been saved, so a failed insert does not lose the chosen files.
func (a *App) pendingAttachments() (qsl []byte, audio []byte) {
	a.pendingAttachMu.Lock()
	defer a.pendingAttachMu.Unlock()
	if a.pendingQSLSet {
		qsl = append([]byte(nil), a.pendingQSL...)
	}
	if a.pendingAudioSet {
		audio = append([]byte(nil), a.pendingAudio...)
	}
	return qsl, audio
}

// PickQSLAttachment opens a file dialog for a jpg, txt or pdf file. When
// loggingID > 0 the file is stored in that logging's qsl_attach column;
// otherwise it is held for the next AddLogging call. It reports whether a
// file was selected.
func (a *App) PickQSLAttachment(loggingID int) (bool, error) {
	path, err := chooseFile("Attach QSL", a.currentSettings().QSLAttachLocation, []fileDialogFilter{
		{name: "QSL files", patterns: []string{"*.jpg", "*.jpeg", "*.txt", "*.pdf"}},
		{name: "All files", patterns: []string{"*"}},
	})
	if err != nil {
		return false, err
	}
	if path == "" {
		return false, nil
	}

	content, err := readAttachmentFile(path, 100<<20)
	if err != nil {
		return false, err
	}

	if loggingID > 0 {
		result, err := a.db.Exec("UPDATE loggings SET qsl_attach=? WHERE id=?", content, loggingID)
		if err != nil {
			return false, fmt.Errorf("failed to save QSL attachment: %w", err)
		}
		if rows, err := result.RowsAffected(); err == nil && rows == 0 {
			return false, fmt.Errorf("no logging found with ID %d", loggingID)
		}
		return true, nil
	}

	a.pendingAttachMu.Lock()
	a.pendingQSL = content
	a.pendingQSLSet = true
	a.pendingAttachMu.Unlock()
	return true, nil
}

// PickAudioAttachment opens a file dialog for an audio file. When loggingID > 0
// the file is stored in that logging's audio_attach column; otherwise it is
// held for the next AddLogging call. It reports whether a file was selected.
func (a *App) PickAudioAttachment(loggingID int) (bool, error) {
	path, err := chooseFile("Load Audio", a.currentSettings().AudioLoadLocation, []fileDialogFilter{
		{name: "Audio files", patterns: []string{"*.mp3", "*.wav", "*.ogg", "*.m4a", "*.aac", "*.flac"}},
		{name: "All files", patterns: []string{"*"}},
	})
	if err != nil {
		return false, err
	}
	if path == "" {
		return false, nil
	}

	// Audio is played back through the webview as a base64 data URL, so keep
	// it small enough that the encoded copy still fits comfortably in memory.
	content, err := readAttachmentFile(path, 20<<20)
	if err != nil {
		return false, err
	}

	if loggingID > 0 {
		result, err := a.db.Exec("UPDATE loggings SET audio_attach=? WHERE id=?", content, loggingID)
		if err != nil {
			return false, fmt.Errorf("failed to save audio attachment: %w", err)
		}
		if rows, err := result.RowsAffected(); err == nil && rows == 0 {
			return false, fmt.Errorf("no logging found with ID %d", loggingID)
		}
		a.notifyAudioAttachmentChanged(loggingID, true)
		return true, nil
	}

	a.pendingAttachMu.Lock()
	a.pendingAudio = content
	a.pendingAudioSet = true
	a.pendingAttachMu.Unlock()
	a.notifyAudioAttachmentChanged(loggingID, true)
	return true, nil
}

// readAttachmentFile reads a picked file, refusing files larger than
// maxBytes so huge blobs never reach the database or the webview.
func readAttachmentFile(path string, maxBytes int64) ([]byte, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, fmt.Errorf("could not read attachment: %w", err)
	}
	if info.Size() > maxBytes {
		return nil, fmt.Errorf("attachment is larger than %d MB", maxBytes>>20)
	}
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("could not read attachment: %w", err)
	}
	if len(content) == 0 {
		return nil, fmt.Errorf("the selected file is empty")
	}
	return content, nil
}

func (a *App) getQSLBlob(loggingID int) ([]byte, error) {
	if loggingID <= 0 {
		a.pendingAttachMu.Lock()
		defer a.pendingAttachMu.Unlock()
		if !a.pendingQSLSet || len(a.pendingQSL) == 0 {
			return nil, fmt.Errorf("no QSL attachment has been selected")
		}
		return append([]byte(nil), a.pendingQSL...), nil
	}
	var content []byte
	if err := a.db.QueryRow("SELECT qsl_attach FROM loggings WHERE id=?", loggingID).Scan(&content); err != nil {
		return nil, fmt.Errorf("could not load QSL attachment: %w", err)
	}
	if len(content) == 0 {
		return nil, fmt.Errorf("no QSL attachment is saved")
	}
	return content, nil
}

func (a *App) getAudioBlob(loggingID int) ([]byte, error) {
	if loggingID <= 0 {
		a.pendingAttachMu.Lock()
		defer a.pendingAttachMu.Unlock()
		if !a.pendingAudioSet || len(a.pendingAudio) == 0 {
			return nil, fmt.Errorf("no audio attachment has been selected")
		}
		return append([]byte(nil), a.pendingAudio...), nil
	}
	var content []byte
	if err := a.db.QueryRow("SELECT audio_attach FROM loggings WHERE id=?", loggingID).Scan(&content); err != nil {
		return nil, fmt.Errorf("could not load audio attachment: %w", err)
	}
	if len(content) == 0 {
		return nil, fmt.Errorf("no audio attachment is saved")
	}
	return content, nil
}

// clearAudioBlob removes the audio attachment for loggingID. An unsaved logging
// (ID 0) only has a pending attachment in memory, so that is discarded instead.
func (a *App) clearAudioBlob(loggingID int) error {
	if loggingID <= 0 {
		a.pendingAttachMu.Lock()
		a.pendingAudio = nil
		a.pendingAudioSet = false
		a.pendingAttachMu.Unlock()
		return nil
	}

	result, err := a.db.Exec("UPDATE loggings SET audio_attach=NULL WHERE id=?", loggingID)
	if err != nil {
		return fmt.Errorf("failed to delete audio attachment: %w", err)
	}
	if rows, err := result.RowsAffected(); err == nil && rows == 0 {
		return fmt.Errorf("no logging found with ID %d", loggingID)
	}
	return nil
}

// DeleteAudioAttachment deletes the audio attachment for loggingID (or the
// pending one for an unsaved logging) and tells the main window so the form's
// Play button reverts to Load.
func (a *App) DeleteAudioAttachment(loggingID int) error {
	if err := a.clearAudioBlob(loggingID); err != nil {
		return err
	}
	application.Get().Event.Emit(audioAttachmentChangedEvent, AudioAttachmentChange{LoggingID: loggingID, HasAudio: false})
	return nil
}

// clearQSLBlob removes the QSL attachment for loggingID. An unsaved logging
// (ID 0) only has a pending attachment in memory, so that is discarded instead.
func (a *App) clearQSLBlob(loggingID int) error {
	if loggingID <= 0 {
		a.pendingAttachMu.Lock()
		a.pendingQSL = nil
		a.pendingQSLSet = false
		a.pendingAttachMu.Unlock()
		return nil
	}

	result, err := a.db.Exec("UPDATE loggings SET qsl_attach=NULL WHERE id=?", loggingID)
	if err != nil {
		return fmt.Errorf("failed to delete QSL attachment: %w", err)
	}
	if rows, err := result.RowsAffected(); err == nil && rows == 0 {
		return fmt.Errorf("no logging found with ID %d", loggingID)
	}
	return nil
}

// DeleteQSLAttachment deletes the QSL attachment for loggingID (or the pending
// one for an unsaved logging) and tells the main window so the form's View
// button reverts to Attach. The caller asks the user to confirm first.
func (a *App) DeleteQSLAttachment(loggingID int) error {
	if err := a.clearQSLBlob(loggingID); err != nil {
		return err
	}
	application.Get().Event.Emit(qslAttachmentChangedEvent, QSLAttachmentChange{LoggingID: loggingID, HasQSL: false})
	return nil
}

// ViewQSLAttachment opens the saved (or pending, for ID 0) QSL attachment in
// the system's default viewer by writing it to a temporary file.
func (a *App) ViewQSLAttachment(loggingID int) error {
	content, err := a.getQSLBlob(loggingID)
	if err != nil {
		return err
	}
	ext := ".txt"
	if strings.HasPrefix(string(content), "%PDF") {
		ext = ".pdf"
	} else if len(content) >= 3 && content[0] == 0xFF && content[1] == 0xD8 && content[2] == 0xFF {
		ext = ".jpg"
	}
	// Write to a stable per-logging file in the cache directory and overwrite
	// it each time, so viewing attachments does not litter the temp dir with
	// one new file per click.
	dir, err := os.UserCacheDir()
	if err != nil {
		dir = os.TempDir()
	}
	dir = filepath.Join(dir, "mwlog")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("could not create cache directory: %w", err)
	}
	// Drop older copies with a different extension for this logging.
	if stale, err := filepath.Glob(filepath.Join(dir, fmt.Sprintf("qsl-%d.*", loggingID))); err == nil {
		for _, old := range stale {
			os.Remove(old)
		}
	}
	path := filepath.Join(dir, fmt.Sprintf("qsl-%d%s", loggingID, ext))
	if err := os.WriteFile(path, content, 0o600); err != nil {
		return fmt.Errorf("could not write temporary file: %w", err)
	}
	if err := application.Get().Browser.OpenFile(path); err != nil {
		// Fall back to the operating system's opener.
		if openErr := application.Get().Browser.OpenURL("file://" + filepath.ToSlash(path)); openErr != nil {
			return fmt.Errorf("could not open QSL attachment: %w", err)
		}
	}
	return nil
}

// audioPlayerWindowName is the Name of the audio player window. It is used to
// find (and focus) an already-open player instead of stacking duplicates.
const audioPlayerWindowName = "audioplayer"

// audioAttachmentChangedEvent tells the main window that an audio attachment was
// added or removed, so the logging form's Play/Load button stays in sync.
const audioAttachmentChangedEvent = "audioAttachmentChanged"

// AudioAttachmentChange is the payload of audioAttachmentChangedEvent.
type AudioAttachmentChange struct {
	// LoggingID identifies the logging that changed; 0 is an unsaved logging.
	LoggingID int `json:"loggingId"`
	// HasAudio reports whether that logging still has an audio attachment.
	HasAudio bool `json:"hasAudio"`
}

// qslAttachmentChangedEvent tells the main window that a QSL attachment was
// removed, so the logging form's View/Attach button stays in sync.
const qslAttachmentChangedEvent = "qslAttachmentChanged"

// QSLAttachmentChange is the payload of qslAttachmentChangedEvent.
type QSLAttachmentChange struct {
	// LoggingID identifies the logging that changed; 0 is an unsaved logging.
	LoggingID int `json:"loggingId"`
	// HasQSL reports whether that logging still has a QSL attachment.
	HasQSL bool `json:"hasQSL"`
}

// notifyAudioAttachmentChanged tells the main window that loggingID's audio
// attachment was added (hasAudio true) or removed.
func (a *App) notifyAudioAttachmentChanged(loggingID int, hasAudio bool) {
	application.Get().Event.Emit(audioAttachmentChangedEvent, AudioAttachmentChange{LoggingID: loggingID, HasAudio: hasAudio})
}

// ShowAudioPlayerWindow opens the audio attachment for loggingID (or the pending
// attachment for an unsaved logging) in its own window. The player window holds
// the audio element, its Delete and Close buttons, so nothing is drawn on the
// logging form itself.
func (a *App) ShowAudioPlayerWindow(loggingID int) error {
	// Fail before opening a window for a logging that has no audio.
	if _, err := a.getAudioBlob(loggingID); err != nil {
		return err
	}

	if w, exists := application.Get().Window.GetByName(audioPlayerWindowName); exists {
		// The window is already open; retarget it at this logging and focus it.
		a.setAudioPlayerTarget(loggingID)
		application.Get().Event.Emit(audioPlayerTargetEvent, loggingID)
		w.Focus()
		return nil
	}

	// Record the target before the window loads so its first render has it.
	a.setAudioPlayerTarget(loggingID)

	opts := application.WebviewWindowOptions{
		Name:             audioPlayerWindowName,
		Title:            "Audio",
		Width:            420,
		Height:           122,
		DisableResize:    true,
		InitialPosition:  application.WindowCentered,
		URL:              "/#audioplayer",
		BackgroundColour: themeBackground(a.currentSettings().Theme),
		// A dialog gets an empty menu so it does not fall back to the app menu.
		Linux: application.LinuxWindow{
			Menu: application.NewMenu(),
		},
	}
	applySavedWindowGeometry(audioPlayerWindowName, &opts)
	win := application.Get().Window.NewWithOptions(opts)

	// A title-bar close on Linux never reaches the component's Close handler and
	// never fires Common.WindowClosing: GTK reports it as linux:WindowDeleteEvent,
	// and Wails does not destroy the window for it. So pause the audio here and
	// then close the window normally, keeping the two paths consistent.
	win.OnWindowEvent(events.Linux.WindowDeleteEvent, func(_ *application.WindowEvent) {
		win.EmitEvent(audioPlayerStopEvent)
	})

	return nil
}

// audioPlayerTargetEvent retargets an already-open player window at a different
// logging (the window is reused rather than duplicated).
const audioPlayerTargetEvent = "audioPlayerTarget"

// audioPlayerStopEvent asks the player window's frontend to stop playback. The
// window cancels its own close and emits this first, so a title-bar close never
// leaves audio playing after the webview is gone.
const audioPlayerStopEvent = "audioPlayerStop"

// GetAudioPlayerTarget returns the logging whose audio the player window should
// show. It is set by ShowAudioPlayerWindow before the window loads, so the
// player has a target on its first render as well as after a retarget.
func (a *App) GetAudioPlayerTarget() int {
	a.pendingAttachMu.Lock()
	defer a.pendingAttachMu.Unlock()
	return a.audioPlayerTarget
}

// setAudioPlayerTarget records the logging the player window should show.
func (a *App) setAudioPlayerTarget(loggingID int) {
	a.pendingAttachMu.Lock()
	a.audioPlayerTarget = loggingID
	a.pendingAttachMu.Unlock()
}

// GetAudioAttachmentDataURL returns the saved (or pending, for ID 0) audio
// attachment as a data URL for playback in the webview.
func (a *App) GetAudioAttachmentDataURL(loggingID int) (string, error) {
	content, err := a.getAudioBlob(loggingID)
	if err != nil {
		return "", err
	}
	mime := detectAudioMime(content)
	return "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(content), nil
}

func detectAudioMime(content []byte) string {
	if len(content) >= 12 && string(content[0:4]) == "RIFF" && string(content[8:12]) == "WAVE" {
		return "audio/wav"
	}
	if len(content) >= 4 && string(content[0:4]) == "OggS" {
		return "audio/ogg"
	}
	if len(content) >= 4 && string(content[0:4]) == "fLaC" {
		return "audio/flac"
	}
	if len(content) >= 8 && string(content[4:8]) == "ftyp" {
		return "audio/mp4"
	}
	if len(content) >= 3 && string(content[0:3]) == "ID3" {
		return "audio/mpeg"
	}
	if len(content) >= 2 && content[0] == 0xFF && (content[1]&0xE0) == 0xE0 {
		return "audio/mpeg"
	}
	// Some WAV files have unusual encoders; fall back on a RIFF check.
	if len(content) >= 4 && binary.LittleEndian.Uint32(content[0:4]) == 0x46464952 {
		return "audio/wav"
	}
	return "audio/mpeg"
}
