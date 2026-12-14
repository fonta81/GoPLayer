package audio

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/faiface/beep"
	"github.com/tphakala/go-opus/oggopus"
)

const opusSampleRate = beep.SampleRate(48000)

type opusStreamer struct {
	dec      *oggopus.Decoder
	file     *os.File
	channels int
	length   int
	pos      int
	pcm      []byte
	pending  [4]byte
	pendingN int
	err      error
	closed   bool
	seekable bool
}

func newOpusStreamer(file *os.File) (beep.StreamSeekCloser, beep.Format, error) {
	dec, err := oggopus.NewDecoder(file)
	if err != nil {
		return nil, beep.Format{}, err
	}

	info := dec.Info()
	seekable := true
	length, err := dec.Length()
	if err != nil {
		if !errors.Is(err, oggopus.ErrSeekUnsupported) {
			return nil, beep.Format{}, fmt.Errorf("calcular duración de Opus: %w", err)
		}
		seekable = false
		length, err = opusSequentialLength(file, info.PreSkip)
		if err != nil {
			return nil, beep.Format{}, fmt.Errorf("calcular duración de Opus: %w", err)
		}
	}

	channels := info.Channels
	if channels != 1 && channels != 2 {
		return nil, beep.Format{}, fmt.Errorf("opus con %d canales no soportado", channels)
	}

	streamer := &opusStreamer{
		dec:      dec,
		file:     file,
		channels: channels,
		length:   int(length),
		pcm:      make([]byte, 0, 4096),
		seekable: seekable,
	}
	format := beep.Format{SampleRate: opusSampleRate, NumChannels: 2, Precision: 2}
	return streamer, format, nil
}

func convertOpusPCM(pcm []byte, channels int, samples [][2]float64) int {
	frameBytes := 2 * channels
	frames := min(len(pcm)/frameBytes, len(samples))
	for i := 0; i < frames; i++ {
		base := i * frameBytes
		left := float64(int16(binary.LittleEndian.Uint16(pcm[base:]))) / 32768
		if channels == 1 {
			samples[i] = [2]float64{left, left}
			continue
		}
		right := float64(int16(binary.LittleEndian.Uint16(pcm[base+2:]))) / 32768
		samples[i] = [2]float64{left, right}
	}
	return frames
}

func (s *opusStreamer) Stream(samples [][2]float64) (int, bool) {
	if s.err != nil || s.closed || len(samples) == 0 {
		return 0, false
	}

	frameBytes := 2 * s.channels
	need := len(samples) * frameBytes
	if cap(s.pcm) < need {
		s.pcm = make([]byte, need)
	}
	buf := s.pcm[:need]

	total := copy(buf, s.pending[:s.pendingN])
	s.pendingN = 0

	for total < len(buf) {
		n, err := s.dec.Read(buf[total:])
		total += n
		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			s.err = err
			return 0, false
		}
		if n == 0 {
			break
		}
	}

	frames := convertOpusPCM(buf[:total], s.channels, samples)
	if leftover := total % frameBytes; leftover > 0 {
		s.pendingN = copy(s.pending[:], buf[frames*frameBytes:total])
	}

	s.pos += frames
	if frames == 0 {
		return 0, false
	}
	return frames, true
}

func (s *opusStreamer) Len() int {
	return s.length
}

func (s *opusStreamer) Position() int {
	return s.pos
}

func (s *opusStreamer) Seek(p int) error {
	p = max(0, min(p, s.length))
	if !s.seekable {
		if p >= s.pos && s.err == nil && !s.closed {
			return s.skipTo(p)
		}
		return s.seekSequential(p)
	}
	position, err := s.dec.SeekToSample(int64(p))
	if err != nil {
		return err
	}
	s.pos = int(position)
	s.pendingN = 0
	s.err = nil
	return nil
}

func (s *opusStreamer) seekSequential(p int) error {
	if _, err := s.file.Seek(0, io.SeekStart); err != nil {
		return err
	}
	if err := s.dec.Reset(s.file); err != nil {
		return err
	}
	s.pos = 0
	s.pendingN = 0
	s.err = nil
	return s.skipTo(p)
}

func (s *opusStreamer) skipTo(p int) error {
	scratch := make([][2]float64, 4096)
	for s.pos < p {
		want := min(p-s.pos, len(scratch))
		n, ok := s.Stream(scratch[:want])
		if n == 0 || !ok {
			break
		}
	}
	if s.err != nil {
		return s.err
	}
	if s.pos < p {
		return io.ErrUnexpectedEOF
	}
	return nil
}

func (s *opusStreamer) Close() error {
	if s.closed {
		return nil
	}
	s.closed = true
	return s.file.Close()
}

func (s *opusStreamer) Err() error {
	return s.err
}
