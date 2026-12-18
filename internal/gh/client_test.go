package gh

import (
	"os"
	"path/filepath"
	"runtime"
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
