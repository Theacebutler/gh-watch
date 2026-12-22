package main

import (
	"strings"
	"testing"

	"github.com/Theacebutler/gh-watch/internal/gh"
)

func TestParseArgs(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		want    gh.Target
		wantErr bool
	}{
		{name: "no args uses current repository", want: gh.Target{}},
		{name: "owner repo", args: []string{"actions/runner"}, want: gh.Target{Repo: "actions/runner"}},
		{name: "bare username", args: []string{"octocat"}, want: gh.Target{User: "octocat"}},
		{name: "actor flag", args: []string{"-u", "octocat"}, want: gh.Target{Actor: "octocat"}},
		{name: "actor long flag", args: []string{"--user=octocat"}, want: gh.Target{Actor: "octocat"}},
		{
			name: "repo with actor flag",
			args: []string{"--user", "octocat", "actions/runner"},
			want: gh.Target{Repo: "actions/runner", Actor: "octocat"},
		},
		{
			name: "run URL",
			args: []string{"https://github.com/actions/runner/actions/runs/12345"},
			want: gh.Target{Repo: "actions/runner", RunID: "12345"},
		},
		{name: "too many args", args: []string{"actions/runner", "extra"}, wantErr: true},
		{name: "unknown flag", args: []string{"--bogus"}, wantErr: true},
		{name: "missing actor login", args: []string{"--user"}, wantErr: true},
		{name: "invalid target", args: []string{"bad_name"}, wantErr: true},
		{name: "invalid actor login", args: []string{"--user", "bad_name"}, wantErr: true},
		{
			name:    "actor with run URL",
			args:    []string{"-u", "octocat", "https://github.com/actions/runner/actions/runs/1"},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseArgs(tt.args)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("parseArgs(%v) = %+v, want an error", tt.args, got)
				}
				if !strings.Contains(err.Error(), "usage:") {
					t.Fatalf("error %q should include usage", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("parseArgs(%v): %v", tt.args, err)
			}
			if got != tt.want {
				t.Fatalf("parseArgs(%v) = %+v, want %+v", tt.args, got, tt.want)
			}
		})
	}
}
