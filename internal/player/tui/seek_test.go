package tui

import (
	"testing"
	"time"

	"github.com/fonta81/Reproductor-go/internal/player/model"
)

func TestSeekDoneMsgUpdatesElapsed(t *testing.T) {
	app := NewAppModel("")
	defer app.Audio.Close()
	app.playback.TotalTime = 10 * time.Minute

	updated, _ := app.Update(seekDoneMsg{
		sessionID:  app.Audio.PlaybackSessionID(),
		generation: app.seek.gen.Load(),
		position:   2 * time.Minute,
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
		sessionID:  app.Audio.PlaybackSessionID() + 1,
		generation: app.seek.gen.Load(),
		position:   2 * time.Minute,
	})
	app = updated.(AppModel)
	if app.playback.Elapsed != time.Minute {
		t.Fatalf("Elapsed = %v, want the stale seek to be ignored", app.playback.Elapsed)
	}
}

func TestSeekDoneMsgIgnoresSupersededGeneration(t *testing.T) {
	app := NewAppModel("")
	defer app.Audio.Close()
	app.playback.TotalTime = 10 * time.Minute
	app.playback.Elapsed = time.Minute

	superseded := app.seek.gen.Add(1)
	latest := app.seek.gen.Add(1)

	updated, _ := app.Update(seekDoneMsg{
		sessionID:  app.Audio.PlaybackSessionID(),
		generation: superseded,
		position:   2 * time.Minute,
	})
	app = updated.(AppModel)
	if app.playback.Elapsed != time.Minute {
		t.Fatalf("Elapsed = %v, want the superseded seek to be ignored", app.playback.Elapsed)
	}

	updated, _ = app.Update(seekDoneMsg{
		sessionID:  app.Audio.PlaybackSessionID(),
		generation: latest,
		position:   2 * time.Minute,
	})
	app = updated.(AppModel)
	if app.playback.Elapsed != 2*time.Minute {
		t.Fatalf("Elapsed = %v, want the latest seek to be applied", app.playback.Elapsed)
	}
}

func TestSeekToAccumulatesTargetsAndSkipsSuperseded(t *testing.T) {
	app := NewAppModel("")
	defer app.Audio.Close()
	app.playback.State = model.StatePaused
	app.playback.TotalTime = 10 * time.Minute
	app.playback.Elapsed = 30 * time.Second

	first := app.seekTo(app.playback.Elapsed + 5*time.Second)
	second := app.seekTo(app.playback.Elapsed + 5*time.Second)

	if app.playback.Elapsed != 40*time.Second {
		t.Fatalf("Elapsed = %v, want both forward seeks to accumulate to 40s", app.playback.Elapsed)
	}
	if msg := first(); msg != nil {
		t.Fatalf("superseded seek emitted %T, want nil", msg)
	}
	if msg := second(); msg == nil {
		t.Fatal("latest seek emitted no message")
	}
}

func TestPlaybackPositionMsgIgnoresSupersededGeneration(t *testing.T) {
	app := NewAppModel("")
	defer app.Audio.Close()
	app.playback.State = model.StatePlaying
	app.playback.TotalTime = 10 * time.Minute
	app.playback.Elapsed = time.Minute

	app.seek.gen.Add(1)

	updated, _ := app.Update(playbackPositionMsg{
		sessionID:  app.Audio.PlaybackSessionID(),
		generation: app.seek.gen.Load() - 1,
		position:   time.Minute + 250*time.Millisecond,
	})
	app = updated.(AppModel)
	if app.playback.Elapsed != time.Minute {
		t.Fatalf("Elapsed = %v, want the pre-seek position to be ignored", app.playback.Elapsed)
	}
}
