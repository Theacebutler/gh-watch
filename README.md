# gh-watch-runs

Interactive TUI to browse and watch GitHub Actions workflow runs.

Built with Go, [Bubble Tea v2](https://charm.land/bubbletea/v2), [Bubbles](https://charm.land/bubbles/v2), and [Lip Gloss v2](https://charm.land/lipgloss/v2). It uses the local `gh` CLI for GitHub authentication and data.

## Prerequisites

- [GitHub CLI (`gh`)](https://cli.github.com/) installed and authenticated
- Go (matching `go.mod`, currently Go 1.25+) for building from source

## Installation

### As a `gh` extension (release asset)

```bash
gh extension install Theacebutler/gh-watch-runs
```

This repository is named `gh-watch-runs`, so the `gh` extension command is:

```bash
gh watch-runs
```

> Releases must include precompiled binaries named with the `gh` extension convention (for example `gh-watch-runs-darwin-arm64`, `gh-watch-runs-linux-amd64`, `gh-watch-runs-windows-amd64.exe`). The included GitHub Actions workflow uses `cli/gh-extension-precompile` to publish those assets on `v*` tags.

### From source

```bash
go build -o gh-watch-runs .
./gh-watch-runs
```

Run from inside any git repository with GitHub Actions. No arguments needed.

## Controls

- `↑`/`↓` or `j`/`k`: move selection
- `/`: filter runs
- `enter`: watch the selected run (`gh run watch`)
- `r`: refresh run list
- `q`: quit

## How it works

1. Verifies `gh` is installed.
2. Loads recent workflow runs via `gh run list --json`.
3. Shows runs in a Bubble Tea list with a detail pane (status, conclusion, branch, event, timestamps, URL, ID).
4. On selection, exits the TUI and runs `gh run watch <databaseId>` to stream logs.

## Development

```bash
make fmt
make vet
make test
make build
./gh-watch-runs
```

## Release / packaging

- The extension binary name is `gh-watch-runs` (matches this repo name).
- Push a semver tag like `v0.1.0` to trigger `.github/workflows/release.yml`.
- `cli/gh-extension-precompile` builds and uploads platform binaries for `gh extension install`.

## Migration notes

The previous Bash/fzf/tmux implementation was ported to a Go TUI. See [`docs/migration-go-tui.md`](docs/migration-go-tui.md) for the migration sketch.

## License

MIT
