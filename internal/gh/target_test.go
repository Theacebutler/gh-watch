package gh

import "testing"

func TestParseTarget(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    Target
		wantErr bool
	}{
		{name: "owner/repo", input: "actions/runner", want: Target{Repo: "actions/runner"}},
		{name: "bare username", input: "octocat", want: Target{User: "octocat"}},
		{name: "at actor", input: "@octocat", want: Target{Actor: "octocat"}},
		{name: "user prefix actor", input: "user:octocat", want: Target{Actor: "octocat"}},
		{name: "trim spaces", input: "  actions/runner  ", want: Target{Repo: "actions/runner"}},
		{name: "https repo", input: "https://github.com/actions/runner", want: Target{Repo: "actions/runner"}},
		{name: "https repo trailing slash", input: "https://github.com/actions/runner/", want: Target{Repo: "actions/runner"}},
		{name: "https repo dot git", input: "https://github.com/actions/runner.git", want: Target{Repo: "actions/runner"}},
		{name: "scheme-less repo", input: "github.com/actions/runner", want: Target{Repo: "actions/runner"}},
		{name: "ssh repo", input: "git@github.com:actions/runner.git", want: Target{Repo: "actions/runner"}},
		{
			name:  "run URL",
			input: "https://github.com/actions/runner/actions/runs/12345",
			want:  Target{Repo: "actions/runner", RunID: "12345"},
		},
		{
			name:  "run URL with job and query",
			input: "https://github.com/actions/runner/actions/runs/12345/job/678?watch=true",
			want:  Target{Repo: "actions/runner", RunID: "12345"},
		},
		{
			name:  "run URL trailing slash",
			input: "https://github.com/actions/runner/actions/runs/12345/",
			want:  Target{Repo: "actions/runner", RunID: "12345"},
		},
		{name: "empty", input: "", wantErr: true},
		{name: "invalid login", input: "bad_name", wantErr: true},
		{name: "empty actor", input: "@", wantErr: true},
		{name: "too many parts", input: "actions/runner/extra", wantErr: true},
		{name: "repo URL without repo", input: "https://github.com/actions", wantErr: true},
		{name: "run URL without id", input: "https://github.com/actions/runner/actions/runs", wantErr: true},
		{name: "run URL with bad id", input: "https://github.com/actions/runner/actions/runs/latest", wantErr: true},
		{name: "not a repository", input: "run 1234", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseTarget(tt.input)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("ParseTarget(%q) = %+v, want an error", tt.input, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("ParseTarget(%q): %v", tt.input, err)
			}
			if got != tt.want {
				t.Fatalf("ParseTarget(%q) = %+v, want %+v", tt.input, got, tt.want)
			}
		})
	}
}
