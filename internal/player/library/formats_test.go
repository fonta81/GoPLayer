package library

import "testing"

func TestIsSupportedAudioIncludesOpusAndOgg(t *testing.T) {
	cases := map[string]bool{
		"track.opus":    true,
		"track.OPUS":    true,
		"track.ogg":     true,
		"track.mp3":     true,
		"track.ogg.bak": false,
		"track.txt":     false,
	}
	for name, want := range cases {
		if got := IsSupportedAudio(name); got != want {
			t.Errorf("IsSupportedAudio(%q) = %v, want %v", name, got, want)
		}
	}
}
