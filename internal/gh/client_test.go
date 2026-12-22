package gh

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestViewRunParsesJobsAndSteps(t *testing.T) {
	dir := t.TempDir()
	name := "gh"
	body := "#!/bin/sh\ncat <<'JSON'\n" +
		`{"databaseId":1234,"displayTitle":"Build","workflowName":"CI","status":"in_progress","conclusion":"","jobs":[{"databaseId":1,"name":"build","status":"in_progress","conclusion":"","steps":[{"name":"Checkout","status":"completed","conclusion":"success","number":1}]}]}` + "\nJSON\n"
	if runtime.GOOS == "windows" {
		name += ".bat"
		detailPath := filepath.Join(dir, "run-detail.json")
		detail := `{"databaseId":1234,"displayTitle":"Build","workflowName":"CI","status":"in_progress","conclusion":"","jobs":[{"databaseId":1,"name":"build","status":"in_progress","conclusion":"","steps":[{"name":"Checkout","status":"completed","conclusion":"success","number":1}]}]}`
		if err := os.WriteFile(detailPath, []byte(detail), 0o644); err != nil {
			t.Fatalf("write run detail fixture: %v", err)
		}
		body = "@echo off\r\n" +
			"type \"" + detailPath + "\"\r\n"
	}
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(body), 0o755); err != nil {
		t.Fatalf("write fake gh: %v", err)
	}

	c := &Client{bin: path}
	detail, err := c.ViewRun("1234")
	if err != nil {
		t.Fatalf("ViewRun: %v", err)
	}
	if detail.DatabaseID != 1234 || detail.Status != "in_progress" {
		t.Fatalf("unexpected run detail: %+v", detail)
	}
	if len(detail.Jobs) != 1 || detail.Jobs[0].Name != "build" {
		t.Fatalf("unexpected jobs: %+v", detail.Jobs)
	}
	if len(detail.Jobs[0].Steps) != 1 || detail.Jobs[0].Steps[0].Name != "Checkout" {
		t.Fatalf("unexpected steps: %+v", detail.Jobs[0].Steps)
	}
}

func TestForRepoDoesNotMutateOriginal(t *testing.T) {
	original := &Client{bin: "gh"}
	scoped := original.ForRepo("actions/runner")
	if original.Repo() != "" {
		t.Fatalf("original repo = %q, want empty", original.Repo())
	}
	if scoped.Repo() != "actions/runner" {
		t.Fatalf("scoped repo = %q, want actions/runner", scoped.Repo())
	}
	if scoped.bin != original.bin {
		t.Fatal("scoped client should keep the original gh binary")
	}
}

func TestListRunsPassesRepo(t *testing.T) {
	bin, logPath := stubGHLog(t, "[]")
	if _, err := (&Client{bin: bin}).ForRepo("actions/runner").ListRuns(5); err != nil {
		t.Fatalf("ListRuns: %v", err)
	}
	args := readGHLog(t, logPath)
	for _, want := range []string{"run list", "--limit 5", "--repo actions/runner"} {
		if !strings.Contains(args, want) {
			t.Fatalf("gh args %q missing %q", args, want)
		}
	}
}

func TestViewRunPassesRepo(t *testing.T) {
	bin, logPath := stubGHLog(t, "{}")
	if _, err := (&Client{bin: bin}).ForRepo("actions/runner").ViewRun("1234"); err != nil {
		t.Fatalf("ViewRun: %v", err)
	}
	args := readGHLog(t, logPath)
	for _, want := range []string{"run view 1234", "--repo actions/runner"} {
		if !strings.Contains(args, want) {
			t.Fatalf("gh args %q missing %q", args, want)
		}
	}
}

// stubGHLog writes a fake gh that records its arguments and returns an empty
// run list, so tests can assert that --repo is passed through.
func stubGHLog(t *testing.T, response string) (bin, logPath string) {
	t.Helper()
	dir := t.TempDir()
	logPath = filepath.Join(dir, "args.log")
	name := "gh"
	script := "#!/bin/sh\nprintf '%s\\n' \"$*\" > \"" + logPath + "\"\necho '" + response + "'\n"
	if runtime.GOOS == "windows" {
		name += ".bat"
		script = "@echo off\r\necho %* > \"" + logPath + "\"\r\necho " + response + "\r\n"
	}
	bin = filepath.Join(dir, name)
	if err := os.WriteFile(bin, []byte(script), 0o755); err != nil {
		t.Fatalf("write fake gh: %v", err)
	}
	return bin, logPath
}

func readGHLog(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read gh invocation log: %v", err)
	}
	return string(data)
}

func TestViewRunReportsGhError(t *testing.T) {
	dir := t.TempDir()
	name := "gh"
	body := "#!/bin/sh\necho 'no such run' >&2\nexit 1\n"
	if runtime.GOOS == "windows" {
		name += ".bat"
		body = "@echo off\necho no such run 1>&2\nexit /b 1\n"
	}
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(body), 0o755); err != nil {
		t.Fatalf("write fake gh: %v", err)
	}

	c := &Client{bin: path}
	if _, err := c.ViewRun("1234"); err == nil {
		t.Fatal("expected an error from gh")
	}
}
