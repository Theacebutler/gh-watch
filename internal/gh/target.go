package gh

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"
)

// Target identifies what should be listed or watched. An empty Repo means the
// current git repository. User aggregates runs across every repo owned by a
// user or organization; Actor filters runs by who triggered them.
type Target struct {
	Repo  string
	RunID string
	User  string
	Actor string
}

var (
	ownerRepoRE = regexp.MustCompile(`^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$`)
	loginRE     = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9-]{0,38}$`)
	scpRepoRE   = regexp.MustCompile(`^(?:[^@]+@)?[^:/]+:([^/]+)/([^/]+)/?$`)
)

// ParseTarget accepts owner/repo, a repository URL, a run URL, a bare username
// (all of that user's repos), or @actor / user:actor (actor filter).
func ParseTarget(input string) (Target, error) {
	s := strings.TrimSpace(input)
	if s == "" {
		return Target{}, invalidTarget(input)
	}

	if after, ok := strings.CutPrefix(s, "user:"); ok {
		return actorTarget(after, input)
	}
	if after, ok := strings.CutPrefix(s, "@"); ok {
		return actorTarget(after, input)
	}

	if strings.HasPrefix(s, "github.com/") || strings.HasPrefix(s, "www.github.com/") {
		s = "https://" + s
	}

	if strings.Contains(s, "://") {
		return parseURLTarget(s)
	}
	if strings.Contains(s, ":") {
		if m := scpRepoRE.FindStringSubmatch(s); m != nil {
			return repoTarget(m[1], m[2], input)
		}
		return Target{}, invalidTarget(input)
	}
	if ownerRepoRE.MatchString(s) {
		parts := strings.Split(s, "/")
		return repoTarget(parts[0], parts[1], input)
	}
	if loginRE.MatchString(s) {
		return Target{User: s}, nil
	}
	return Target{}, invalidTarget(input)
}

// ValidateLogin checks a username or org/login used for --user or @actor.
func ValidateLogin(s string) error {
	if !loginRE.MatchString(strings.TrimSpace(s)) {
		return fmt.Errorf("invalid GitHub login %q", s)
	}
	return nil
}

func actorTarget(login, input string) (Target, error) {
	if err := ValidateLogin(login); err != nil {
		return Target{}, invalidTarget(input)
	}
	return Target{Actor: strings.TrimSpace(login)}, nil
}

func parseURLTarget(input string) (Target, error) {
	u, err := url.Parse(input)
	if err != nil || u.Hostname() == "" {
		return Target{}, invalidTarget(input)
	}

	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	for i := 0; i+2 < len(parts); i++ {
		if parts[i] == "actions" && parts[i+1] == "runs" {
			if !isRunID(parts[i+2]) {
				return Target{}, invalidTarget(input)
			}
			if i < 2 {
				return Target{}, invalidTarget(input)
			}
			t, err := repoTarget(parts[0], parts[1], input)
			if err != nil {
				return Target{}, err
			}
			t.RunID = parts[i+2]
			return t, nil
		}
	}
	if len(parts) != 2 {
		return Target{}, invalidTarget(input)
	}
	return repoTarget(parts[0], parts[1], input)
}

func repoTarget(owner, repo, input string) (Target, error) {
	repo = strings.TrimSuffix(repo, ".git")
	value := owner + "/" + repo
	if !ownerRepoRE.MatchString(value) {
		return Target{}, invalidTarget(input)
	}
	return Target{Repo: value}, nil
}

func isRunID(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func invalidTarget(input string) error {
	return fmt.Errorf("invalid target %q: expected owner/repo, a repo or run URL, a username, or @actor", input)
}
