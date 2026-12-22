package main

import (
	"fmt"
	"os"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/Theacebutler/gh-watch/internal/gh"
	"github.com/Theacebutler/gh-watch/internal/tui"
)

const usage = "usage: gh-watch [-u|--user LOGIN] [owner/repo | username | repository URL | run URL]"

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string) error {
	target, err := parseArgs(args)
	if err != nil {
		return err
	}
	if err := gh.EnsureGH(); err != nil {
		return err
	}

	client := gh.New().ForTarget(target)
	m := tui.NewForTarget(client, target)
	p := tea.NewProgram(m)
	if _, err := p.Run(); err != nil {
		return err
	}

	// Both the run list and the live progress of a running job are views of
	// this single program, so they share one alternate screen. By the time
	// Run returns, Bubble Tea has discarded the alternate screen and restored
	// the user's original terminal: no frames, styles, or summaries remain.
	return nil
}

func parseArgs(args []string) (gh.Target, error) {
	actor := ""
	var positional []string
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "-u" || arg == "--user":
			if i+1 >= len(args) {
				return gh.Target{}, fmt.Errorf("missing login after %s; %s", arg, usage)
			}
			i++
			actor = args[i]
		case strings.HasPrefix(arg, "--user="):
			actor = strings.TrimPrefix(arg, "--user=")
		case strings.HasPrefix(arg, "-") && arg != "-":
			return gh.Target{}, fmt.Errorf("unknown flag %q; %s", arg, usage)
		default:
			positional = append(positional, arg)
		}
	}
	if len(positional) > 1 {
		return gh.Target{}, fmt.Errorf("expected at most one argument; %s", usage)
	}

	target := gh.Target{}
	if len(positional) == 1 {
		parsed, err := gh.ParseTarget(positional[0])
		if err != nil {
			return gh.Target{}, fmt.Errorf("%w; %s", err, usage)
		}
		target = parsed
	}
	if actor != "" {
		if target.RunID != "" {
			return gh.Target{}, fmt.Errorf("--user filters run lists, not a direct run URL; %s", usage)
		}
		if err := gh.ValidateLogin(actor); err != nil {
			return gh.Target{}, fmt.Errorf("%w; %s", err, usage)
		}
		target.Actor = actor
	}
	if target.Actor != "" && target.RunID != "" {
		return gh.Target{}, fmt.Errorf("--user filters run lists, not a direct run URL; %s", usage)
	}
	return target, nil
}
