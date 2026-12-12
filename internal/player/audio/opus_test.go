package audio

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/faiface/beep"
)

func openOpusFixture(t *testing.T, name string) (beep.StreamSeekCloser, beep.Format) {
	t.Helper()
	f, err := os.Open(filepath.Join("testdata", name))
	if err != nil {
		t.Fatalf("open fixture: %v", err)
	}
	streamer, format, err := newOpusStreamer(f)
	if err != nil {
		_ = f.Close()
		t.Fatalf("newOpusStreamer: %v", err)
	}
	t.Cleanup(func() { _ = streamer.Close() })
	return streamer, format
}

func TestNewOpusStreamerFormatAndLength(t *testing.T) {
	streamer, format := openOpusFixture(t, "sample.opus")
	if format.SampleRate != 48000 || format.NumChannels != 2 || format.Precision != 2 {
		t.Fatalf("format = %+v, want 48000 Hz, 2 channels, precision 2", format)
	}
	if streamer.Len() != 24000 {
		t.Fatalf("Len() = %d, want 24000", streamer.Len())
	}
	if streamer.Position() != 0 {
		t.Fatalf("Position() = %d, want 0", streamer.Position())
	}
}

func TestOpusStreamerStreamsAudio(t *testing.T) {
	streamer, _ := openOpusFixture(t, "sample.opus")
	buf := make([][2]float64, 512)
	n, ok := streamer.Stream(buf)
	if !ok || n == 0 {
		t.Fatalf("Stream() = %d, %v; want audio", n, ok)
	}
	if streamer.Position() != n {
		t.Fatalf("Position() = %d, want %d", streamer.Position(), n)
	}
	nonZero := false
	for _, frame := range buf[:n] {
		if frame[0] != 0 || frame[1] != 0 {
			nonZero = true
			break
		}
	}
	if !nonZero {
		t.Fatal("decoded audio is silent")
	}
}

func TestOpusStreamerSeeks(t *testing.T) {
	streamer, _ := openOpusFixture(t, "sample.opus")
	if err := streamer.Seek(12000); err != nil {
		t.Fatalf("Seek(12000): %v", err)
	}
	if streamer.Position() != 12000 {
		t.Fatalf("Position() = %d, want 12000", streamer.Position())
	}
	buf := make([][2]float64, 512)
	n, ok := streamer.Stream(buf)
	if !ok || n == 0 {
		t.Fatalf("Stream() after seek = %d, %v; want audio", n, ok)
	}
	if streamer.Position() != 12000+n {
		t.Fatalf("Position() = %d, want %d", streamer.Position(), 12000+n)
	}
	if err := streamer.Seek(streamer.Len()); err != nil {
		t.Fatalf("Seek(end): %v", err)
	}
	if _, ok := streamer.Stream(buf); ok {
		t.Fatal("Stream() at end should return ok=false")
	}
}

func TestOpusStreamerDuplicatesMono(t *testing.T) {
	streamer, format := openOpusFixture(t, "sample_mono.opus")
	if format.NumChannels != 2 {
		t.Fatalf("NumChannels = %d, want 2 (mono duplicated)", format.NumChannels)
	}
	buf := make([][2]float64, 512)
	n, ok := streamer.Stream(buf)
	if !ok || n == 0 {
		t.Fatalf("Stream() = %d, %v; want audio", n, ok)
	}
	nonZero := false
	for _, frame := range buf[:n] {
		if frame[0] != frame[1] {
			t.Fatalf("mono frame = %v, want identical channels", frame)
		}
		if frame[0] != 0 {
			nonZero = true
		}
	}
	if !nonZero {
		t.Fatal("decoded mono audio is silent")
	}
}

func TestOpusStreamerCloseIsIdempotent(t *testing.T) {
	f, err := os.Open(filepath.Join("testdata", "sample.opus"))
	if err != nil {
		t.Fatalf("open fixture: %v", err)
	}
	streamer, _, err := newOpusStreamer(f)
	if err != nil {
		_ = f.Close()
		t.Fatalf("newOpusStreamer: %v", err)
	}
	if err := streamer.Close(); err != nil {
		t.Fatalf("first Close: %v", err)
	}
	if err := streamer.Close(); err != nil {
		t.Fatalf("second Close: %v", err)
	}
}
