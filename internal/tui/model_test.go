package tui

import (
	"errors"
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
			name:  "quit with no selection",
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
	m := Model{width: 100, height: 24, quitting: true}
	v := m.View()
	if v.Content != "" {
		t.Fatalf("quit view should be blank, got %q", v.Content)
	}
}

func TestUpdateQuitAndSelection(t *testing.T) {
	m := New(nil)

	updated, cmd := m.Update(tea.KeyPressMsg{Code: 'q', Text: "q"})
	got, ok := updated.(Model)
	if !ok {
		t.Fatalf("unexpected model type %T", updated)
	}
	if !got.quitting {
		t.Fatal("q should mark the model as quitting")
	}
	if cmd == nil {
		t.Fatal("q should return the quit command")
	}

	selected, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	got, ok = selected.(Model)
	if !ok {
		t.Fatalf("unexpected model type %T", selected)
	}
	if got.SelectedRunID() != "" {
		t.Fatal("enter with no selected run should not set an id")
	}
	if cmd != nil {
		t.Fatal("enter with no selected run should not quit")
	}
}

func TestUpdateSelectsRun(t *testing.T) {
	m := New(nil)
	m.list.SetItems([]list.Item{runItem{run: gh.Run{DatabaseID: 1234}}})

	updated, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	got, ok := updated.(Model)
	if !ok {
		t.Fatalf("unexpected model type %T", updated)
	}
	if got.SelectedRunID() != "1234" {
		t.Fatalf("selected run id = %q, want 1234", got.SelectedRunID())
	}
	if cmd == nil {
		t.Fatal("enter with a selected run should quit the TUI")
	}
}
