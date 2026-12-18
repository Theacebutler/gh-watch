package gh

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

type Run struct {
	DatabaseID       int64  `json:"databaseId"`
	DisplayTitle     string `json:"displayTitle"`
	HeadBranch       string `json:"headBranch"`
	Attempt          int    `json:"attempt"`
	Status           string `json:"status"`
	Conclusion       string `json:"conclusion"`
	Event            string `json:"event"`
	CreatedAt        string `json:"createdAt"`
	URL              string `json:"url"`
	HeadSHA          string `json:"headSha"`
	Number           int    `json:"number"`
	StartedAt        string `json:"startedAt"`
	UpdatedAt        string `json:"updatedAt"`
	WorkflowName     string `json:"workflowName"`
	WorkflowDatabase int64  `json:"workflowDatabaseId"`
	Name             string `json:"name"`
}

type Step struct {
	Name        string `json:"name"`
	Status      string `json:"status"`
	Conclusion  string `json:"conclusion"`
	Number      int    `json:"number"`
	StartedAt   string `json:"startedAt"`
	CompletedAt string `json:"completedAt"`
}

type Job struct {
	DatabaseID  int64  `json:"databaseId"`
	Name        string `json:"name"`
	Status      string `json:"status"`
	Conclusion  string `json:"conclusion"`
	StartedAt   string `json:"startedAt"`
	CompletedAt string `json:"completedAt"`
	URL         string `json:"url"`
	Steps       []Step `json:"steps"`
}

type RunDetail struct {
	DatabaseID   int64  `json:"databaseId"`
	DisplayTitle string `json:"displayTitle"`
	WorkflowName string `json:"workflowName"`
	Status       string `json:"status"`
	Conclusion   string `json:"conclusion"`
	HeadBranch   string `json:"headBranch"`
	Event        string `json:"event"`
	URL          string `json:"url"`
	CreatedAt    string `json:"createdAt"`
	StartedAt    string `json:"startedAt"`
	UpdatedAt    string `json:"updatedAt"`
	Attempt      int    `json:"attempt"`
	Jobs         []Job  `json:"jobs"`
}

type Client struct {
	bin string
}

func New() *Client { return &Client{bin: "gh"} }

func EnsureGH() error {
	if _, err := exec.LookPath("gh"); err != nil {
		return errors.New("Error: 'gh' CLI is not installed or not in PATH")
	}
	return nil
}

func (c *Client) ListRuns(limit int) ([]Run, error) {
	fields := "attempt,conclusion,createdAt,databaseId,displayTitle,event,headBranch,headSha,name,number,startedAt,status,updatedAt,url,workflowDatabaseId,workflowName"
	cmd := exec.Command(c.bin, "run", "list", "--json", fields, "--limit", fmt.Sprint(limit))
	var out bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return nil, fmt.Errorf("gh run list: %s", msg)
	}

	var runs []Run
	if err := json.Unmarshal(out.Bytes(), &runs); err != nil {
		return nil, fmt.Errorf("parse run list: %w", err)
	}
	return runs, nil
}

// ViewRun fetches a snapshot of a run including its jobs and steps. The TUI
// polls this while watching a run so the live progress stays inside our own
// alternate screen instead of handing off to `gh run watch`, which opens a
// second screen and writes a summary to the primary screen on exit.
func (c *Client) ViewRun(id string) (RunDetail, error) {
	fields := "attempt,conclusion,createdAt,databaseId,displayTitle,event,headBranch,jobs,name,number,startedAt,status,updatedAt,url,workflowDatabaseId,workflowName"
	cmd := exec.Command(c.bin, "run", "view", id, "--json", fields)
	var out bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return RunDetail{}, fmt.Errorf("gh run view: %s", msg)
	}

	var detail RunDetail
	if err := json.Unmarshal(out.Bytes(), &detail); err != nil {
		return RunDetail{}, fmt.Errorf("parse run detail: %w", err)
	}
	return detail, nil
}
