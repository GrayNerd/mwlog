package main

import (
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"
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

// takePendingAttachments returns and clears the pending attachment blobs.
func (a *App) takePendingAttachments() (qsl []byte, audio []byte) {
	a.pendingAttachMu.Lock()
	defer a.pendingAttachMu.Unlock()
	if a.pendingQSLSet {
		qsl = a.pendingQSL
	}
	if a.pendingAudioSet {
		audio = a.pendingAudio
	}
	a.pendingQSL = nil
	a.pendingQSLSet = false
	a.pendingAudio = nil
	a.pendingAudioSet = false
	return qsl, audio
}

// PickQSLAttachment opens a file dialog for a jpg, txt or pdf file. When
// loggingID > 0 the file is stored in that logging's qsl_attach column;
// otherwise it is held for the next AddLogging call. It reports whether a
// file was selected.
func (a *App) PickQSLAttachment(loggingID int) (bool, error) {
	path, err := application.Get().Dialog.OpenFile().
		SetTitle("Attach QSL").
		AddFilter("QSL files", "*.jpg;*.jpeg;*.txt;*.pdf").
		AddFilter("All files", "*").
		PromptForSingleSelection()
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "cancel") {
			return false, nil
		}
		return false, fmt.Errorf("could not open file dialog: %w", err)
	}
	if path == "" {
		return false, nil
	}

	content, err := readAttachmentFile(path)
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
	path, err := application.Get().Dialog.OpenFile().
		SetTitle("Load Audio").
		AddFilter("Audio files", "*.mp3;*.wav;*.ogg;*.m4a;*.aac;*.flac").
		AddFilter("All files", "*").
		PromptForSingleSelection()
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "cancel") {
			return false, nil
		}
		return false, fmt.Errorf("could not open file dialog: %w", err)
	}
	if path == "" {
		return false, nil
	}

	content, err := readAttachmentFile(path)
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
		return true, nil
	}

	a.pendingAttachMu.Lock()
	a.pendingAudio = content
	a.pendingAudioSet = true
	a.pendingAttachMu.Unlock()
	return true, nil
}

func readAttachmentFile(path string) ([]byte, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, fmt.Errorf("could not read attachment: %w", err)
	}
	if info.Size() > 100<<20 {
		return nil, fmt.Errorf("attachment is larger than 100 MB")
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
	tmp, err := os.CreateTemp("", "mwlog-qsl-*"+ext)
	if err != nil {
		return fmt.Errorf("could not create temporary file: %w", err)
	}
	path := tmp.Name()
	if _, err := tmp.Write(content); err != nil {
		tmp.Close()
		os.Remove(path)
		return fmt.Errorf("could not write temporary file: %w", err)
	}
	if err := tmp.Close(); err != nil {
		os.Remove(path)
		return err
	}
	if err := application.Get().Browser.OpenFile(path); err != nil {
		// Fall back to the operating system's opener.
		if openErr := application.Get().Browser.OpenURL("file://" + filepath.ToSlash(path)); openErr != nil {
			return fmt.Errorf("could not open QSL attachment: %w", err)
		}
	}
	return nil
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
