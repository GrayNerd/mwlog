package main

import (
	"database/sql"
	"testing"

	_ "github.com/mattn/go-sqlite3"
)

// newAttachmentTestApp returns an App backed by a throwaway in-memory database
// that has the loggings table, so attachment storage can be exercised without
// the per-user data directory.
func newAttachmentTestApp(t *testing.T) *App {
	t.Helper()

	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatalf("could not open the test database: %v", err)
	}
	t.Cleanup(func() { db.Close() })

	if _, err := db.Exec(`
		CREATE TABLE loggings (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			call_sign TEXT NOT NULL,
			frequency TEXT NOT NULL,
			audio_attach BLOB,
			qsl_attach BLOB
		)`); err != nil {
		t.Fatalf("could not create the loggings table: %v", err)
	}

	return &App{db: db}
}

// insertLoggingWithAudio adds a logging carrying the given audio blob and
// returns its ID.
func insertLoggingWithAudio(t *testing.T, app *App, audio []byte) int {
	t.Helper()

	result, err := app.db.Exec(
		"INSERT INTO loggings (call_sign, frequency, audio_attach) VALUES (?, ?, ?)",
		"TEST", "1000", audio,
	)
	if err != nil {
		t.Fatalf("could not insert a test logging: %v", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		t.Fatalf("could not read the new logging ID: %v", err)
	}
	return int(id)
}

// hasAudioBlob reports whether id still has a non-empty audio attachment.
func hasAudioBlob(t *testing.T, app *App, id int) bool {
	t.Helper()

	var content []byte
	if err := app.db.QueryRow("SELECT audio_attach FROM loggings WHERE id=?", id).Scan(&content); err != nil {
		t.Fatalf("could not read the audio attachment: %v", err)
	}
	return len(content) > 0
}

// TestClearAudioBlobRemovesSavedAudio checks that deleting a saved attachment
// clears the column so the logging no longer reports audio.
func TestClearAudioBlobRemovesSavedAudio(t *testing.T) {
	app := newAttachmentTestApp(t)
	id := insertLoggingWithAudio(t, app, []byte("RIFF....WAVEfmt "))

	if !hasAudioBlob(t, app, id) {
		t.Fatal("the test logging should have started with an audio attachment")
	}

	if err := app.clearAudioBlob(id); err != nil {
		t.Fatalf("clearAudioBlob returned an error: %v", err)
	}
	if hasAudioBlob(t, app, id) {
		t.Error("the audio attachment was not removed from the database")
	}

	// A second delete is harmless: the row still exists, with no audio left.
	if err := app.clearAudioBlob(id); err != nil {
		t.Errorf("a repeated clearAudioBlob returned an error: %v", err)
	}
}

// TestClearAudioBlobDiscardsPendingAudio checks that an unsaved logging only has
// audio in memory, and that clearing it leaves nothing for a later save.
func TestClearAudioBlobDiscardsPendingAudio(t *testing.T) {
	app := newAttachmentTestApp(t)

	app.pendingAttachMu.Lock()
	app.pendingAudio = []byte("RIFF....WAVEfmt ")
	app.pendingAudioSet = true
	app.pendingAttachMu.Unlock()

	if err := app.clearAudioBlob(0); err != nil {
		t.Fatalf("clearAudioBlob returned an error: %v", err)
	}

	qsl, audio := app.pendingAttachments()
	if audio != nil {
		t.Error("the pending audio attachment was not discarded")
	}
	if qsl != nil {
		t.Error("clearing audio must not touch the pending QSL attachment")
	}
	if _, err := app.getAudioBlob(0); err == nil {
		t.Error("expected no pending audio after clearing it")
	}
}

// TestClearAudioBlobReportsUnknownLogging checks that deleting audio for a
// logging that does not exist is reported rather than silently ignored.
func TestClearAudioBlobReportsUnknownLogging(t *testing.T) {
	app := newAttachmentTestApp(t)

	if err := app.clearAudioBlob(4321); err == nil {
		t.Fatal("expected an error for a logging that does not exist")
	}
}

// TestGetAudioBlobReturnsSavedAudio checks that the player window's data source
// returns exactly the stored bytes, and fails once they are deleted.
func TestGetAudioBlobReturnsSavedAudio(t *testing.T) {
	app := newAttachmentTestApp(t)
	want := []byte("ID3audio-bytes")
	id := insertLoggingWithAudio(t, app, want)

	got, err := app.getAudioBlob(id)
	if err != nil {
		t.Fatalf("getAudioBlob returned an error: %v", err)
	}
	if string(got) != string(want) {
		t.Errorf("getAudioBlob = %q, want %q", got, want)
	}

	if err := app.clearAudioBlob(id); err != nil {
		t.Fatalf("clearAudioBlob returned an error: %v", err)
	}
	if _, err := app.getAudioBlob(id); err == nil {
		t.Error("expected an error reading audio after it was deleted")
	}
}

// TestAudioPlayerTargetRoundTrip checks that the player window can read back the
// logging the backend told it to show.
func TestAudioPlayerTargetRoundTrip(t *testing.T) {
	app := newAttachmentTestApp(t)

	if got := app.GetAudioPlayerTarget(); got != 0 {
		t.Errorf("the default target = %d, want 0", got)
	}

	app.setAudioPlayerTarget(17)
	if got := app.GetAudioPlayerTarget(); got != 17 {
		t.Errorf("GetAudioPlayerTarget = %d, want 17", got)
	}

	// Retargeting an open window must replace the target, not append to it.
	app.setAudioPlayerTarget(0)
	if got := app.GetAudioPlayerTarget(); got != 0 {
		t.Errorf("GetAudioPlayerTarget after retarget = %d, want 0", got)
	}
}

// insertLoggingWithQSL adds a logging carrying the given QSL blob and returns
// its ID.
func insertLoggingWithQSL(t *testing.T, app *App, qsl []byte) int {
	t.Helper()

	result, err := app.db.Exec(
		"INSERT INTO loggings (call_sign, frequency, qsl_attach) VALUES (?, ?, ?)",
		"TEST", "1000", qsl,
	)
	if err != nil {
		t.Fatalf("could not insert a test logging: %v", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		t.Fatalf("could not read the new logging ID: %v", err)
	}
	return int(id)
}

// hasQSLBlob reports whether id still has a non-empty QSL attachment.
func hasQSLBlob(t *testing.T, app *App, id int) bool {
	t.Helper()

	var content []byte
	if err := app.db.QueryRow("SELECT qsl_attach FROM loggings WHERE id=?", id).Scan(&content); err != nil {
		t.Fatalf("could not read the QSL attachment: %v", err)
	}
	return len(content) > 0
}

// TestClearQSLBlobRemovesSavedQSL checks that deleting a saved QSL attachment
// clears the column so the logging no longer reports one.
func TestClearQSLBlobRemovesSavedQSL(t *testing.T) {
	app := newAttachmentTestApp(t)
	id := insertLoggingWithQSL(t, app, []byte("%PDF-1.4 qsl"))

	if !hasQSLBlob(t, app, id) {
		t.Fatal("the test logging should have started with a QSL attachment")
	}

	if err := app.clearQSLBlob(id); err != nil {
		t.Fatalf("clearQSLBlob returned an error: %v", err)
	}
	if hasQSLBlob(t, app, id) {
		t.Error("the QSL attachment was not removed from the database")
	}

	// A second delete is harmless: the row still exists, with no QSL left.
	if err := app.clearQSLBlob(id); err != nil {
		t.Errorf("a repeated clearQSLBlob returned an error: %v", err)
	}
}

// TestClearQSLBlobDiscardsPendingQSL checks that an unsaved logging only has a
// QSL attachment in memory, and that clearing it leaves the pending audio alone.
func TestClearQSLBlobDiscardsPendingQSL(t *testing.T) {
	app := newAttachmentTestApp(t)

	app.pendingAttachMu.Lock()
	app.pendingQSL = []byte("%PDF-1.4 qsl")
	app.pendingQSLSet = true
	app.pendingAudio = []byte("RIFF....WAVEfmt ")
	app.pendingAudioSet = true
	app.pendingAttachMu.Unlock()

	if err := app.clearQSLBlob(0); err != nil {
		t.Fatalf("clearQSLBlob returned an error: %v", err)
	}

	qsl, audio := app.pendingAttachments()
	if qsl != nil {
		t.Error("the pending QSL attachment was not discarded")
	}
	if audio == nil {
		t.Error("clearing the QSL must not touch the pending audio attachment")
	}
	if _, err := app.getQSLBlob(0); err == nil {
		t.Error("expected no pending QSL after clearing it")
	}
}

// TestClearQSLBlobReportsUnknownLogging checks that deleting a QSL for a logging
// that does not exist is reported rather than silently ignored.
func TestClearQSLBlobReportsUnknownLogging(t *testing.T) {
	app := newAttachmentTestApp(t)

	if err := app.clearQSLBlob(4321); err == nil {
		t.Fatal("expected an error for a logging that does not exist")
	}
}

// TestClearAudioBlobLeavesQSLIntact checks that removing an audio attachment
// does not clear the same logging's QSL attachment.
func TestClearAudioBlobLeavesQSLIntact(t *testing.T) {
	app := newAttachmentTestApp(t)
	id := insertLoggingWithQSL(t, app, []byte("%PDF-1.4 qsl"))
	if _, err := app.db.Exec("UPDATE loggings SET audio_attach=? WHERE id=?", []byte("RIFF....WAVEfmt "), id); err != nil {
		t.Fatalf("could not add an audio attachment: %v", err)
	}

	if err := app.clearAudioBlob(id); err != nil {
		t.Fatalf("clearAudioBlob returned an error: %v", err)
	}
	if hasAudioBlob(t, app, id) {
		t.Error("the audio attachment should have been removed")
	}
	if !hasQSLBlob(t, app, id) {
		t.Error("the QSL attachment must survive an audio deletion")
	}
}

// TestClearQSLBlobLeavesAudioIntact checks that removing a QSL attachment does
// not clear the same logging's audio attachment.
func TestClearQSLBlobLeavesAudioIntact(t *testing.T) {
	app := newAttachmentTestApp(t)
	id := insertLoggingWithQSL(t, app, []byte("%PDF-1.4 qsl"))
	if _, err := app.db.Exec("UPDATE loggings SET audio_attach=? WHERE id=?", []byte("RIFF....WAVEfmt "), id); err != nil {
		t.Fatalf("could not add an audio attachment: %v", err)
	}

	if err := app.clearQSLBlob(id); err != nil {
		t.Fatalf("clearQSLBlob returned an error: %v", err)
	}
	if hasQSLBlob(t, app, id) {
		t.Error("the QSL attachment should have been removed")
	}
	if !hasAudioBlob(t, app, id) {
		t.Error("the audio attachment must survive a QSL deletion")
	}
}
