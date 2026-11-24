package tui

import (
	"os"
	"path/filepath"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/fonta81/Reproductor-go/internal/player/model"
)

func TestEqualizerToggleKeepsBands(t *testing.T) {
	app := NewAppModel("")
	defer app.Audio.Close()
	bandsBefore := app.Audio.GetEQBands()

	updated, _ := app.handleKeyInput(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'e'}})
	got := updated.(AppModel)

	if !got.equalizer.Active {
		t.Fatal("pressing e should activate the equalizer")
	}
	bandsAfter := got.Audio.GetEQBands()
	for i := range bandsBefore {
		if bandsAfter[i] != bandsBefore[i] {
			t.Fatalf("EQ band %d changed from %v to %v", i, bandsBefore[i], bandsAfter[i])
		}
	}
}

func TestLibraryScannedUpdatesLibraryAndResetsPlayback(t *testing.T) {
	app := NewAppModel("")
	defer app.Audio.Close()
	app.playback.State = model.StatePlaying
	app.playback.Elapsed = 12

	dir := filepath.Join(t.TempDir(), "music")
	updated, _ := app.Update(libraryScannedMsg{
		tracks: []model.Track{{Title: "Track 1"}},
		dir:    dir,
	})
	got := updated.(AppModel)

	if got.library.MusicDir != dir {
		t.Fatalf("music dir = %q, want %q", got.library.MusicDir, dir)
	}
	if got.playlist.Length() != 1 {
		t.Fatalf("playlist length = %d, want 1", got.playlist.Length())
	}
	if got.playback.State != model.StateStopped || got.playback.Elapsed != 0 {
		t.Fatalf("playback after scan = state %v elapsed %v, want stopped/0", got.playback.State, got.playback.Elapsed)
	}
}

func TestNoMusicFoundOpensBrowserAtSuppliedDirectory(t *testing.T) {
	app := NewAppModel("")
	defer app.Audio.Close()
	home := filepath.Join(t.TempDir(), "mteo")
	t.Setenv("HOME", home)
	if err := os.MkdirAll(home, 0o755); err != nil {
		t.Fatalf("create temporary home: %v", err)
	}
	dir := filepath.Join(home, "music")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("create supplied music directory: %v", err)
	}

	updated, _ := app.Update(noMusicFoundMsg{dir: dir})
	got := updated.(AppModel)

	if !got.browser.Picking {
		t.Fatal("no music should open the folder browser")
	}
	wantPath, err := filepath.Abs(dir)
	if err != nil {
		t.Fatalf("resolve supplied directory: %v", err)
	}
	if got.browser.Path != wantPath {
		t.Fatalf("browser path = %q, want supplied directory %q", got.browser.Path, wantPath)
	}
}
