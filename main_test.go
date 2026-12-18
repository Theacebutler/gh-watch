package main

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/Theacebutler/gh-watch/internal/gh"
	"github.com/Theacebutler/gh-watch/internal/tui"
)

const stubRunList = `[{"databaseId":1234,"displayTitle":"Test run","workflowName":"CI","status":"in_progress","conclusion":"","event":"push","headBranch":"main","createdAt":"2026-12-18T00:00:00Z","updatedAt":"2026-12-18T00:00:00Z","url":"https://example.com/runs/1234","attempt":1}]`

const stubRunDetail = `{"databaseId":1234,"displayTitle":"Test run","workflowName":"CI","status":"in_progress","conclusion":"","event":"push","headBranch":"main","url":"https://example.com/runs/1234","jobs":[{"databaseId":1,"name":"build","status":"in_progress","conclusion":"","steps":[{"name":"Checkout","status":"completed","conclusion":"success","number":1},{"name":"Test","status":"in_progress","conclusion":"","number":2}]}]}`

// The run list and the live watch view must share one alternate screen: enter
// it once on the first frame and leave it once during shutdown, with no nested
// screen from a `gh run watch` subprocess and no closing frame painted into the
// primary screen.
func TestProgramUsesOneAltScreenAcrossViews(t *testing.T) {
	logPath := stubGH(t)
	var out bytes.Buffer
	p := tea.NewProgram(
		tui.New(gh.New()),
		// Give the run list and detail fetches time to land before quitting.
		tea.WithInput(&stepReader{steps: []string{"\r", "q"}, delay: 300 * time.Millisecond}),
		tea.WithOutput(&out),
	)

	if _, err := p.Run(); err != nil {
		t.Fatalf("run program: %v", err)
	}

	got := out.String()
	if n := strings.Count(got, "\x1b[?1049h"); n != 1 {
		t.Fatalf("entered the alternate screen %d times, want 1; output: %q", n, got)
	}
	if n := strings.Count(got, "\x1b[?1049l"); n != 1 {
		t.Fatalf("left the alternate screen %d times, want 1; output: %q", n, got)
	}

	if after := got[strings.LastIndex(got, "\x1b[?1049l"):]; strings.Contains(after, "gh-watch") {
		t.Fatalf("TUI content was painted after leaving the alternate screen: %q", after)
	}

	invocations, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatalf("read gh invocation log: %v", err)
	}
	if !strings.Contains(string(invocations), "run view") {
		t.Fatalf("watch view never fetched run detail; gh calls: %s", invocations)
	}
	if strings.Contains(string(invocations), "run watch") {
		t.Fatalf("watch handoff must not launch a second TUI; gh calls: %s", invocations)
	}
}

// stepReader feeds one key at a time so the program has time to process the
// run list and switch into the watch view before it receives the quit key.
type stepReader struct {
	steps []string
	idx   int
	delay time.Duration
}

func (r *stepReader) Read(p []byte) (int, error) {
	if r.idx >= len(r.steps) {
		return 0, io.EOF
	}
	time.Sleep(r.delay)
	n := copy(p, r.steps[r.idx])
	r.idx++
	return n, nil
}

// stubGH installs a fake gh that serves a run list and run detail, and returns
// the path of a file logging every invocation.
func stubGH(t *testing.T) string {
	t.Helper()

	dir := t.TempDir()
	logPath := filepath.Join(dir, "gh.log")
	name := "gh"
	script := "#!/bin/sh\nprintf '%s\\n' \"$*\" >> \"$GH_STUB_LOG\"\n" +
		"case \"$1 $2\" in\n" +
		"  \"run list\") cat <<'JSON'\n" + stubRunList + "\nJSON\n" +
		"    ;;\n" +
		"  \"run view\") cat <<'JSON'\n" + stubRunDetail + "\nJSON\n" +
		"    ;;\n" +
		"  *) echo '[]' ;;\n" +
		"esac\n"
	if runtime.GOOS == "windows" {
		name += ".bat"
		runListPath := filepath.Join(dir, "run-list.json")
		runDetailPath := filepath.Join(dir, "run-detail.json")
		if err := os.WriteFile(runListPath, []byte(stubRunList), 0o644); err != nil {
			t.Fatalf("write run list fixture: %v", err)
		}
		if err := os.WriteFile(runDetailPath, []byte(stubRunDetail), 0o644); err != nil {
			t.Fatalf("write run detail fixture: %v", err)
		}
		script = "@echo off\r\n" +
			"echo %*>> \"%GH_STUB_LOG%\"\r\n" +
			"if \"%1 %2\"==\"run list\" (\r\n" +
			"  type \"" + runListPath + "\"\r\n" +
			"  exit /b 0\r\n" +
			")\r\n" +
			"if \"%1 %2\"==\"run view\" (\r\n" +
			"  type \"" + runDetailPath + "\"\r\n" +
			"  exit /b 0\r\n" +
			")\r\n" +
			"echo []\r\n"
	}
	if err := os.WriteFile(filepath.Join(dir, name), []byte(script), 0o755); err != nil {
		t.Fatalf("write fake gh: %v", err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("GH_STUB_LOG", logPath)
	return logPath
}
