package main

import (
	"fmt"
	"os"

	"github.com/theacebutler/gh-watch-runs/internal/gh"
	"github.com/theacebutler/gh-watch-runs/internal/tui"
	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	if err := gh.EnsureGH(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	client := gh.New()
	m := tui.New(client)
	p := tea.NewProgram(m, tea.WithAltScreen())
	finalModel, err := p.Run()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	if fm, ok := finalModel.(tui.Model); ok {
		if id := fm.SelectedRunID(); id != "" {
			if err := client.WatchRun(id); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
		}
	}
}
