package main

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/Theacebutler/gh-watch/internal/gh"
	"github.com/Theacebutler/gh-watch/internal/tui"
)

// The TUI must live entirely on the alternate screen: enter it on the first
// frame and leave it during shutdown so the primary screen and scrollback are
// restored without a closing frame painted into them.
func TestProgramEntersAndExitsAltScreen(t *testing.T) {
	stubGH(t)
	var out bytes.Buffer
	p := tea.NewProgram(
		tui.New(gh.New()),
		tea.WithInput(strings.NewReader("q")),
		tea.WithOutput(&out),
	)

	finalModel, err := p.Run()
	if err != nil {
		t.Fatalf("run program: %v", err)
	}
	if _, ok := finalModel.(tui.Model); !ok {
		t.Fatalf("unexpected final model type %T", finalModel)
	}

	got := out.String()
	if !strings.Contains(got, "\x1b[?1049h") {
		t.Fatalf("program never entered the alternate screen; output: %q", got)
	}
	if !strings.Contains(got, "\x1b[?1049l") {
		t.Fatalf("program never left the alternate screen; output: %q", got)
	}
}

func stubGH(t *testing.T) {
	t.Helper()

	dir := t.TempDir()
	name := "gh"
	body := "#!/bin/sh\necho '[]'\n"
	if runtime.GOOS == "windows" {
		name += ".bat"
		body = "@echo []\n"
	}
	if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o755); err != nil {
		t.Fatalf("write fake gh: %v", err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
}
