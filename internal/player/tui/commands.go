package tui

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/fonta81/Reproductor-go/internal/player/library"
	"github.com/fonta81/Reproductor-go/internal/player/model"
)

func (m AppModel) Init() tea.Cmd {
	return tea.Batch(m.scanLibraryCmd(m.library.MusicDir), m.tick())
}

func (m AppModel) tick() tea.Cmd {
	return tea.Tick(time.Millisecond*250, func(t time.Time) tea.Msg { return tickMsg(t) })
}

func (m AppModel) scanLibraryCmd(targetDir string) tea.Cmd {
	return func() tea.Msg {
		if targetDir == "" {
			dirs := append([]string(nil), defaultScanDirs...)
			if home, err := os.UserHomeDir(); err == nil {
				dirs = append(dirs, filepath.Join(home, "Music"), filepath.Join(home, "Música"))
			}
			tracks := library.Scan("", dirs)
			if len(tracks) == 0 {
				return noMusicFoundMsg{dir: targetDir}
			}
			return libraryScannedMsg{tracks: tracks, dir: targetDir}
		}
		tracks := library.Scan(targetDir, nil)
		if len(tracks) == 0 {
			return noMusicFoundMsg{dir: targetDir}
		}
		return libraryScannedMsg{tracks: tracks, dir: targetDir}
	}
}

func (m AppModel) loadTrackCmd(track model.Track) tea.Cmd {
	return func() tea.Msg {
		duration, err := m.Audio.Load(track)
		if err != nil {
			return errorMsg{err}
		}
		track.Duration = duration
		return trackLoadedMsg{track: track, duration: duration}
	}
}

func (m *AppModel) loadBrowserDir(target string) tea.Cmd {
	absTarget, err := filepath.Abs(target)
	if err != nil {
		return func() tea.Msg { return errorMsg{err} }
	}
	resolvedTarget, withinHome := resolveWithinHome(absTarget)
	if !withinHome {
		return func() tea.Msg { return errorMsg{err: os.ErrPermission} }
	}
	absTarget = resolvedTarget

	entries, err := os.ReadDir(absTarget)
	if err != nil {
		return func() tea.Msg { return errorMsg{err} }
	}

	m.browser.Path = absTarget
	var dirs, files []browserEntry
	for _, e := range entries {
		name := e.Name()
		isDir := e.IsDir()
		if e.Type()&os.ModeSymlink != 0 {
			if info, statErr := os.Stat(filepath.Join(target, name)); statErr == nil {
				isDir = info.IsDir()
			} else {
				continue
			}
		}
		if isDir {
			dirs = append(dirs, browserEntry{name: name, isDir: true})
			continue
		}
		if library.IsSupportedAudio(name) {
			files = append(files, browserEntry{name: name, isDir: false})
		}
	}

	sort.Slice(dirs, func(i, j int) bool { return strings.ToLower(dirs[i].name) < strings.ToLower(dirs[j].name) })
	sort.Slice(files, func(i, j int) bool { return strings.ToLower(files[i].name) < strings.ToLower(files[j].name) })

	m.browser.Entries = append(dirs, files...)
	m.browser.Cursor = 0
	return nil
}

func (m *AppModel) openBrowser(dir string) tea.Cmd {
	m.browser.Picking = true
	if dir == "" {
		dir = "."
	}
	if resolvedDir, withinHome := resolveWithinHome(dir); withinHome {
		dir = resolvedDir
	} else if home, err := os.UserHomeDir(); err == nil {
		if resolvedHome, withinHome := resolveWithinHome(home); withinHome {
			dir = resolvedHome
		}
	}
	return m.loadBrowserDir(dir)
}

func resolveWithinHome(target string) (string, bool) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", false
	}

	absHome, err := filepath.Abs(home)
	if err != nil {
		return "", false
	}
	absTarget, err := filepath.Abs(target)
	if err != nil {
		return "", false
	}

	resolvedHome, err := filepath.EvalSymlinks(absHome)
	if err == nil {
		absHome = resolvedHome
	}
	resolvedTarget, err := filepath.EvalSymlinks(absTarget)
	if err == nil {
		absTarget = resolvedTarget
	}

	rel, err := filepath.Rel(absHome, absTarget)
	if err != nil {
		return "", false
	}
	withinHome := rel == "." || (rel != ".." && !strings.HasPrefix(rel, ".."+string(os.PathSeparator)))
	return absTarget, withinHome
}
