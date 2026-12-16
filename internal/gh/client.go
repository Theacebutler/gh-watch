package gh

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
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

func (c *Client) WatchRun(id string) error {
	cmd := exec.Command(c.bin, "run", "watch", id)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}
