# gh-watch

Interactive TUI to browse and watch GitHub Actions workflow runs.

Built with Go, [Bubble Tea v2](https://charm.land/bubbletea/v2), [Bubbles](https://charm.land/bubbles/v2), and [Lip Gloss v2](https://charm.land/lipgloss/v2). It uses the local `gh` CLI for GitHub authentication and data.

## Prerequisites

- [GitHub CLI (`gh`)](https://cli.github.com/) installed and authenticated
- Go (matching `go.mod`, currently Go 1.25+) for building from source

## Installation

### As a `gh` extension (release asset)

```bash
gh extension install Theacebutler/gh-watch
```

This repository is named `gh-watch`, so the `gh` extension command is:

```bash
gh watch
```

> Releases must include precompiled binaries named with the `gh` extension convention (for example `gh-watch-darwin-arm64`, `gh-watch-linux-amd64`, `gh-watch-windows-amd64.exe`). The included GitHub Actions workflow uses `cli/gh-extension-precompile` to publish those assets on `v*` tags.

### From source

```bash
go build -o gh-watch .
./gh-watch
```

Run from inside any git repository with GitHub Actions. No arguments needed.

## Controls

- `↑`/`↓` or `j`/`k`: move selection
- `/`: filter runs
- `enter`: watch the selected run's live progress (in-app)
- `esc`: return from the watch view to the run list
- `r`: refresh run list
- `q`: quit

## How it works

1. Verifies `gh` is installed.
2. Loads recent workflow runs via `gh run list --json`.
3. Shows runs in a Bubble Tea list with a detail pane (status, conclusion, branch, event, timestamps, URL, ID).
4. On selection, switches to an in-app watch view that polls run status, jobs, and steps every 3 seconds until the run completes.
5. Pressing `q` exits the program.

The entire program — both the run list and the live watch view — renders on one alternate screen, like `less` or `vim`. Its frames, cursor movements, and styles never enter your scrollback. When you quit, the alternate screen is discarded and your original terminal is restored with nothing left from the program on screen.

## Development

```bash
make fmt
make vet
make test
make build
./gh-watch
```

## Release / packaging

- The extension binary name is `gh-watch` (matches this repo name).
- Push a semver tag like `v0.1.0` to trigger `.github/workflows/release.yml`.
- `cli/gh-extension-precompile` builds and uploads platform binaries for `gh extension install`.

## Migration notes

The previous Bash/fzf/tmux implementation was ported to a Go TUI. See [`docs/migration-go-tui.md`](docs/migration-go-tui.md) for the migration sketch.

## License

MIT
