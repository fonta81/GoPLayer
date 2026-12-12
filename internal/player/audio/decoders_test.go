package audio

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/faiface/beep"
)

func openDecoderFixture(t *testing.T, path string) (beep.StreamSeekCloser, beep.Format) {
	t.Helper()
	streamer, format, err := openStreamer(path)
	if err != nil {
		t.Fatalf("openStreamer(%q): %v", path, err)
	}
	t.Cleanup(func() { _ = streamer.Close() })
	return streamer, format
}

func TestOpenStreamerOpus(t *testing.T) {
	streamer, format := openDecoderFixture(t, filepath.Join("testdata", "sample.opus"))
	if format.SampleRate != 48000 || streamer.Len() != 24000 {
		t.Fatalf("format/Len = %+v/%d, want 48000 Hz/24000", format, streamer.Len())
	}
}

func TestOpenStreamerOggOpus(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("testdata", "sample.opus"))
	if err != nil {
		t.Fatalf("read opus fixture: %v", err)
	}
	path := filepath.Join(t.TempDir(), "sample.ogg")
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatalf("write ogg fixture: %v", err)
	}
	streamer, format := openDecoderFixture(t, path)
	if format.SampleRate != 48000 || streamer.Len() != 24000 {
		t.Fatalf("format/Len = %+v/%d, want 48000 Hz/24000", format, streamer.Len())
	}
}

func TestOpenStreamerOggVorbis(t *testing.T) {
	streamer, format := openDecoderFixture(t, filepath.Join("testdata", "sample_vorbis.ogg"))
	if format.SampleRate != 48000 {
		t.Fatalf("SampleRate = %d, want 48000", format.SampleRate)
	}
	buf := make([][2]float64, 256)
	n, ok := streamer.Stream(buf)
	if !ok || n == 0 {
		t.Fatalf("Vorbis Stream() = %d, %v; want audio", n, ok)
	}
}

func TestOpenStreamerKeepsMP3Support(t *testing.T) {
	streamer, format := openDecoderFixture(t, filepath.Join("testdata", "sample.mp3"))
	if format.SampleRate != 48000 || streamer.Len() <= 0 {
		t.Fatalf("format/Len = %+v/%d, want 48000 Hz and positive length", format, streamer.Len())
	}
}

func TestOpenStreamerUnsupportedExtension(t *testing.T) {
	path := filepath.Join(t.TempDir(), "track.txt")
	if err := os.WriteFile(path, []byte("not audio"), 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}
	_, _, err := openStreamer(path)
	if err == nil || !strings.Contains(err.Error(), "formato no soportado") {
		t.Fatalf("error = %v, want formato no soportado", err)
	}
}

func TestOpenStreamerRejectsInvalidOpus(t *testing.T) {
	path := filepath.Join(t.TempDir(), "broken.opus")
	if err := os.WriteFile(path, []byte("not an opus file"), 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}
	if _, _, err := openStreamer(path); err == nil {
		t.Fatal("openStreamer accepted an invalid .opus file")
	}
}

func TestOpenStreamerRejectsCorruptOggOpus(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("testdata", "sample.opus"))
	if err != nil {
		t.Fatalf("read opus fixture: %v", err)
	}
	if len(data) < 500 {
		t.Fatalf("opus fixture too small: %d bytes", len(data))
	}
	path := filepath.Join(t.TempDir(), "corrupt.ogg")
	if err := os.WriteFile(path, data[:450], 0o644); err != nil {
		t.Fatalf("write corrupt ogg: %v", err)
	}
	_, _, err = openStreamer(path)
	if err == nil {
		t.Fatal("openStreamer accepted a corrupt Ogg Opus file")
	}
	if !strings.Contains(err.Error(), "calcular duración de Opus") {
		t.Fatalf("error = %v, want Opus length failure (no Vorbis fallback)", err)
	}
}

func TestOpenStreamerNonZeroGranuleOpus(t *testing.T) {
	path := writeNonZeroOffsetOpus(t, "sample.opus")
	streamer, format := openDecoderFixture(t, path)
	if format.SampleRate != 48000 {
		t.Fatalf("SampleRate = %d, want 48000", format.SampleRate)
	}
	if streamer.Len() != 24648 {
		t.Fatalf("Len() = %d, want 24648", streamer.Len())
	}
}
