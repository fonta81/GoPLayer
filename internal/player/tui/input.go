package tui

import (
	"path/filepath"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/fonta81/Reproductor-go/internal/player/config"
	"github.com/fonta81/Reproductor-go/internal/player/eq"
)

func (m AppModel) handleBrowserInput(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc", "q":
		m.browser.Picking = false
		return m, nil
	case "up", "k":
		m.browser.Cursor = max(0, m.browser.Cursor-1)
	case "down", "j":
		m.browser.Cursor = min(len(m.browser.Entries)-1, m.browser.Cursor+1)
	case "left", "backspace":
		absPath, err := filepath.Abs(m.browser.Path)
		if err != nil {
			return m, nil
		}
		parent := filepath.Dir(absPath)
		if _, withinHome := resolveWithinHome(parent); !withinHome {
			return m, nil
		}
		cmd := m.loadBrowserDir(parent)
		return m, cmd
	case "right", "enter":
		if len(m.browser.Entries) > 0 {
			selected := m.browser.Entries[m.browser.Cursor]
			if selected.isDir {
				newPath := filepath.Join(m.browser.Path, selected.name)
				if _, withinHome := resolveWithinHome(newPath); !withinHome {
					return m, nil
				}
				cmd := m.loadBrowserDir(newPath)
				return m, cmd
			}
		}
	case " ":
		target := m.browser.Path
		if len(m.browser.Entries) > 0 {
			selected := m.browser.Entries[m.browser.Cursor]
			if selected.isDir {
				target = filepath.Join(m.browser.Path, selected.name)
				if _, withinHome := resolveWithinHome(target); !withinHome {
					return m, nil
				}
				m.browser.Picking = false
				return m, m.scanLibraryCmd(target)
			}
		}
		m.browser.Picking = false
		return m, m.scanLibraryCmd(target)
	}
	return m, nil
}

func (m AppModel) handleFilterInput(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.filter.Active = false
		m.filter.Input.SetValue("")
		m.filter.Query = ""
		m.filter.FilteredIndices = nil
		m.filter.FilterCursor = 0
		return m, nil
	case "enter":
		if len(m.filter.FilteredIndices) > 0 {
			m.playback.CursorIndex = m.filter.FilteredIndices[m.filter.FilterCursor]
			m.filter.Active = false
			return m.playSelected()
		}
		return m, nil
	case "up", "k":
		if len(m.filter.SuggestionIndices) > 0 {
			m.filter.SuggestionCursor = max(0, m.filter.SuggestionCursor-1)
			m.filter.FilterCursor = m.filter.SuggestionCursor
		} else {
			m.filter.FilterCursor = max(0, m.filter.FilterCursor-1)
		}
		return m, nil
	case "down", "j":
		if len(m.filter.SuggestionIndices) > 0 {
			m.filter.SuggestionCursor = min(len(m.filter.SuggestionIndices)-1, m.filter.SuggestionCursor+1)
			m.filter.FilterCursor = m.filter.SuggestionCursor
		} else {
			m.filter.FilterCursor = min(len(m.filter.FilteredIndices)-1, m.filter.FilterCursor+1)
		}
		return m, nil
	default:
		var cmd tea.Cmd
		m.filter.Input, cmd = m.filter.Input.Update(msg)
		oldQ := m.filter.Query
		m.filter.Query = m.filter.Input.Value()
		m.rebuildFilteredIndices()
		if m.filter.Query != oldQ {
			m.filter.SuggestionCursor = 0
			m.filter.FilterCursor = 0
		}
		if m.filter.FilterCursor >= len(m.filter.FilteredIndices) {
			m.filter.FilterCursor = max(0, len(m.filter.FilteredIndices)-1)
		}
		if m.filter.SuggestionCursor >= len(m.filter.SuggestionIndices) {
			m.filter.SuggestionCursor = max(0, len(m.filter.SuggestionIndices)-1)
		}
		return m, cmd
	}
}

func (m AppModel) handleKeyInput(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "ctrl+c":
		if m.Audio.HasEQ() {
			_ = config.SaveEQ(m.Audio.EQEnabled(), m.Audio.GetEQBands())
		}
		m.Audio.Close()
		return m, tea.Quit
	case "o", "ctrl+o":
		return m, m.openBrowser(m.library.MusicDir)
	case " ":
		return m.togglePlayback()
	case "n":
		return m.playNext()
	case "N":
		return m.playPrevious()
	case "enter":
		return m.playSelected()
	case "up", "k":
		m.moveCursor(-1)
	case "down", "j":
		m.moveCursor(1)
	case "d":
		return m.removeSelected()
	case "+", "=":
		m.adjustVolume(volumeStep)
	case "-":
		m.adjustVolume(-volumeStep)
	case "m":
		m.Audio.ToggleMute()
	case "0":
		return m, m.seekTo(0)
	case ".", ">":
		return m, m.seekForward(seekSeconds)
	case ",", "<":
		return m, m.seekBackward(seekSeconds)
	case "s":
		m.playlist.ToggleShuffle()
	case "r":
		m.playlist.SetRepeat((m.playlist.Repeat() + 1) % 3)
	case "l":
		m.view.ShowQueue = !m.view.ShowQueue
	case "h", "?":
		m.view.ShowHelp = !m.view.ShowHelp
	case "ctrl+f":
		m.filter.Active = true
		m.filter.Input.SetValue("")
		m.filter.Query = ""
		m.filter.FilteredIndices = nil
		m.filter.FilterCursor = 0
		return m, nil
	case "e":
		m.equalizer.Active = !m.equalizer.Active
	}
	return m, nil
}

func (m AppModel) handleEQInput(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	bands := m.Audio.GetEQBands()
	switch msg.String() {
	case "esc", "e":
		m.equalizer.Active = false
		if m.Audio.HasEQ() {
			_ = config.SaveEQ(m.Audio.EQEnabled(), bands)
		}
	case "left", "h":
		m.equalizer.Cursor = max(0, m.equalizer.Cursor-1)
	case "right", "l":
		m.equalizer.Cursor = min(eq.BandCount-1, m.equalizer.Cursor+1)
	case "up", "k":
		m.Audio.SetEQBand(m.equalizer.Cursor, bands[m.equalizer.Cursor]+eq.GainStep)
	case "down", "j":
		m.Audio.SetEQBand(m.equalizer.Cursor, bands[m.equalizer.Cursor]-eq.GainStep)
	case "0":
		m.Audio.SetEQBand(m.equalizer.Cursor, 0)
	case "x":
		m.Audio.ToggleEQ()
	}
	return m, nil
}
