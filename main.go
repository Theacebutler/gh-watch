package main

import (
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"
	"github.com/Theacebutler/gh-watch/internal/gh"
	"github.com/Theacebutler/gh-watch/internal/tui"
)

func main() {
	if err := gh.EnsureGH(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	client := gh.New()
	m := tui.New(client)
	p := tea.NewProgram(m)
	if _, err := p.Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	// Both the run list and the live progress of a running job are views of
	// this single program, so they share one alternate screen. By the time
	// Run returns, Bubble Tea has discarded the alternate screen and restored
	// the user's original terminal: no frames, styles, or summaries remain.
}
