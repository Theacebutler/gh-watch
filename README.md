# gh-watch

Interactive TUI to browse and watch GitHub Actions workflow runs.

Built with Go, [Bubble Tea v2](https://charm.land/bubbletea/v2), [Bubbles](https://charm.land/bubbles/v2), and [Lip Gloss v2]. It uses the local `gh` CLI for GitHub authentication and data.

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

Run from inside any git repository with GitHub Actions, or pass a repository/run reference directly.

## Usage

```bash
# Current repository (requires a local git checkout connected to GitHub)
gh watch

# Runs in another repository — no local checkout needed
gh watch owner/repo
gh watch https://github.com/owner/repo

# Watch a single run directly
gh watch https://github.com/owner/repo/actions/runs/123456

# Watch all runs in a user's repositories
gh watch --user octocat

# Runs in a repo, filtered by who triggered them
gh watch --user octocat owner/repo
```

You can also type any of these targets into the search bar in the top right of the TUI and press `enter`. Clear the bar and press `enter` to return to the current repository.

## Controls

- `↑`/`↓` or `j`/`k`: move selection
- `/`: filter runs
- `enter`: watch the selected run's live progress (in-app)
- `esc`: return from the watch view to the run list
- `r`: refresh run list
- `s`: focus the repository/run search bar (`enter` submits, `esc` blurs)
- `q`: quit

## How it works

1. Verifies `gh` is installed.
2. Loads recent workflow runs via `gh run list --json`, adding `--repo owner/repo` when a repository was provided or searched. With `--user`, runs are aggregated across that user's repositories.
3. Shows runs in a Bubble Tea list with a detail pane (status, conclusion, branch, event, timestamps, URL, ID) and a search bar for other repositories, users, or run URLs.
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
