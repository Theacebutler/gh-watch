# gh-watch-runs

Interactive TUI to browse and watch GitHub Actions workflow runs.

Built with Go, [Bubble Tea](https://github.com/charmbracelet/bubbletea), and [Lip Gloss](https://github.com/charmbracelet/lipgloss). It uses the local `gh` CLI for GitHub authentication and data.

## Prerequisites

- [GitHub CLI (`gh`)](https://cli.github.com/) installed and authenticated
- Go 1.21+ (for building from source)

## Installation

```bash
gh extension install theacebutler/gh-watch-runs
```

## Usage

```bash
gh watch-runs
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
go build -o gh-watch-runs .
./gh-watch-runs
```

## Migration notes

The previous Bash/fzf/tmux implementation is being ported to a Go TUI. See [`docs/migration-go-tui.md`](docs/migration-go-tui.md) for the migration sketch.

## License

MIT
