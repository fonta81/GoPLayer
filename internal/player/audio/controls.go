package audio

import (
	"errors"
	"fmt"
	"time"

	"github.com/faiface/beep"
	"github.com/faiface/beep/speaker"
	"github.com/fonta81/Reproductor-go/internal/player/eq"
)

// ErrStaleSeek indica que el stream cambió entre que se pidió el seek y su ejecución.
var ErrStaleSeek = errors.New("el stream cambió durante el seek")

func (ae *AudioEngine) Pause() {
	speaker.Lock()
	defer speaker.Unlock()
	if ae.ctrl != nil {
		ae.ctrl.Paused = true
	}
}

func (ae *AudioEngine) Resume() {
	speaker.Lock()
	defer speaker.Unlock()
	if ae.ctrl != nil {
		ae.ctrl.Paused = false
	}
}

func (ae *AudioEngine) SetVolume(level float64) {
	speaker.Lock()
	defer speaker.Unlock()
	if ae.volume != nil {
		ae.volume.Volume = level
	}
}

func (ae *AudioEngine) ToggleMute() {
	speaker.Lock()
	defer speaker.Unlock()
	if ae.volume != nil {
		ae.volume.Silent = !ae.volume.Silent
		ae.statusMu.Lock()
		ae.muted = ae.volume.Silent
		ae.statusMu.Unlock()
	}
}

func (ae *AudioEngine) SetEQBand(band int, gainDB float64) {
	speaker.Lock()
	defer speaker.Unlock()
	if ae.eq != nil {
		ae.eq.SetGain(band, gainDB)
		ae.statusMu.Lock()
		ae.eqGains = ae.eq.Gains
		ae.statusMu.Unlock()
	}
}

func (ae *AudioEngine) GetEQBands() [eq.BandCount]float64 {
	ae.statusMu.RLock()
	defer ae.statusMu.RUnlock()
	return ae.eqGains
}

func (ae *AudioEngine) ToggleEQ() bool {
	speaker.Lock()
	defer speaker.Unlock()
	if ae.eq == nil {
		return false
	}
	ae.eq.Enabled = !ae.eq.Enabled
	ae.statusMu.Lock()
	ae.eqEnabled = ae.eq.Enabled
	ae.statusMu.Unlock()
	return ae.eq.Enabled
}

func (ae *AudioEngine) HasEQ() bool {
	ae.statusMu.RLock()
	defer ae.statusMu.RUnlock()
	return ae.hasEQ
}

func (ae *AudioEngine) EQEnabled() bool {
	ae.statusMu.RLock()
	defer ae.statusMu.RUnlock()
	return ae.eqEnabled
}

func (ae *AudioEngine) IsMuted() bool {
	ae.statusMu.RLock()
	defer ae.statusMu.RUnlock()
	return ae.muted
}

func (ae *AudioEngine) Position() time.Duration {
	if !ae.seekMu.TryLock() {
		return time.Duration(ae.lastPosition.Load())
	}
	defer ae.seekMu.Unlock()

	speaker.Lock()
	defer speaker.Unlock()
	if ae.streamer == nil {
		ae.lastPosition.Store(0)
		return 0
	}
	position := ae.format.SampleRate.D(ae.streamer.Position())
	ae.lastPosition.Store(int64(position))
	return position
}

// StreamGeneration identifica el stream cargado. Cambia cada vez que Load o Stop
// publican un streamer distinto, para que un seek diferido no se aplique a otra pista.
func (ae *AudioEngine) StreamGeneration() uint64 {
	return ae.streamGen.Load()
}

func (ae *AudioEngine) Seek(position time.Duration) error {
	return ae.seek(0, position, false)
}

// SeekInGeneration ejecuta el seek solo si el stream sigue siendo el que tenía gen.
func (ae *AudioEngine) SeekInGeneration(gen uint64, position time.Duration) error {
	return ae.seek(gen, position, true)
}

func (ae *AudioEngine) seek(gen uint64, position time.Duration, checkGen bool) error {
	ae.seekMu.Lock()
	defer ae.seekMu.Unlock()

	if checkGen && gen != ae.streamGen.Load() {
		return ErrStaleSeek
	}

	speaker.Lock()
	streamer := ae.streamer
	format := ae.format
	ctrl := ae.ctrl
	if streamer == nil {
		speaker.Unlock()
		return fmt.Errorf("no hay stream activo")
	}
	seeker, ok := streamer.(beep.StreamSeeker)
	if !ok {
		speaker.Unlock()
		return fmt.Errorf("formato no permite seek")
	}
	prevPaused := ctrl != nil && ctrl.Paused
	if ctrl != nil {
		ctrl.Paused = true
	}
	speaker.Unlock()

	samples := format.SampleRate.N(position)
	ae.lastPosition.Store(int64(position))
	err := seeker.Seek(samples)
	ae.restorePause(ctrl, prevPaused)

	if err != nil {
		return fmt.Errorf("seek fallido: %w", err)
	}
	return nil
}

func (ae *AudioEngine) restorePause(ctrl *beep.Ctrl, prevPaused bool) {
	if ctrl == nil {
		return
	}
	speaker.Lock()
	defer speaker.Unlock()
	if ae.ctrl == ctrl {
		ctrl.Paused = prevPaused
	}
}
