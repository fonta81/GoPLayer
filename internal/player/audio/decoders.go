package audio

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/faiface/beep"
	"github.com/faiface/beep/flac"
	"github.com/faiface/beep/mp3"
	"github.com/faiface/beep/vorbis"
	"github.com/faiface/beep/wav"
	"github.com/tphakala/go-opus/oggopus"
)

func openStreamer(path string) (beep.StreamSeekCloser, beep.Format, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, beep.Format{}, fmt.Errorf("abrir archivo: %w", err)
	}

	var (
		streamer beep.StreamSeekCloser
		format   beep.Format
	)

	switch ext := strings.ToLower(filepath.Ext(path)); ext {
	case ".mp3":
		streamer, format, err = mp3.Decode(file)
	case ".wav":
		streamer, format, err = wav.Decode(file)
	case ".flac":
		streamer, format, err = flac.Decode(file)
	case ".opus":
		streamer, format, err = newOpusStreamer(file)
	case ".ogg":
		streamer, format, err = newOpusStreamer(file)
		if err != nil && errors.Is(err, oggopus.ErrNotOpus) {
			if _, seekErr := file.Seek(0, io.SeekStart); seekErr != nil {
				_ = file.Close()
				return nil, beep.Format{}, fmt.Errorf("error al rebobinar %s: %w", path, seekErr)
			}
			streamer, format, err = vorbis.Decode(file)
		}
	default:
		_ = file.Close()
		return nil, beep.Format{}, fmt.Errorf("formato no soportado: %s", ext)
	}

	if err != nil {
		_ = file.Close()
		return nil, beep.Format{}, fmt.Errorf("error al decodificar %s: %w", path, err)
	}

	return streamer, format, nil
}
