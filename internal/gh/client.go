package gh

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"sort"
	"strings"
	"time"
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

type repoRef struct {
	NameWithOwner string `json:"nameWithOwner"`
}

const (
	userRepoLimit       = 30
	minRunsPerUserRepo  = 5
	userRunsLimitFactor = 5
)

type Client struct {
	bin   string
	repo  string
	actor string
}

func New() *Client { return &Client{bin: "gh"} }

// ForRepo returns a client that targets a specific owner/repo. An empty repo
// keeps the current git repository behavior.
func (c *Client) ForRepo(repo string) *Client {
	if c == nil {
		return nil
	}
	clone := *c
	clone.repo = strings.TrimSpace(repo)
	return &clone
}

// ForTarget applies repository and actor filters from a parsed target.
func (c *Client) ForTarget(t Target) *Client {
	if c == nil {
		return nil
	}
	clone := *c
	clone.repo = t.Repo
	clone.actor = t.Actor
	return &clone
}

func (c *Client) Repo() string {
	if c == nil {
		return ""
	}
	return c.repo
}

func (c *Client) Actor() string {
	if c == nil {
		return ""
	}
	return c.actor
}

func (c *Client) gh(args ...string) ([]byte, error) {
	cmd := exec.Command(c.bin, args...)
	var out bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		label := "gh"
		if len(args) > 1 {
			label += " " + args[0] + " " + args[1]
		}
		return nil, fmt.Errorf("%s: %s", label, msg)
	}
	return out.Bytes(), nil
}

func EnsureGH() error {
	if _, err := exec.LookPath("gh"); err != nil {
		return errors.New("Error: 'gh' CLI is not installed or not in PATH")
	}
	return nil
}

func (c *Client) ListRuns(limit int) ([]Run, error) {
	fields := "attempt,conclusion,createdAt,databaseId,displayTitle,event,headBranch,headSha,name,number,startedAt,status,updatedAt,url,workflowDatabaseId,workflowName"
	args := []string{"run", "list", "--json", fields, "--limit", fmt.Sprint(limit)}
	if c.repo != "" {
		args = append(args, "--repo", c.repo)
	}
	if c.actor != "" {
		args = append(args, "--user", c.actor)
	}
	out, err := c.gh(args...)
	if err != nil {
		return nil, err
	}

	var runs []Run
	if err := json.Unmarshal(out, &runs); err != nil {
		return nil, fmt.Errorf("parse run list: %w", err)
	}
	return runs, nil
}

// ListUserRuns aggregates recent runs from every repository owned by a user
// or organization. It bounds the work: at most 30 repos and roughly limit/5
// runs per repo, then merges and sorts by creation time.
func (c *Client) ListUserRuns(user string, limit int) ([]Run, error) {
	if err := ValidateLogin(user); err != nil {
		return nil, err
	}
	repoLimit := min(limit, userRepoLimit)
	repos, err := c.listRepos(user, repoLimit)
	if err != nil {
		return nil, err
	}

	perRepo := max(minRunsPerUserRepo, limit/userRunsLimitFactor)
	var runs []Run
	var firstErr error
	seen := make(map[string]bool)
	for _, repo := range repos {
		if repo.NameWithOwner == "" || seen[repo.NameWithOwner] {
			continue
		}
		seen[repo.NameWithOwner] = true

		found, err := c.ForRepo(repo.NameWithOwner).ListRuns(perRepo)
		if err != nil {
			if firstErr == nil {
				firstErr = err
			}
			continue
		}
		runs = append(runs, found...)
	}
	if len(runs) == 0 && firstErr != nil {
		return nil, firstErr
	}

	sort.SliceStable(runs, func(i, j int) bool {
		return runCreated(runs[i]).After(runCreated(runs[j]))
	})
	if len(runs) > limit {
		runs = runs[:limit]
	}
	return runs, nil
}

func (c *Client) listRepos(owner string, limit int) ([]repoRef, error) {
	fields := "nameWithOwner"
	out, err := c.gh("repo", "list", owner, "--json", fields, "--limit", fmt.Sprint(limit))
	if err != nil {
		return nil, err
	}
	var repos []repoRef
	if err := json.Unmarshal(out, &repos); err != nil {
		return nil, fmt.Errorf("parse repo list: %w", err)
	}
	return repos, nil
}

func runCreated(r Run) time.Time {
	t, err := time.Parse(time.RFC3339, r.CreatedAt)
	if err != nil {
		return time.Time{}
	}
	return t
}

// ViewRun fetches a snapshot of a run including its jobs and steps. The TUI
// polls this while watching a run so the live progress stays inside our own
// alternate screen instead of handing off to `gh run watch`, which opens a
// second screen and writes a summary to the primary screen on exit.
func (c *Client) ViewRun(id string) (RunDetail, error) {
	fields := "attempt,conclusion,createdAt,databaseId,displayTitle,event,headBranch,jobs,name,number,startedAt,status,updatedAt,url,workflowDatabaseId,workflowName"
	args := []string{"run", "view", id, "--json", fields}
	if c.repo != "" {
		args = append(args, "--repo", c.repo)
	}
	out, err := c.gh(args...)
	if err != nil {
		return RunDetail{}, err
	}

	var detail RunDetail
	if err := json.Unmarshal(out, &detail); err != nil {
		return RunDetail{}, fmt.Errorf("parse run detail: %w", err)
	}
	return detail, nil
}
