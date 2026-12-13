package tui

import (
	"errors"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/fonta81/Reproductor-go/internal/player/audio"
	"github.com/fonta81/Reproductor-go/internal/player/config"
	"github.com/fonta81/Reproductor-go/internal/player/model"
)

func (m AppModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.view.Width, m.view.Height = msg.Width, msg.Height
		m.view.ProgressBar.Width = min(progressWidth, max(1, msg.Width-36))
		return m, nil
	case tea.KeyMsg:
		if m.browser.Picking {
			return m.handleBrowserInput(msg)
		}
		if m.filter.Active {
			return m.handleFilterInput(msg)
		}
		if m.equalizer.Active {
			return m.handleEQInput(msg)
		}
		return m.handleKeyInput(msg)
	case libraryScannedMsg:
		m.playlist.Clear()
		m.resetPlayback()
		m.library.MusicDir = msg.dir
		m.playback.CursorIndex = 0

		for _, track := range msg.tracks {
			m.playlist.Add(track)
		}
		if !m.playlist.IsEmpty() && m.playback.State == model.StateStopped {
			m.playlist.JumpTo(0)
		}
		if msg.dir != "" {
			_ = config.SaveMusicDir(msg.dir)
		}
		return m, nil
	case noMusicFoundMsg:
		m.playback.LastError = nil
		return m, m.openBrowser(msg.dir)
	case trackLoadedMsg:
		return m.handleTrackLoaded(msg)
	case tickMsg:
		if m.playback.State == model.StatePlaying {
			return m, tea.Batch(m.tick(), m.playbackPositionCmd())
		}
		return m, nil
	case playbackPositionMsg:
		if msg.sessionID == m.Audio.PlaybackSessionID() &&
			msg.generation == m.seek.gen.Load() &&
			m.playback.State == model.StatePlaying {
			m.playback.Elapsed = min(msg.position, m.playback.TotalTime)
		}
		return m, nil
	case seekDoneMsg:
		if msg.sessionID != m.Audio.PlaybackSessionID() || msg.generation != m.seek.gen.Load() {
			return m, nil
		}
		m.playback.Elapsed = min(msg.position, m.playback.TotalTime)
		return m, nil
	case playbackEndedMsg:
		if msg.sessionID != m.Audio.PlaybackSessionID() {
			return m, nil
		}
		if m.playlist.IsLast() && m.playlist.Repeat() == model.RepeatOff {
			m.playback.State, m.playback.Elapsed = model.StateStopped, 0
			m.Audio.Stop()
			return m, nil
		}
		return m.playNext()
	case errorMsg:
		m.playback.LastError = msg.err
		if msg.err != nil {
			return m, tea.Tick(5*time.Second, func(t time.Time) tea.Msg { return errorMsg{nil} })
		}
		return m, nil
	default:
		return m, nil
	}
}

func (m AppModel) handleTrackLoaded(msg trackLoadedMsg) (tea.Model, tea.Cmd) {
	sessionID, cancelChan := m.Audio.StartPlaybackSession()
	done := m.Audio.Play()
	m.playback.State = model.StatePlaying
	m.playback.TotalTime = max(msg.duration, defaultDuration)
	m.playlist.UpdateCurrentDuration(msg.duration)
	m.playback.Elapsed = 0

	waitCmd := func() tea.Msg {
		select {
		case <-done:
			return playbackEndedMsg{sessionID: sessionID}
		case <-cancelChan:
			return nil
		}
	}
	return m, tea.Batch(m.tick(), waitCmd)
}

func (m AppModel) togglePlayback() (tea.Model, tea.Cmd) {
	switch m.playback.State {
	case model.StatePlaying:
		m.Audio.Pause()
		m.playback.State = model.StatePaused
	case model.StatePaused:
		m.Audio.Resume()
		m.playback.State = model.StatePlaying
		return m, m.tick()
	case model.StateStopped:
		return m.playCurrent()
	}
	return m, nil
}

func (m AppModel) playCurrent() (tea.Model, tea.Cmd) {
	if track, ok := m.playlist.Current(); ok {
		return m, m.loadTrackCmd(track)
	}
	return m, nil
}

func (m AppModel) playNext() (tea.Model, tea.Cmd) {
	if track, ok := m.playlist.Next(); ok {
		m.playback.CursorIndex = m.playlist.CurrentIndex()
		return m, m.loadTrackCmd(track)
	}
	m.resetPlayback()
	return m, nil
}

func (m AppModel) playPrevious() (tea.Model, tea.Cmd) {
	if m.playback.Elapsed > 3*time.Second {
		return m, m.seekTo(0)
	}
	if track, ok := m.playlist.Previous(); ok {
		m.playback.CursorIndex = m.playlist.CurrentIndex()
		return m, m.loadTrackCmd(track)
	}
	return m, nil
}

func (m AppModel) playSelected() (tea.Model, tea.Cmd) {
	if m.playlist.JumpTo(m.playback.CursorIndex) {
		return m.playCurrent()
	}
	return m, nil
}

func (m AppModel) removeSelected() (tea.Model, tea.Cmd) {
	if !m.playlist.IsValidIndex(m.playback.CursorIndex) {
		return m, nil
	}

	wasPlaying := m.playback.CursorIndex == m.playlist.CurrentIndex()
	m.playlist.Remove(m.playback.CursorIndex)

	if m.playback.CursorIndex >= m.playlist.Length() && m.playback.CursorIndex > 0 {
		m.playback.CursorIndex--
	}
	if wasPlaying {
		m.resetPlayback()
		if !m.playlist.IsEmpty() {
			return m.playCurrent()
		}
	}
	return m, nil
}

func (m *AppModel) moveCursor(delta int) {
	m.playback.CursorIndex = max(0, min(m.playback.CursorIndex+delta, m.playlist.Length()-1))
}

func (m *AppModel) adjustVolume(delta float64) {
	m.playback.VolumeLevel = max(minVolume, min(maxVolume, m.playback.VolumeLevel+delta))
	m.Audio.SetVolume(m.playback.VolumeLevel)
}

func (m *AppModel) seekTo(position time.Duration) tea.Cmd {
	position = max(0, min(position, m.playback.TotalTime))
	m.playback.Elapsed = position

	gen := m.seek.gen.Add(1)
	tracker := m.seek
	engine := m.Audio
	sessionID := engine.PlaybackSessionID()
	streamGen := engine.StreamGeneration()
	return func() tea.Msg {
		tracker.mu.Lock()
		defer tracker.mu.Unlock()

		if tracker.gen.Load() != gen || engine.PlaybackSessionID() != sessionID {
			return nil
		}
		if err := engine.SeekInGeneration(streamGen, position); err != nil {
			if errors.Is(err, audio.ErrStaleSeek) {
				return nil
			}
			return errorMsg{err}
		}
		return seekDoneMsg{sessionID: sessionID, generation: gen, position: position}
	}
}

func (m *AppModel) seekForward(seconds int) tea.Cmd {
	return m.seekTo(m.playback.Elapsed + time.Duration(seconds)*time.Second)
}

func (m *AppModel) seekBackward(seconds int) tea.Cmd {
	return m.seekTo(m.playback.Elapsed - time.Duration(seconds)*time.Second)
}

func (m *AppModel) resetPlayback() {
	m.Audio.Stop()
	m.playback.State, m.playback.Elapsed, m.playback.TotalTime = model.StateStopped, 0, 0
}
