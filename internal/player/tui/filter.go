package tui

import (
	"sort"
	"strings"
	"unicode/utf8"
)

type searchCandidate struct {
	normalized string
	runeLength int
}

type filterMatch struct {
	index int
	score int
}

func (m *AppModel) rebuildFilteredIndices() {
	trackCount := m.playlist.Length()
	m.filter.FilteredIndices = make([]int, 0, trackCount)
	m.filter.SuggestionIndices = make([]int, 0, max(0, min(m.filter.SuggestionLimit, trackCount)))

	query := strings.ToLower(strings.TrimSpace(m.filter.Query))
	if query == "" {
		for i := 0; i < trackCount; i++ {
			m.filter.FilteredIndices = append(m.filter.FilteredIndices, i)
		}
		m.copySuggestions()
		return
	}

	m.ensureSearchCandidates()
	queryRunes := []rune(query)
	matches := make([]filterMatch, 0, trackCount)
	for i, candidate := range m.filter.SearchCandidates {
		if position := strings.Index(candidate.normalized, query); position >= 0 {
			score := 100 + max(0, 30-position*2)
			if strings.HasPrefix(candidate.normalized, query) {
				score += 50
			}
			score += max(0, 50-candidate.runeLength)
			matches = append(matches, filterMatch{index: i, score: score})
			continue
		}
		if isRuneSubsequence(queryRunes, candidate.normalized) {
			score := max(1, 30-candidate.runeLength/10)
			matches = append(matches, filterMatch{index: i, score: score})
		}
	}

	sort.Slice(matches, func(i, j int) bool { return matches[i].score > matches[j].score })
	for _, match := range matches {
		m.filter.FilteredIndices = append(m.filter.FilteredIndices, match.index)
	}
	m.copySuggestions()
}

func (m *AppModel) ensureSearchCandidates() {
	if m.filter.SearchRevision == m.playlist.Revision() && len(m.filter.SearchCandidates) == m.playlist.Length() {
		return
	}
	m.filter.SearchCandidates = make([]searchCandidate, 0, m.playlist.Length())
	for _, track := range m.playlist.Tracks() {
		normalized := strings.ToLower(track.DisplayName())
		m.filter.SearchCandidates = append(m.filter.SearchCandidates, searchCandidate{
			normalized: normalized,
			runeLength: utf8.RuneCountInString(normalized),
		})
	}
	m.filter.SearchRevision = m.playlist.Revision()
}

func (m *AppModel) copySuggestions() {
	limit := max(0, min(m.filter.SuggestionLimit, len(m.filter.FilteredIndices)))
	m.filter.SuggestionIndices = append(m.filter.SuggestionIndices[:0], m.filter.FilteredIndices[:limit]...)
}

func isRuneSubsequence(query []rune, candidate string) bool {
	if len(query) == 0 {
		return true
	}
	queryIndex := 0
	for _, candidateRune := range candidate {
		if query[queryIndex] == candidateRune {
			queryIndex++
			if queryIndex == len(query) {
				return true
			}
		}
	}
	return false
}
