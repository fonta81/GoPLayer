package audio

import (
	"encoding/binary"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/faiface/beep"
	"github.com/tphakala/go-opus/opus"
)

func openOpusPath(t *testing.T, path string) (beep.StreamSeekCloser, beep.Format) {
	t.Helper()
	f, err := os.Open(path)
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

func openOpusFixture(t *testing.T, name string) (beep.StreamSeekCloser, beep.Format) {
	return openOpusPath(t, filepath.Join("testdata", name))
}

func TestConvertOpusPCM(t *testing.T) {
	tests := []struct {
		name     string
		pcm      []byte
		channels int
		want     [][2]float64
	}{
		{
			name:     "stereo order and normalization",
			pcm:      []byte{0x00, 0x80, 0xff, 0x7f, 0x00},
			channels: 2,
			want:     [][2]float64{{-1, float64(32767) / 32768}},
		},
		{
			name:     "mono duplication",
			pcm:      []byte{0x00, 0x80, 0x00},
			channels: 1,
			want:     [][2]float64{{-1, -1}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			samples := make([][2]float64, 2)
			if got := convertOpusPCM(tt.pcm, tt.channels, samples); got != len(tt.want) {
				t.Fatalf("convertOpusPCM() = %d frames, want %d", got, len(tt.want))
			}
			for i, want := range tt.want {
				if samples[i] != want {
					t.Errorf("sample %d = %v, want %v", i, samples[i], want)
				}
			}
		})
	}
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

// writeNonZeroOffsetOpus copies a fixture and rewrites the granule of its first
// audio page (page index 2) to sum+24, recomputing the page CRC.
func writeNonZeroOffsetOpus(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	off := 0
	for page := 0; ; page++ {
		if off+27 > len(data) || string(data[off:off+4]) != "OggS" {
			t.Fatalf("no Ogg page %d at offset %d", page, off)
		}
		nseg := int(data[off+26])
		hdrEnd := off + 27 + nseg
		bodyLen := 0
		for _, l := range data[off+27 : hdrEnd] {
			bodyLen += int(l)
		}
		pageEnd := hdrEnd + bodyLen
		if pageEnd > len(data) {
			t.Fatalf("truncated fixture page %d", page)
		}
		if page == 2 {
			pos, pkt, sum := hdrEnd, []byte{}, int64(0)
			for _, l := range data[off+27 : hdrEnd] {
				pkt = append(pkt, data[pos:pos+int(l)]...)
				pos += int(l)
				if l < 255 {
					n, err := opus.PacketDuration(pkt)
					if err != nil {
						t.Fatalf("packet duration: %v", err)
					}
					sum += int64(n)
					pkt = pkt[:0]
				}
			}
			binary.LittleEndian.PutUint64(data[off+6:off+14], uint64(sum+24))
			for i := off + 22; i < off+26; i++ {
				data[i] = 0
			}
			binary.LittleEndian.PutUint32(data[off+22:off+26], oggCRC(data[off:pageEnd]))
			break
		}
		off = pageEnd
	}
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatalf("write fixture: %v", err)
	}
	return path
}

func TestNewOpusStreamerNonZeroGranuleLength(t *testing.T) {
	path := writeNonZeroOffsetOpus(t, "sample.opus")
	f, err := os.Open(path)
	if err != nil {
		t.Fatalf("open fixture: %v", err)
	}
	streamer, format, err := newOpusStreamer(f)
	if err != nil {
		t.Fatalf("newOpusStreamer: %v", err)
	}
	t.Cleanup(func() { _ = streamer.Close() })
	if format.SampleRate != 48000 || format.NumChannels != 2 {
		t.Fatalf("format = %+v, want 48000 Hz, 2 channels", format)
	}
	if got, want := streamer.Len(), 24648; got != want {
		t.Fatalf("Len() = %d, want %d", got, want)
	}
	buf := make([][2]float64, 512)
	total := 0
	for {
		n, ok := streamer.Stream(buf)
		total += n
		if !ok {
			break
		}
	}
	if total != streamer.Len() {
		t.Fatalf("decoded %d samples, want Len() = %d", total, streamer.Len())
	}
}

func TestScanOpusLengthRejectsZeroOffsetStream(t *testing.T) {
	f, err := os.Open(filepath.Join("testdata", "sample.opus"))
	if err != nil {
		t.Fatalf("open fixture: %v", err)
	}
	defer f.Close()
	if _, err := scanOpusLength(f); err == nil {
		t.Fatal("scanOpusLength accepted a stream without a positive initial offset")
	}
}

func TestOpusStreamerNonZeroGranuleSeek(t *testing.T) {
	path := writeNonZeroOffsetOpus(t, "sample.opus")
	f, err := os.Open(path)
	if err != nil {
		t.Fatalf("open fixture: %v", err)
	}
	streamer, _, err := newOpusStreamer(f)
	if err != nil {
		t.Fatalf("newOpusStreamer: %v", err)
	}
	t.Cleanup(func() { _ = streamer.Close() })

	ref := make([][2]float64, streamer.Len())
	n := 0
	for n < len(ref) {
		got, ok := streamer.Stream(ref[n:])
		n += got
		if !ok {
			break
		}
	}
	if n != len(ref) {
		t.Fatalf("sequential decode = %d samples, want %d", n, len(ref))
	}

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
	for i := range buf[:n] {
		if buf[i] != ref[12000+i] {
			t.Fatalf("sample %d = %v, want %v", 12000+i, buf[i], ref[12000+i])
		}
	}
}

func TestOpusStreamerNonZeroGranuleSeekForward(t *testing.T) {
	path := writeNonZeroOffsetOpus(t, "sample.opus")

	refStreamer, _ := openOpusPath(t, path)
	ref := make([][2]float64, refStreamer.Len())
	refN := 0
	for refN < len(ref) {
		n, ok := refStreamer.Stream(ref[refN:])
		refN += n
		if !ok {
			break
		}
	}
	if refN != len(ref) {
		t.Fatalf("sequential decode = %d samples, want %d", refN, len(ref))
	}

	streamer, _ := openOpusPath(t, path)
	head := make([][2]float64, 1000)
	if n, ok := streamer.Stream(head); !ok || n != len(head) {
		t.Fatalf("initial Stream() = %d, %v; want %d", n, ok, len(head))
	}
	if err := streamer.Seek(12000); err != nil {
		t.Fatalf("Seek(12000): %v", err)
	}
	if streamer.Position() != 12000 {
		t.Fatalf("Position() = %d, want 12000", streamer.Position())
	}
	buf := make([][2]float64, 512)
	n, ok := streamer.Stream(buf)
	if !ok || n == 0 {
		t.Fatalf("Stream() after forward seek = %d, %v", n, ok)
	}
	for i := range buf[:n] {
		if buf[i] != ref[12000+i] {
			t.Fatalf("sample %d = %v, want %v", 12000+i, buf[i], ref[12000+i])
		}
	}
}

func TestOpusStreamerSeekPastDecodedEndFails(t *testing.T) {
	path := writeNonZeroOffsetOpus(t, "sample.opus")
	streamer, _ := openOpusPath(t, path)
	s := streamer.(*opusStreamer)
	s.length += 4800 // simula una duración declarada mayor que lo decodificable

	if err := streamer.Seek(s.length); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("Seek(Len) = %v, want io.ErrUnexpectedEOF", err)
	}
}
