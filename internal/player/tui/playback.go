package tui

import tea "github.com/charmbracelet/bubbletea"

func (m AppModel) playbackPositionCmd() tea.Cmd {
	sessionID := m.Audio.PlaybackSessionID()
	generation := m.seek.gen.Load()
	audio := m.Audio
	return func() tea.Msg {
		return playbackPositionMsg{sessionID: sessionID, generation: generation, position: audio.Position()}
	}
}
