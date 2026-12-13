package tui

import (
	"testing"
	"time"
)

func TestSeekDoneMsgUpdatesElapsed(t *testing.T) {
	app := NewAppModel("")
	defer app.Audio.Close()
	app.playback.TotalTime = 10 * time.Minute

	updated, _ := app.Update(seekDoneMsg{
		sessionID: app.Audio.PlaybackSessionID(),
		position:  2 * time.Minute,
	})
	app = updated.(AppModel)
	if app.playback.Elapsed != 2*time.Minute {
		t.Fatalf("Elapsed = %v, want 2m", app.playback.Elapsed)
	}
}

func TestSeekDoneMsgIgnoresStaleSession(t *testing.T) {
	app := NewAppModel("")
	defer app.Audio.Close()
	app.playback.TotalTime = 10 * time.Minute
	app.playback.Elapsed = time.Minute

	updated, _ := app.Update(seekDoneMsg{
		sessionID: app.Audio.PlaybackSessionID() + 1,
		position:  2 * time.Minute,
	})
	app = updated.(AppModel)
	if app.playback.Elapsed != time.Minute {
		t.Fatalf("Elapsed = %v, want the stale seek to be ignored", app.playback.Elapsed)
	}
}
