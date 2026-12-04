# Contributing to GoPlayer

Thanks for your interest in GoPlayer. This document explains how to set up the
project, run the checks, and submit a change that is easy to review.

By participating in this project you agree to follow our
[Code of Conduct](CODE_OF_CONDUCT.md).

## Ways to contribute

- **Report a bug** with the [bug report form](https://github.com/fonta81/Reproductor-go/issues/new?template=bug_report.yml).
- **Suggest a feature** with the [feature request form](https://github.com/fonta81/Reproductor-go/issues/new?template=feature_request.yml).
- **Improve the docs** in `README.md` or `README.es.md`.
- **Send code**: bug fixes, new playback features, TUI improvements, or tests.

If you are unsure whether an idea fits, open an issue first and we can discuss
the approach before you write code.

## Development setup

GoPlayer is written in Go and uses Bubble Tea, Lipgloss, and Beep.

### Requirements

- **Go 1.26.5 or newer**, matching `go.mod`.
- On Linux, the audio development libraries used by Beep, such as `alsa-lib`
  and `pkg-config`.
- Optional: **Nix** with flakes enabled for a ready-made environment.

### With Nix (recommended on NixOS)

```bash
nix develop
```

### Without Nix

Install Go and the audio development packages for your distribution, then:

```bash
go mod tidy
```

## Build, run, and test

```bash
# Build the binary
go build ./cmd/goplayer

# Run from source
go run ./cmd/goplayer

# Run against a specific music directory
go run ./cmd/goplayer -dir /path/to/your/music

# Run the full test suite
go test ./...

# Format the code
gofmt -w .
```

Before opening a pull request, make sure `go test ./...` passes and the code is
formatted with `gofmt`.

## Project layout

```text
cmd/goplayer/            Entry point
internal/player/audio    Playback engine and controls (Beep)
internal/player/config   Persistent configuration
internal/player/eq       Five-band equalizer
internal/player/format   Audio format helpers
internal/player/library  Directory scanning and metadata extraction
internal/player/model    Tracks, playlists, and playback state
internal/player/tui      Bubble Tea models, input, updates, and views
menu/                    Main menu TUI model and tests
test_music/              Small audio fixtures used by tests
```

The app follows The Elm Architecture (Model-View-Update) through Bubble Tea:
input arrives as messages, models update their state, and `View()` renders the
screen. Keep changes inside that flow instead of adding ad-hoc side effects.

## Branch and commit style

- Branch from `master` and use a descriptive name, for example
  `fix/playlist-shuffle` or `docs/contributing-guide`.
- Write commits in the imperative mood with a scope when it helps:
  - `feat(playlist): add shuffle-cycle test`
  - `fix(audio): handle missing output device`
  - `refactor(tui): separate browser state`
  - `docs: update keybindings`
- Keep each pull request focused on one change.

## Pull request checklist

- [ ] The change is described in the PR summary and linked to an issue when one exists.
- [ ] `gofmt -w .` was run.
- [ ] `go test ./...` passes.
- [ ] New behavior has tests, and existing tests still cover the changed code.
- [ ] User-facing changes are reflected in `README.md` and, when relevant,
      `README.es.md`.
- [ ] The PR template checklist is complete.

## Review process

A maintainer will review your pull request, ask questions if something is
unclear, and merge it once the checks and the discussion are settled. Small,
focused PRs with tests are reviewed fastest. Please be patient: this is a
volunteer-run project.

## License

GoPlayer is released under the [MIT License](LICENSE). By submitting a pull
request you agree that your contribution is licensed under the same terms.
