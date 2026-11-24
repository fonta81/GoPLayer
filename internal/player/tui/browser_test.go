package tui

import (
	"os"
	"path/filepath"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestOpenBrowserSetsBrowserState(t *testing.T) {
	app := NewAppModel("")
	defer app.Audio.Close()

	home := filepath.Join(t.TempDir(), "mteo")
	t.Setenv("HOME", home)
	if err := os.MkdirAll(home, 0o755); err != nil {
		t.Fatalf("create temporary home: %v", err)
	}
	dir := filepath.Join(home, "music")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("create test music directory: %v", err)
	}
	_ = app.openBrowser(dir)

	if !app.browser.Picking {
		t.Fatal("browser should be active")
	}
	wantPath, err := filepath.Abs(dir)
	if err != nil {
		t.Fatalf("resolve test directory: %v", err)
	}
	if app.browser.Path != wantPath {
		t.Fatalf("browser path = %q, want %q", app.browser.Path, wantPath)
	}
	if app.browser.Cursor != 0 {
		t.Fatalf("browser cursor = %d, want 0", app.browser.Cursor)
	}
}

func TestBrowserEscapeClosesBrowser(t *testing.T) {
	app := NewAppModel("")
	defer app.Audio.Close()
	app.browser.Picking = true

	updated, _ := app.handleBrowserInput(tea.KeyMsg{Type: tea.KeyEsc})
	got := updated.(AppModel)
	if got.browser.Picking {
		t.Fatal("escape should close the browser")
	}
}

func TestBrowserParentOutsideHomeIsNotVisited(t *testing.T) {
	app := NewAppModel("")
	defer app.Audio.Close()

	dir, err := os.MkdirTemp("", "goplayer-outside-home")
	if err != nil {
		t.Fatalf("create outside-home directory: %v", err)
	}
	defer os.RemoveAll(dir)

	app.browser.Picking = true
	app.browser.Path = dir
	original := app.browser.Path

	updated, _ := app.handleBrowserInput(tea.KeyMsg{Type: tea.KeyBackspace})
	got := updated.(AppModel)
	if got.browser.Path != original {
		t.Fatalf("browser escaped home: got path %q, want %q", got.browser.Path, original)
	}
}

func TestBrowserSiblingPrefixIsNotVisited(t *testing.T) {
	app := NewAppModel("")
	defer app.Audio.Close()

	tempRoot := t.TempDir()
	home := filepath.Join(tempRoot, "mteo")
	t.Setenv("HOME", home)
	if err := os.MkdirAll(home, 0o755); err != nil {
		t.Fatalf("create temporary home: %v", err)
	}
	sibling := home + "-sibling"
	child := filepath.Join(sibling, "child")
	if err := os.MkdirAll(child, 0o755); err != nil {
		t.Fatalf("create sibling directory: %v", err)
	}
	defer os.RemoveAll(sibling)

	app.browser.Picking = true
	app.browser.Path = child
	updated, _ := app.handleBrowserInput(tea.KeyMsg{Type: tea.KeyBackspace})
	got := updated.(AppModel)

	if got.browser.Path != child {
		t.Fatalf("browser escaped home via sibling prefix: got path %q, want %q", got.browser.Path, child)
	}
}
