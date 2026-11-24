package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/fonta81/Reproductor-go/internal/player/eq"
	"github.com/fonta81/Reproductor-go/internal/player/format"
	"github.com/fonta81/Reproductor-go/internal/player/model"
)

func renderVolumeBar(level, minVal, maxVal float64, muted bool) string {
	if muted {
		return lipgloss.NewStyle().Foreground(red).Bold(true).Render(iconMute + " MUTE")
	}
	pct := format.VolumePercentage(level, minVal, maxVal)
	if maxVal == minVal {
		return fmt.Sprintf("%s ░░░░░░░░░░ 0%%", iconVolume)
	}
	filled := int(pct * 10)
	bar := strings.Repeat("█", filled) + strings.Repeat("░", 10-filled)
	color := green
	if pct > 0.85 {
		color = orange
	} else if pct > 0.5 {
		color = yellow
	}
	return lipgloss.NewStyle().Foreground(color).Render(fmt.Sprintf("%s %s %3.0f%%", iconVolume, bar, pct*100))
}

func (m AppModel) renderFilterBar() string {
	if !m.filter.Active {
		return ""
	}
	count := len(m.filter.FilteredIndices)
	summary := fmt.Sprintf(" [%d matches]", count)
	bar := lipgloss.NewStyle().Foreground(cyan).Render("/ ") + lipgloss.NewStyle().Foreground(foreground).Render(m.filter.Input.View())
	return lipgloss.JoinHorizontal(lipgloss.Left, bar, lipgloss.NewStyle().Foreground(comment).Render(summary))
}

func renderTrackRow(cursor string, index int, track model.Track, isCurrent, isHighlighted bool, titleWidth int) string {
	titleWidth = max(3, titleWidth)
	displayName := track.DisplayName()
	if titleWidth < 20 && track.Title != "" {
		displayName = track.Title
	}
	style := lipgloss.NewStyle()
	if isCurrent {
		style = style.Bold(true).Foreground(pink)
	} else if isHighlighted {
		style = style.Foreground(cyan)
	} else {
		style = style.Foreground(foreground)
	}
	row := fmt.Sprintf("%s%d. %-*s [%s]", cursor, index+1, titleWidth, format.Truncate(displayName, titleWidth), track.FormattedDuration())
	return "  " + style.Render(row) + "\n"
}

func (m AppModel) renderSuggestions() string {
	if !m.filter.Active || len(m.filter.SuggestionIndices) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString(lipgloss.NewStyle().Foreground(comment).Render(" Sugerencias:"))
	b.WriteString("\n")
	limit := len(m.filter.SuggestionIndices)
	for i := 0; i < limit; i++ {
		idx := m.filter.SuggestionIndices[i]
		t, ok := m.playlist.At(idx)
		if !ok {
			continue
		}
		cursor := "   "
		if i == m.filter.SuggestionCursor {
			cursor = "→  "
		}
		b.WriteString(renderTrackRow(cursor, idx, t, idx == m.playlist.CurrentIndex(), i == m.filter.SuggestionCursor, max(12, m.queueTitleWidth()-2)))
	}
	return b.String()
}

func (m AppModel) View() string {
	if m.playback.LastError != nil {
		return m.renderErrorScreen()
	}

	sections := []string{m.renderHeader()}
	if m.browser.Picking {
		sections = append(sections, "", m.renderNowPlayingPanel(), m.renderBrowserPanel())
	} else {
		if m.usesWideLayout() {
			sections = append(sections, "", lipgloss.JoinHorizontal(lipgloss.Top, m.renderNowPlayingPanel(), " ", m.renderQueueCard()))
		} else {
			sections = append(sections, "", m.renderNowPlayingPanel())
		}
		if m.equalizer.Active {
			sections = append(sections, m.renderEQPanel())
		}
		if m.view.ShowQueue && !m.usesWideLayout() {
			sections = append(sections, m.renderQueueCard())
		}
		if m.view.ShowHelp {
			sections = append(sections, "", m.renderHelpPanel())
		}
	}
	return lipgloss.JoinVertical(lipgloss.Left, sections...)
}

func (m AppModel) renderHeader() string {
	contentWidth := 70
	if m.view.Width > 0 {
		contentWidth = min(contentWidth, max(24, m.view.Width-6))
	}
	content := lipgloss.JoinVertical(
		lipgloss.Center,
		lipgloss.NewStyle().Bold(true).Foreground(pink).Render("🎵  G O P L A Y E R"),
		lipgloss.NewStyle().Foreground(comment).Italic(true).Render(appSubtitle),
	)
	header := lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(purple).Width(contentWidth).Align(lipgloss.Center).Padding(0, 1).Render(content)
	if m.view.Width > 0 {
		return lipgloss.PlaceHorizontal(m.view.Width, lipgloss.Center, header)
	}
	return header
}

func (m AppModel) renderNowPlayingPanel() string {
	track, hasTrack := m.playlist.Current()
	var content strings.Builder

	if hasTrack {
		content.WriteString(m.renderStatusLine(track))
		content.WriteString("\n")
		content.WriteString(m.renderProgressBar())
		content.WriteString("\n")
		content.WriteString(m.renderMetadataLine())
	} else {
		content.WriteString(lipgloss.NewStyle().Bold(true).Foreground(red).Render(iconStop + " Sin canciones\n"))
		prompt := format.Truncate("Presiona 'o' para explorar carpetas y agregar música.", max(12, m.nowPlayingContentWidth()-4))
		content.WriteString(lipgloss.NewStyle().Foreground(comment).Render(prompt))
	}

	dir := m.library.MusicDir
	if dir == "" {
		dir = "Sin directorio seleccionado"
	}
	dirWidth := max(12, m.nowPlayingContentWidth()-18)
	content.WriteString("\n")
	content.WriteString(lipgloss.NewStyle().Foreground(comment).Render(iconFolder + " " + format.Truncate(dir, dirWidth)))

	return lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(m.playbackBorderColor()).Width(m.nowPlayingContentWidth()).Padding(1, 2).Render(content.String())
}

func (m AppModel) renderStatusLine(track model.Track) string {
	var icon string
	var style lipgloss.Style

	switch m.playback.State {
	case model.StatePlaying:
		icon, style = iconPlay, lipgloss.NewStyle().Bold(true).Foreground(green)
	case model.StatePaused:
		icon, style = iconPause, lipgloss.NewStyle().Bold(true).Foreground(yellow)
	default:
		icon, style = iconStop, lipgloss.NewStyle().Bold(true).Foreground(red)
	}

	titleWidth := max(12, m.nowPlayingContentWidth()-4)
	title := lipgloss.NewStyle().Bold(true).Foreground(foreground).Render(format.Truncate(track.Title, titleWidth))
	artist := track.Artist
	if artist == "" {
		artist = "Artista desconocido"
	}
	artist = lipgloss.NewStyle().Foreground(cyan).Render(format.Truncate(artist, titleWidth))
	return lipgloss.JoinVertical(lipgloss.Left, style.Render(icon+" "+m.playback.State.Label()), title, artist)
}

func (m AppModel) renderProgressBar() string {
	percent := 0.0
	if m.playback.TotalTime > 0 {
		percent = float64(m.playback.Elapsed) / float64(m.playback.TotalTime)
	}

	m.view.ProgressBar.FullColor = string(pink)
	m.view.ProgressBar.EmptyColor = string(selection)

	progressBar := m.view.ProgressBar
	progressBar.Width = min(progressBar.Width, max(1, m.nowPlayingContentWidth()-18))
	bar := progressBar.ViewAs(percent)
	timeInfo := fmt.Sprintf(" %s / %s", format.Duration(m.playback.Elapsed), format.Duration(m.playback.TotalTime))
	return bar + lipgloss.NewStyle().Foreground(cyan).Render(timeInfo)
}

func (m AppModel) renderMetadataLine() string {
	queueDisplay := "0/0"
	if m.playlist.Length() > 0 {
		queueDisplay = fmt.Sprintf("%d/%d", m.playlist.CurrentIndex()+1, m.playlist.Length())
	}

	shuffleIcon := ""
	if m.playlist.IsShuffling() {
		shuffleIcon = lipgloss.NewStyle().Foreground(purple).Render(" " + iconShuffle + " ")
	}

	volBar := renderVolumeBar(m.playback.VolumeLevel, minVolume, maxVolume, m.Audio.IsMuted())
	if m.nowPlayingContentWidth() < 45 {
		modes := fmt.Sprintf("%s %s  |  %s", iconQueue, queueDisplay, repeatIcon(m.playlist.Repeat()))
		if m.playlist.IsShuffling() {
			modes += "  " + iconShuffle
		}
		return lipgloss.JoinVertical(
			lipgloss.Left,
			lipgloss.NewStyle().Foreground(comment).Render(volBar),
			lipgloss.NewStyle().Foreground(comment).Render(modes),
		)
	}
	return lipgloss.NewStyle().Foreground(comment).Render(fmt.Sprintf("%s  |  %s %s  |%s| %s ", volBar, iconQueue, queueDisplay, shuffleIcon, repeatIcon(m.playlist.Repeat())))
}

func (m AppModel) playbackBorderColor() lipgloss.Color {
	switch m.playback.State {
	case model.StatePlaying:
		return green
	case model.StatePaused:
		return yellow
	default:
		return purple
	}
}

func (m AppModel) usesWideLayout() bool {
	return m.view.Width >= 120 && m.view.ShowQueue && !m.browser.Picking && !m.equalizer.Active
}
func (m AppModel) nowPlayingContentWidth() int {
	if m.usesWideLayout() {
		return max(24, (m.view.Width-3)/2-6)
	}
	if m.view.Width > 0 {
		return max(24, min(100, m.view.Width-14))
	}
	return 70
}
func (m AppModel) queueTitleWidth() int {
	indexWidth := len(fmt.Sprint(max(1, m.playlist.Length())))
	return max(3, min(45, m.nowPlayingContentWidth()-15-indexWidth))
}

func (m AppModel) renderQueueCard() string {
	var content strings.Builder
	if m.filter.Active {
		content.WriteString(m.renderFilterBar())
		content.WriteString("\n")
		content.WriteString(m.renderSuggestions())
	}
	content.WriteString(m.renderPlaylistPanel())
	return lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(purple).Width(m.nowPlayingContentWidth()).Padding(1, 2).Render(content.String())
}

func (m AppModel) renderEQPanel() string {
	bands := m.Audio.GetEQBands()
	labels := []string{" 60Hz", "250Hz", "  1kHz", "  4kHz", " 10kHz"}
	levels := []string{"▁", "▂", "▃", "▄", "▅", "▆", "▇", "█"}

	var b strings.Builder
	status := lipgloss.NewStyle().Foreground(green).Render("ON")
	if !m.Audio.EQEnabled() {
		status = lipgloss.NewStyle().Foreground(red).Render("OFF (bypass)")
	}
	b.WriteString(lipgloss.NewStyle().Bold(true).Foreground(orange).Render("  Ecualizador ") + status + "\n\n")

	for i := 0; i < eq.BandCount; i++ {
		g := bands[i]
		filled := int((g - eq.GainMin) / (eq.GainMax - eq.GainMin) * float64(len(levels)-1))
		label := labels[i]
		style := lipgloss.NewStyle().Foreground(foreground)
		barStyle := lipgloss.NewStyle().Foreground(cyan)
		if i == m.equalizer.Cursor {
			label = ">" + label[1:]
			style = lipgloss.NewStyle().Bold(true).Foreground(pink)
			barStyle = lipgloss.NewStyle().Foreground(pink)
		}
		bar := ""
		for j := 0; j < len(levels); j++ {
			if j <= filled {
				bar += levels[j]
			} else {
				bar += " "
			}
		}
		b.WriteString(style.Render(label) + " " + barStyle.Render(bar) + style.Render(fmt.Sprintf(" %+5.0f dB\n", g)))
	}
	b.WriteString(lipgloss.NewStyle().Foreground(comment).Render("\n←/→ banda | ↑/↓ ±1dB | 0 reset | x on/off | Esc cerrar"))
	return lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(purple).Padding(0, 2).MarginLeft(2).Render(b.String())
}

func (m AppModel) renderPlaylistPanel() string {
	var builder strings.Builder
	builder.WriteString(lipgloss.NewStyle().Bold(true).Foreground(orange).Render("  " + iconQueue + " Próximamente:"))
	builder.WriteString("\n")
	if m.playlist.IsEmpty() {
		builder.WriteString(lipgloss.NewStyle().Foreground(comment).Render("  Aún no hay pistas en la cola."))
		return builder.String()
	}

	titleWidth := m.queueTitleWidth()

	if m.filter.Active {
		if m.filter.FilteredIndices == nil || len(m.filter.FilteredIndices) == 0 {
			builder.WriteString(lipgloss.NewStyle().Foreground(comment).Render("  (No hay coincidencias)") + "\n")
			return builder.String()
		}

		start := max(0, m.filter.FilterCursor-3)
		end := min(len(m.filter.FilteredIndices), start+7)

		if start > 0 {
			builder.WriteString(lipgloss.NewStyle().Foreground(comment).Render("    " + iconUp + " ...\n"))
		}

		for idx := start; idx < end; idx++ {
			i := m.filter.FilteredIndices[idx]
			t, ok := m.playlist.At(i)
			if !ok {
				continue
			}
			cursor := "   "
			if idx == m.filter.FilterCursor {
				cursor = "→  "
			}
			builder.WriteString(renderTrackRow(cursor, i, t, i == m.playlist.CurrentIndex(), idx == m.filter.FilterCursor, titleWidth))
		}

		if end < len(m.filter.FilteredIndices) {
			builder.WriteString(lipgloss.NewStyle().Foreground(comment).Render("    " + iconDown + " ...\n"))
		}
		return builder.String()
	}

	start := max(0, m.playback.CursorIndex-3)
	end := min(m.playlist.Length(), start+7)

	if start > 0 {
		builder.WriteString(lipgloss.NewStyle().Foreground(comment).Render("    " + iconUp + " ...\n"))
	}

	for i := start; i < end; i++ {
		t, ok := m.playlist.At(i)
		if !ok {
			continue
		}
		cursor := "   "
		if i == m.playback.CursorIndex {
			cursor = "→  "
		}
		builder.WriteString(renderTrackRow(cursor, i, t, i == m.playlist.CurrentIndex(), i == m.playback.CursorIndex, titleWidth))
	}

	if end < m.playlist.Length() {
		builder.WriteString(lipgloss.NewStyle().Foreground(comment).Render("    " + iconDown + " ...\n"))
	}

	return builder.String()
}

func (m AppModel) renderBrowserPanel() string {
	header := lipgloss.NewStyle().Bold(true).Foreground(cyan).Render(iconFolder + " Explorador de Carpetas: " + m.browser.Path)

	var builder strings.Builder
	builder.WriteString(header)
	builder.WriteString("\n")
	builder.WriteString(lipgloss.NewStyle().Foreground(comment).Render("  ←/Retroceso: Subir | →/Enter: Entrar | Espacio: Confirmar Directorio | Esc: Cancelar"))
	builder.WriteString("\n\n")

	if len(m.browser.Entries) == 0 {
		builder.WriteString(lipgloss.NewStyle().Foreground(comment).Render("  (Directorio vacío, sin subcarpetas ni pistas de audio)\n"))
	}

	start := max(0, m.browser.Cursor-5)
	end := min(len(m.browser.Entries), start+10)

	for i := start; i < end; i++ {
		entry := m.browser.Entries[i]
		cursor := "  "

		iconValue := iconFolder
		style := lipgloss.NewStyle().Foreground(foreground)
		if !entry.isDir {
			iconValue = iconAudio
			style = style.Foreground(comment)
		}

		if i == m.browser.Cursor {
			cursor = "→ "
			style = style.Foreground(pink).Bold(true)
		}

		builder.WriteString(style.Render(cursor + iconValue + " " + entry.name))
		builder.WriteString("\n")
	}

	return lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(cyan).Padding(1, 2).MarginLeft(2).Render(builder.String())
}

func (m AppModel) renderHelpPanel() string {
	type binding struct{ key, desc string }
	type category struct {
		title    string
		bindings []binding
	}

	categories := []category{
		{iconPlay + " Reproducción", []binding{{"espacio", "Play / Pausa"}, {"n / N", "Sig / Anterior"}, {"> / <", "Adel. / Atrasar"}, {"0", "Reiniciar"}}},
		{iconNav + " Navegación", []binding{{"↑↓ / jk", "Mover cursor"}, {"enter", "Reproducir"}, {"d", "Eliminar de cola"}, {"l", "Ocultar cola"}, {"o", "Explorar carpetas"}, {"ctrl+f", "Buscar / Filtrar"}}},
		{iconAudio + " Audio & Modos", []binding{{"+ / -", "Volumen"}, {"m", "Silenciar"}, {"r", "Repetir"}, {"s", "Aleatorio"}, {"e", "Ecualizador"}}},
		{iconSystem + " Sistema", []binding{{"h / ?", "Ocultar ayuda"}, {"q", "Salir"}}},
	}

	var blocks []string
	for _, cat := range categories {
		var lines []string
		lines = append(lines, helpCategoryStyle.Render(cat.title))
		for _, b := range cat.bindings {
			lines = append(lines, lipgloss.JoinHorizontal(lipgloss.Left, helpKeyStyle.Render(b.key), helpDescStyle.Render(b.desc)))
		}
		blocks = append(blocks, lipgloss.JoinVertical(lipgloss.Left, lines...))
	}

	var rows []string
	colsPerRow := 1
	if m.view.Width > 150 {
		colsPerRow = 4
	} else if m.view.Width > 75 {
		colsPerRow = 2
	}

	for i := 0; i < len(blocks); i += colsPerRow {
		end := min(i+colsPerRow, len(blocks))
		var rowBlocks []string
		for _, block := range blocks[i:end] {
			rowBlocks = append(rowBlocks, lipgloss.NewStyle().Width(32).Render(block))
		}
		rows = append(rows, lipgloss.JoinHorizontal(lipgloss.Top, rowBlocks...))
		if end < len(blocks) {
			rows = append(rows, "")
		}
	}

	return helpContainerStyle.Render(lipgloss.JoinVertical(lipgloss.Left, rows...))
}

func (m AppModel) renderErrorScreen() string {
	if m.playback.LastError == nil {
		return ""
	}
	return lipgloss.NewStyle().Bold(true).Foreground(foreground).Background(red).Padding(1, 2).Render(
		fmt.Sprintf("CRITICAL ERROR:\n\n%v\n\nEl sistema intentará recuperarse en 5 segundos o presiona 'q' para salir.", m.playback.LastError),
	)
}
