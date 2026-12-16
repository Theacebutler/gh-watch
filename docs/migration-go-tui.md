# Go TUI migration sketch

## Why
The original implementation was a Bash script (`gh-watch-runs`) that pipes `gh run list` JSON through `jq` and `fzf-tmux`, then runs `gh run watch`. It works, but the UI is limited to fzf's table/preview model and is hard to extend.

The target is a Go TUI using Bubble Tea (Model/Update/View) and Lip Gloss (styles/layout), similar to the architecture used by `gh-dash`.

## Current behavior to preserve (phase 1)
- Require `gh` CLI.
- Read recent workflow runs for the current repository.
- Show a selectable list of runs (title-focused) with status/conclusion/context.
- Show run details (branch, status, conclusion, event, created at, URL, ID).
- On Enter, watch the selected run via `gh run watch <id>`.
- Exit cleanly on quit / no selection.

## Proposed structure
```text
main.go                     # entrypoint, wiring
internal/gh/client.go       # gh CLI calls (list runs, watch run)
internal/tui/model.go       # Bubble Tea model (state/update/view)
internal/tui/styles.go      # Lip Gloss styles
```

## gh-dash patterns to borrow
- **Bubble Tea MVU**: one root model, message-driven updates, commands for async work.
- **Lip Gloss styling**: centralized styles for status colors, panes, headers/help.
- **Componentized views**: list pane + detail/preview pane, status/help bar.
- **Async data loading**: fetch runs as a command; keep UI responsive.

## Incremental plan
1. **Port (now)**: Go module + `gh` client + Bubble Tea list/detail UI + `gh run watch` on selection. Keep behavior parity.
2. **TUI improvements**: refresh key, loading/error states, better columns/layout, help footer, responsive resizing.
3. **Feature growth**: filters (branch/status/event), pagination, in-TUI log/watch pane, repo switching.
4. **Packaging**: build/release flow for `gh` extension installs, tests, CI.

## Notes
- Phase 1 shells out to `gh` instead of reimplementing GitHub API auth; this preserves existing auth/context behavior.
- The selected-run watch uses `gh run watch` so log streaming behavior stays familiar.
