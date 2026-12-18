package tui

import (
	"errors"
	"strings"
	"testing"

	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"
	"github.com/Theacebutler/gh-watch/internal/gh"
)

// Every frame must stay on the alternate screen so Bubble Tea restores the
// user's original screen when the program exits. A view without this flag on
// any path (most notably the empty quit view) makes the renderer leave the
// alternate screen early and paint a closing frame into the primary screen.
func TestViewAlwaysUsesAltScreen(t *testing.T) {
	tests := []struct {
		name  string
		model Model
	}{
		{
			name:  "initial load before first size event",
			model: Model{},
		},
		{
			name:  "loading runs",
			model: Model{width: 100, height: 24, loading: true},
		},
		{
			name:  "load error",
			model: Model{width: 100, height: 24, err: errors.New("boom")},
		},
		{
			name:  "no runs",
			model: Model{width: 100, height: 24},
		},
		{
			name:  "quit from the list",
			model: Model{width: 100, height: 24, quitting: true},
		},
		{
			name:  "quit while loading",
			model: Model{width: 100, height: 24, loading: true, quitting: true},
		},
		{
			name:  "quit with an error",
			model: Model{width: 100, height: 24, err: errors.New("boom"), quitting: true},
		},
		{
			name:  "quit after selecting a run",
			model: Model{width: 100, height: 24, selectedID: "1234", quitting: true},
		},
		{
			name: "watch view loading",
			model: Model{
				width: 100, height: 24, screen: screenWatch, selectedID: "1234",
			},
		},
		{
			name: "watch view with run detail",
			model: Model{
				width: 100, height: 24, screen: screenWatch, selectedID: "1234",
				watchDetail: &gh.RunDetail{DatabaseID: 1234, Status: "in_progress"},
			},
		},
		{
			name: "watch view with error",
			model: Model{
				width: 100, height: 24, screen: screenWatch, selectedID: "1234",
				watchErr: errors.New("boom"),
			},
		},
		{
			name: "quit from the watch view",
			model: Model{
				width: 100, height: 24, screen: screenWatch, selectedID: "1234", quitting: true,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v := tt.model.View()
			if !v.AltScreen {
				t.Fatal("view did not request the alternate screen")
			}
		})
	}
}

func TestQuitViewIsBlank(t *testing.T) {
	for _, m := range []Model{
		{width: 100, height: 24, quitting: true},
		{width: 100, height: 24, screen: screenWatch, selectedID: "1234", quitting: true},
	} {
		v := m.View()
		if v.Content != "" {
			t.Fatalf("quit view should be blank, got %q", v.Content)
		}
	}
}

func TestEnterSwitchesToWatchWithoutQuitting(t *testing.T) {
	m := New(nil)
	m.list.SetItems([]list.Item{runItem{run: gh.Run{DatabaseID: 1234}}})

	updated, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	got, ok := updated.(Model)
	if !ok {
		t.Fatalf("unexpected model type %T", updated)
	}
	if got.screen != screenWatch {
		t.Fatalf("screen = %v, want watch", got.screen)
	}
	if got.selectedID != "1234" {
		t.Fatalf("selected id = %q, want 1234", got.selectedID)
	}
	if got.quitting {
		t.Fatal("selecting a run must not quit the program")
	}
	if cmd == nil {
		t.Fatal("selecting a run should start fetching its detail")
	}
	if !got.View().AltScreen {
		t.Fatal("watch view must stay on the alternate screen")
	}
}

func TestWatchViewShowsRunJobsAndSteps(t *testing.T) {
	m := New(nil)
	m.width = 100
	m.height = 24
	m.layout()
	m.screen = screenWatch
	m.selectedID = "1234"
	detail := gh.RunDetail{
		DatabaseID:   1234,
		DisplayTitle: "Build and test",
		WorkflowName: "CI",
		HeadBranch:   "main",
		Status:       "in_progress",
		URL:          "https://example.com/runs/1234",
		Jobs: []gh.Job{{
			Name:   "build",
			Status: "in_progress",
			Steps: []gh.Step{
				{Name: "Checkout", Status: "completed", Conclusion: "success"},
				{Name: "Test", Status: "in_progress"},
			},
		}},
	}
	m.watchDetail = &detail
	m.setWatchContent()

	content := m.View().Content
	for _, want := range []string{"run 1234", "Workflow:", "CI", "Status:", "in_progress", "Jobs", "build", "Checkout", "Test"} {
		if !strings.Contains(content, want) {
			t.Errorf("watch view missing %q; content: %q", want, content)
		}
	}
}

func TestWatchPolling(t *testing.T) {
	m := New(nil)
	m.screen = screenWatch
	m.selectedID = "1234"

	_, cmd := m.Update(runDetailLoadedMsg{detail: gh.RunDetail{Status: "in_progress"}})
	if cmd == nil {
		t.Fatal("an in-progress run should schedule another poll")
	}

	_, cmd = m.Update(runDetailLoadedMsg{detail: gh.RunDetail{Status: "completed", Conclusion: "success"}})
	if cmd != nil {
		t.Fatal("a completed run should stop polling")
	}
}

func TestWatchErrorStopsPollingUntilRetry(t *testing.T) {
	m := New(nil)
	m.screen = screenWatch
	m.selectedID = "1234"

	updated, cmd := m.Update(runDetailLoadedMsg{err: errors.New("boom")})
	got := updated.(Model)
	if cmd != nil {
		t.Fatal("a failed detail fetch should not schedule another poll")
	}
	if got.watchErr == nil {
		t.Fatal("watch error should be recorded")
	}
	if !strings.Contains(got.View().Content, "boom") {
		t.Fatal("watch error should be visible")
	}

	_, cmd = got.Update(tea.KeyPressMsg{Code: 'r', Text: "r"})
	if cmd == nil {
		t.Fatal("r should retry the detail fetch")
	}
}

func TestEscapeReturnsFromWatchToRuns(t *testing.T) {
	m := New(nil)
	m.screen = screenWatch
	m.selectedID = "1234"

	updated, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	got := updated.(Model)
	if got.screen != screenList {
		t.Fatalf("screen = %v, want list", got.screen)
	}
	if cmd != nil {
		t.Fatal("returning to the list should not quit")
	}

	// A pending tick from the watch view must not start polling again.
	_, cmd = got.Update(watchTickMsg{})
	if cmd != nil {
		t.Fatal("stale tick after leaving the watch view should be ignored")
	}
}

func TestQuitFromWatchIsBlankAndOnAltScreen(t *testing.T) {
	m := New(nil)
	m.screen = screenWatch
	m.selectedID = "1234"

	updated, cmd := m.Update(tea.KeyPressMsg{Code: 'q', Text: "q"})
	got := updated.(Model)
	if !got.quitting || cmd == nil {
		t.Fatal("q from the watch view should quit")
	}
	v := got.View()
	if !v.AltScreen {
		t.Fatal("final view must keep the alternate screen until shutdown")
	}
	if v.Content != "" {
		t.Fatalf("final view should be blank, got %q", v.Content)
	}
}

func TestRunsLoadedPopulatesList(t *testing.T) {
	m := New(nil)
	updated, _ := m.Update(runsLoadedMsg{runs: []gh.Run{
		{DatabaseID: 1234, DisplayTitle: "first"},
		{DatabaseID: 5678, DisplayTitle: "second"},
	}})
	got := updated.(Model)
	if got.loading || got.err != nil {
		t.Fatal("runs should be loaded without error")
	}
	if n := len(got.list.Items()); n != 2 {
		t.Fatalf("list length = %d, want 2", n)
	}
}
