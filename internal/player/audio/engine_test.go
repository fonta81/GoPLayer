package audio

import (
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/faiface/beep"
	"github.com/fonta81/Reproductor-go/internal/player/eq"
)

type fakeSeekStreamer struct {
	mu      sync.Mutex
	pos     int
	length  int
	closed  bool
	lastErr error
	onSeek  func()
}

func (f *fakeSeekStreamer) Stream(samples [][2]float64) (int, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.pos >= f.length {
		return 0, false
	}
	n := min(len(samples), f.length-f.pos)
	f.pos += n
	return n, true
}

func (f *fakeSeekStreamer) Len() int { return f.length }

func (f *fakeSeekStreamer) Position() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.pos
}

func (f *fakeSeekStreamer) Seek(p int) error {
	if f.onSeek != nil {
		f.onSeek()
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.pos = p
	return f.lastErr
}

func (f *fakeSeekStreamer) Close() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.closed = true
	return nil
}

func (f *fakeSeekStreamer) Err() error { return nil }

func newFakeEngine(t *testing.T, fake *fakeSeekStreamer) (*AudioEngine, *beep.Ctrl) {
	t.Helper()
	engine := NewAudioEngine()
	ctrl := &beep.Ctrl{Streamer: fake}
	engine.streamer = fake
	engine.ctrl = ctrl
	engine.format = beep.Format{SampleRate: 48000, NumChannels: 2, Precision: 2}
	return engine, ctrl
}

func TestAudioEngineSeekPausesAndRestores(t *testing.T) {
	fake := &fakeSeekStreamer{length: 48000}
	engine, ctrl := newFakeEngine(t, fake)
	pausedDuringSeek := false
	fake.onSeek = func() { pausedDuringSeek = ctrl.Paused }

	if err := engine.Seek(10 * time.Millisecond); err != nil {
		t.Fatalf("Seek: %v", err)
	}
	if !pausedDuringSeek {
		t.Fatal("streamer was not paused while seeking")
	}
	if ctrl.Paused {
		t.Fatal("Seek left the streamer paused")
	}
	if got := fake.Position(); got != 480 {
		t.Fatalf("position = %d, want 480", got)
	}
}

func TestAudioEngineSeekPreservesManualPause(t *testing.T) {
	fake := &fakeSeekStreamer{length: 48000}
	engine, ctrl := newFakeEngine(t, fake)
	ctrl.Paused = true

	if err := engine.Seek(10 * time.Millisecond); err != nil {
		t.Fatalf("Seek: %v", err)
	}
	if !ctrl.Paused {
		t.Fatal("Seek resumed a manually paused streamer")
	}
}

func TestAudioEngineSeekErrorRestoresPause(t *testing.T) {
	fake := &fakeSeekStreamer{length: 48000, lastErr: errors.New("boom")}
	engine, ctrl := newFakeEngine(t, fake)

	if err := engine.Seek(10 * time.Millisecond); err == nil {
		t.Fatal("Seek = nil, want error")
	}
	if ctrl.Paused {
		t.Fatal("Seek left the streamer paused after an error")
	}
}

func TestAudioEnginePositionReturnsTargetWhileSeeking(t *testing.T) {
	fake := &fakeSeekStreamer{length: 48000}
	engine, _ := newFakeEngine(t, fake)
	started := make(chan struct{})
	release := make(chan struct{})
	var releaseOnce sync.Once
	releaseSeek := func() { releaseOnce.Do(func() { close(release) }) }
	defer releaseSeek()
	fake.onSeek = func() {
		close(started)
		<-release
	}

	seekErr := make(chan error, 1)
	go func() { seekErr <- engine.Seek(2 * time.Second) }()
	<-started

	position := make(chan time.Duration, 1)
	go func() { position <- engine.Position() }()
	select {
	case got := <-position:
		if got != 2*time.Second {
			t.Fatalf("Position() during seek = %v, want 2s", got)
		}
	case <-time.After(time.Second):
		t.Fatal("Position() blocked during seek")
	}
	releaseSeek()
	if err := <-seekErr; err != nil {
		t.Fatalf("Seek: %v", err)
	}
}

func TestAudioEngineStopWaitsForSeek(t *testing.T) {
	fake := &fakeSeekStreamer{length: 48000}
	engine, _ := newFakeEngine(t, fake)
	started := make(chan struct{})
	release := make(chan struct{})
	fake.onSeek = func() {
		close(started)
		<-release
	}

	seekErr := make(chan error, 1)
	go func() { seekErr <- engine.Seek(10 * time.Millisecond) }()
	<-started

	stopDone := make(chan struct{})
	go func() {
		engine.Stop()
		close(stopDone)
	}()

	select {
	case <-stopDone:
		t.Fatal("Stop returned before the seek finished")
	case <-time.After(50 * time.Millisecond):
	}

	close(release)
	if err := <-seekErr; err != nil {
		t.Fatalf("Seek: %v", err)
	}
	select {
	case <-stopDone:
	case <-time.After(time.Second):
		t.Fatal("Stop did not finish after the seek")
	}
}

func TestAudioEngineSeekInGenerationSeeksCurrentStream(t *testing.T) {
	fake := &fakeSeekStreamer{length: 48000}
	engine, _ := newFakeEngine(t, fake)
	gen := engine.StreamGeneration()

	if err := engine.SeekInGeneration(gen, 10*time.Millisecond); err != nil {
		t.Fatalf("SeekInGeneration: %v", err)
	}
	if got := fake.Position(); got != 480 {
		t.Fatalf("position = %d, want 480", got)
	}
}

func TestAudioEngineSeekInGenerationRejectsReplacedStream(t *testing.T) {
	fake := &fakeSeekStreamer{length: 48000}
	engine, _ := newFakeEngine(t, fake)
	gen := engine.StreamGeneration()
	engine.Stop()

	if err := engine.SeekInGeneration(gen, time.Second); !errors.Is(err, ErrStaleSeek) {
		t.Fatalf("SeekInGeneration after Stop = %v, want ErrStaleSeek", err)
	}
	if got := fake.Position(); got != 0 {
		t.Fatalf("stale seek moved the stream to %d", got)
	}
}

func TestAudioEngineStopCancelsPlaybackWait(t *testing.T) {
	engine := NewAudioEngine()
	_, cancel := engine.startPlaybackSession()

	engine.Stop()

	select {
	case <-cancel:
	default:
		t.Fatal("Stop should cancel the playback wait")
	}
}

func TestAudioEngineConcurrentIdleOperations(t *testing.T) {
	engine := NewAudioEngine()
	var workers sync.WaitGroup
	for range 4 {
		workers.Add(1)
		go func() {
			defer workers.Done()
			for range 20 {
				engine.startPlaybackSession()
				engine.Play()
				engine.Stop()
				engine.Position()
			}
		}()
	}
	workers.Wait()
	engine.Close()
}

func TestAudioEngineIdleStatusSnapshot(t *testing.T) {
	engine := NewAudioEngine()

	if engine.HasEQ() || engine.EQEnabled() || engine.IsMuted() {
		t.Fatal("idle engine should not report enabled audio state")
	}
	if got := engine.GetEQBands(); got != ([eq.BandCount]float64{}) {
		t.Fatalf("idle EQ bands = %v, want zero values", got)
	}
}
