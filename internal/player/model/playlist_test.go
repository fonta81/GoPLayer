package model

import (
	"reflect"
	"strconv"
	"testing"
)

func TestShuffleRepeatAllReshufflesAtCycleBoundary(t *testing.T) {
	p, tracks := newShuffleTestPlaylist(t, 4, RepeatAll)

	firstCycle := collectShuffleCycle(t, p, len(tracks))
	secondStart, ok := p.Next()
	if !ok {
		t.Fatal("Next() failed at the cycle boundary")
	}
	secondCycle := append([]string{secondStart.ID}, collectShuffleCycleAfterStart(t, p, len(tracks)-1)...)

	assertTracksOnce(t, firstCycle, tracks)
	assertTracksOnce(t, secondCycle, tracks)
	if secondCycle[0] == firstCycle[len(firstCycle)-1] {
		t.Fatalf("new cycle starts with the previous cycle's last track %q", secondCycle[0])
	}
	if reflect.DeepEqual(firstCycle, secondCycle) {
		t.Fatalf("consecutive cycles have the same order: %v", firstCycle)
	}
}

func TestShuffleRepeatAllPreviousThenNextKeepsCycle(t *testing.T) {
	p, tracks := newShuffleTestPlaylist(t, 4, RepeatAll)
	collectShuffleCycle(t, p, len(tracks))

	firstTrack, ok := p.Next()
	if !ok {
		t.Fatal("Next() failed at the cycle boundary")
	}
	if _, ok := p.Previous(); !ok {
		t.Fatal("Previous() failed at the start of the new cycle")
	}
	nextTrack, ok := p.Next()
	if !ok {
		t.Fatal("Next() failed after moving back from the new cycle")
	}
	if nextTrack.ID != firstTrack.ID {
		t.Fatalf("Next() after Previous() = %q, want %q", nextTrack.ID, firstTrack.ID)
	}
}

func TestShuffleRepeatAllSmallPlaylists(t *testing.T) {
	for _, count := range []int{1, 2} {
		t.Run(strconv.Itoa(count)+" tracks", func(t *testing.T) {
			p, tracks := newShuffleTestPlaylist(t, count, RepeatAll)

			firstCycle := collectShuffleCycle(t, p, count)
			assertTracksOnce(t, firstCycle, tracks)

			secondStart, ok := p.Next()
			if !ok {
				t.Fatal("Next() failed at the cycle boundary")
			}
			secondCycle := append([]string{secondStart.ID}, collectShuffleCycleAfterStart(t, p, count-1)...)
			assertTracksOnce(t, secondCycle, tracks)
			if count == 2 && secondCycle[0] == firstCycle[len(firstCycle)-1] {
				t.Fatalf("two-track cycle immediately repeats %q across the boundary", secondCycle[0])
			}
		})
	}
}

func TestShuffleRepeatOffStopsAtCycleBoundary(t *testing.T) {
	p, tracks := newShuffleTestPlaylist(t, 3, RepeatOff)
	lastTrack := collectShuffleCycle(t, p, len(tracks))

	if _, ok := p.Next(); ok {
		t.Fatal("Next() succeeded past the end of a shuffled cycle")
	}
	current, ok := p.Current()
	if !ok {
		t.Fatal("Current() returned no track after reaching the end")
	}
	if current.ID != lastTrack[len(lastTrack)-1] {
		t.Fatalf("current track changed at end: got %q, want %q", current.ID, lastTrack[len(lastTrack)-1])
	}
}

func TestShuffleRepeatOneDoesNotAdvance(t *testing.T) {
	p, tracks := newShuffleTestPlaylist(t, 3, RepeatOne)
	current, ok := p.Current()
	if !ok {
		t.Fatal("Current() returned no track")
	}

	next, ok := p.Next()
	if !ok {
		t.Fatal("Next() failed in RepeatOne mode")
	}
	if next.ID != current.ID || next.ID != tracks[0].ID {
		t.Fatalf("Next() = %q, want current track %q", next.ID, current.ID)
	}
}

func TestShuffleJumpToPreservesCurrent(t *testing.T) {
	p, tracks := newShuffleTestPlaylist(t, 3, RepeatAll)
	target := tracks[1]

	if !p.JumpTo(1) {
		t.Fatal("JumpTo(1) failed")
	}
	current, ok := p.Current()
	if !ok || current.ID != target.ID {
		t.Fatalf("Current() after JumpTo = %q, %t; want %q, true", current.ID, ok, target.ID)
	}

	next, ok := p.Next()
	if !ok || next.ID == target.ID {
		t.Fatalf("Next() after JumpTo = %q, %t; want a different track", next.ID, ok)
	}
	previous, ok := p.Previous()
	if !ok || previous.ID != target.ID {
		t.Fatalf("Previous() after Next() = %q, %t; want %q, true", previous.ID, ok, target.ID)
	}
}

func newShuffleTestPlaylist(t *testing.T, count int, repeat RepeatMode) (*Playlist, []Track) {
	t.Helper()

	p := NewPlaylist()
	tracks := make([]Track, count)
	for i := range count {
		tracks[i] = Track{ID: strconv.Itoa(i), Title: "Track " + strconv.Itoa(i)}
		p.Add(tracks[i])
	}
	p.SetRepeat(repeat)
	p.ToggleShuffle()
	return p, tracks
}

func collectShuffleCycle(t *testing.T, p *Playlist, count int) []string {
	t.Helper()

	current, ok := p.Current()
	if !ok {
		t.Fatal("Current() returned no track")
	}
	cycle := []string{current.ID}
	cycle = append(cycle, collectShuffleCycleAfterStart(t, p, count-1)...)
	return cycle
}

func collectShuffleCycleAfterStart(t *testing.T, p *Playlist, remaining int) []string {
	t.Helper()

	cycle := make([]string, 0, remaining)
	for range remaining {
		next, ok := p.Next()
		if !ok {
			t.Fatal("Next() failed while collecting a shuffle cycle")
		}
		cycle = append(cycle, next.ID)
	}
	return cycle
}

func assertTracksOnce(t *testing.T, cycle []string, tracks []Track) {
	t.Helper()

	if len(cycle) != len(tracks) {
		t.Fatalf("cycle has %d tracks, want %d: %v", len(cycle), len(tracks), cycle)
	}
	counts := make(map[string]int, len(cycle))
	for _, id := range cycle {
		counts[id]++
	}
	for _, track := range tracks {
		if counts[track.ID] != 1 {
			t.Errorf("track %q occurs %d times in cycle %v, want once", track.ID, counts[track.ID], cycle)
		}
	}
}
