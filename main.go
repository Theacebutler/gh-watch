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
	finalModel, err := p.Run()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	// p.Run() has fully shut down the renderer by the time it returns: the
	// alternate screen is gone and the user's original screen is restored.
	// Handing off to `gh run watch` here means its streaming logs are written
	// to the primary screen and survive after this process exits.
	if fm, ok := finalModel.(tui.Model); ok {
		if id := fm.SelectedRunID(); id != "" {
			if err := client.WatchRun(id); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
		}
	}
}
