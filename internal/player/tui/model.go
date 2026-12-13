package tui

import (
	"sync"
	"sync/atomic"
	"time"

	"github.com/charmbracelet/bubbles/progress"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/fonta81/Reproductor-go/internal/player/audio"
	"github.com/fonta81/Reproductor-go/internal/player/model"
)

var defaultScanDirs = []string{defaultDir, "./songs"}

type browserEntry struct {
	name  string
	isDir bool
}

type PlaybackUIState struct {
	State       model.PlaybackState
	Elapsed     time.Duration
	TotalTime   time.Duration
	CursorIndex int
	VolumeLevel float64
	LastError   error
}

type ViewState struct {
	Width       int
	Height      int
	ProgressBar progress.Model
	ShowHelp    bool
	ShowQueue   bool
}

type BrowserState struct {
	Picking bool
	Path    string
	Entries []browserEntry
	Cursor  int
}

type FilterState struct {
	Active            bool
	Input             textinput.Model
	Query             string
	FilteredIndices   []int
	FilterCursor      int
	SearchCandidates  []searchCandidate
	SearchRevision    uint64
	SuggestionLimit   int
	SuggestionIndices []int
	SuggestionCursor  int
}

type EqualizerState struct {
	Active bool
	Cursor int
}

type LibraryState struct {
	MusicDir string
}

type seekTracker struct {
	mu  sync.Mutex
	gen atomic.Uint64
}

type AppModel struct {
	playlist *model.Playlist
	Audio    *audio.AudioEngine
	seek     *seekTracker

	playback  PlaybackUIState
	view      ViewState
	browser   BrowserState
	filter    FilterState
	equalizer EqualizerState
	library   LibraryState
}

func NewAppModel(initialDir string) AppModel {
	bar := progress.New(progress.WithDefaultGradient())
	bar.Width = progressWidth
	bar.ShowPercentage = false

	ti := textinput.New()
	ti.Placeholder = "Buscar título o artista..."
	ti.CharLimit = 200
	ti.Width = 40

	return AppModel{
		playlist: model.NewPlaylist(),
		Audio:    audio.NewAudioEngine(),
		seek:     &seekTracker{},
		playback: PlaybackUIState{
			State:       model.StateStopped,
			VolumeLevel: 0,
		},
		view: ViewState{
			ProgressBar: bar,
			ShowHelp:    false,
			ShowQueue:   true,
		},
		filter: FilterState{
			Input:           ti,
			SuggestionLimit: 6,
		},
		library: LibraryState{
			MusicDir: initialDir,
		},
	}
}
