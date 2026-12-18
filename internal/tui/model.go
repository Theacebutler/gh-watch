package tui

import (
	"fmt"
	"strings"
	"time"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/Theacebutler/gh-watch/internal/gh"
)

type runItem struct {
	run gh.Run
}

func (i runItem) Title() string {
	status := strings.ToLower(i.run.Status)
	conclusion := strings.ToLower(i.run.Conclusion)
	marker := statusStyle(status, conclusion).Render(statusIcon(status, conclusion))
	title := i.run.DisplayTitle
	if title == "" {
		title = i.run.WorkflowName
	}
	branch := faintStyle.Render(i.run.HeadBranch)
	return fmt.Sprintf("%s %s  %s", marker, title, branch)
}

func (i runItem) Description() string {
	conclusion := i.run.Conclusion
	if conclusion == "" {
		conclusion = "-"
	}
	when := formatTime(i.run.CreatedAt)
	return faintStyle.Render(fmt.Sprintf("%s • %s • %s • %s", i.run.WorkflowName, i.run.Event, conclusion, when))
}

func (i runItem) FilterValue() string {
	return strings.Join([]string{
		i.run.DisplayTitle,
		i.run.WorkflowName,
		i.run.HeadBranch,
		i.run.Status,
		i.run.Conclusion,
		i.run.Event,
		fmt.Sprint(i.run.DatabaseID),
	}, " ")
}

type runsLoadedMsg struct {
	runs []gh.Run
	err  error
}

type Model struct {
	client     *gh.Client
	list       list.Model
	runs       []gh.Run
	selectedID string
	loading    bool
	err        error
	width      int
	height     int
	quitting   bool
}

func New(client *gh.Client) Model {
	delegate := list.NewDefaultDelegate()
	delegate.Styles.SelectedTitle = delegate.Styles.SelectedTitle.Foreground(lipgloss.Color("212")).Bold(true)
	delegate.Styles.SelectedDesc = delegate.Styles.SelectedDesc.Foreground(lipgloss.Color("245"))
	l := list.New([]list.Item{}, delegate, 0, 0)
	l.Title = "GitHub Actions Runs"
	l.SetShowStatusBar(true)
	l.SetFilteringEnabled(true)
	l.SetShowHelp(true)
	l.AdditionalShortHelpKeys = func() []key.Binding {
		return []key.Binding{
			key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "watch")),
			key.NewBinding(key.WithKeys("r"), key.WithHelp("r", "refresh")),
			key.NewBinding(key.WithKeys("q"), key.WithHelp("q", "quit")),
		}
	}
	l.AdditionalFullHelpKeys = l.AdditionalShortHelpKeys

	return Model{
		client:  client,
		list:    l,
		loading: true,
	}
}

func (m Model) Init() tea.Cmd {
	return loadRunsCmd(m.client)
}

func loadRunsCmd(client *gh.Client) tea.Cmd {
	return func() tea.Msg {
		runs, err := client.ListRuns(50)
		return runsLoadedMsg{runs: runs, err: err}
	}
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.layout()
		return m, nil

	case runsLoadedMsg:
		m.loading = false
		m.err = msg.err
		if msg.err == nil {
			m.runs = msg.runs
			items := make([]list.Item, 0, len(msg.runs))
			for _, r := range msg.runs {
				items = append(items, runItem{run: r})
			}
			m.list.SetItems(items)
			if len(items) > 0 {
				m.list.Select(0)
			}
		}
		return m, nil

	case tea.KeyPressMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			m.quitting = true
			return m, tea.Quit
		case "r":
			m.loading = true
			m.err = nil
			return m, loadRunsCmd(m.client)
		case "enter":
			if it, ok := m.list.SelectedItem().(runItem); ok {
				m.selectedID = fmt.Sprint(it.run.DatabaseID)
				return m, tea.Quit
			}
		}
	}

	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

func (m *Model) layout() {
	if m.width <= 0 || m.height <= 0 {
		return
	}
	// List on left, detail on right
	listWidth := max(40, m.width*2/5)
	detailWidth := m.width - listWidth - 4
	if detailWidth < 30 {
		listWidth = m.width - 34
		detailWidth = 30
	}
	if listWidth < 30 {
		listWidth = m.width
		detailWidth = 0
	}
	h := m.height - 4
	if h < 10 {
		h = m.height
	}
	m.list.SetSize(listWidth, h)
	_ = detailWidth
}

// View renders every frame on the alternate screen. Bubble Tea keeps the
// program in that buffer until shutdown and restores the user's original
// screen and cursor position from the last rendered view. Every render path
// therefore has to request the alternate screen, including the empty view
// produced on quit: if the final view dropped the flag, the renderer would
// switch back to the primary screen and paint the closing frame there.
func (m Model) View() tea.View {
	var content string

	switch {
	case m.quitting && m.selectedID == "" && m.err == nil && !m.loading:
		// Blank frame, but still on the alternate screen so teardown happens
		// when Bubble Tea shuts down rather than during this final render.
		content = ""
	case m.width == 0:
		content = "Loading..."
	default:
		header := headerStyle.Render("gh-watch")
		switch {
		case m.loading:
			content = appStyle.Render(header + "\n\nLoading workflow runs...")
		case m.err != nil:
			content = appStyle.Render(header + "\n\n" + errorStyle.Render(m.err.Error()) + "\n\nPress r to retry, q to quit.")
		case len(m.runs) == 0:
			content = appStyle.Render(header + "\n\nNo workflow runs found in the current repository.\n\nPress r to refresh, q to quit.")
		default:
			listView := m.list.View()
			detail := m.detailView()
			if m.width < 90 {
				content = appStyle.Render(lipgloss.JoinVertical(lipgloss.Left, header, listView, "", detail))
			} else {
				left := boxStyle.Width(m.list.Width() + 2).Render(listView)
				right := boxStyle.Width(max(30, m.width-m.list.Width()-8)).Render(detail)
				body := lipgloss.JoinHorizontal(lipgloss.Top, left, right)
				help := faintStyle.Render("enter: watch run • r: refresh • /: filter • q: quit")
				content = appStyle.Render(lipgloss.JoinVertical(lipgloss.Left, header, body, help))
			}
		}
	}

	v := tea.NewView(content)
	v.AltScreen = true
	return v
}

func (m Model) detailView() string {
	it, ok := m.list.SelectedItem().(runItem)
	if !ok {
		return "No run selected."
	}
	r := it.run
	status := strings.ToLower(r.Status)
	conclusion := strings.ToLower(r.Conclusion)
	lines := []string{
		titleStyle.Render("Run details"),
		"",
		label("Title:") + " " + valueOrDash(r.DisplayTitle),
		label("Workflow:") + " " + valueOrDash(r.WorkflowName),
		label("Branch:") + " " + valueOrDash(r.HeadBranch),
		label("Status:") + " " + statusStyle(status, conclusion).Render(valueOrDash(r.Status)),
		label("Conclusion:") + " " + statusStyle(status, conclusion).Render(valueOrDash(r.Conclusion)),
		label("Event:") + " " + valueOrDash(r.Event),
		label("Created:") + " " + valueOrDash(formatTime(r.CreatedAt)),
		label("Updated:") + " " + valueOrDash(formatTime(r.UpdatedAt)),
		label("Attempt:") + " " + fmt.Sprint(r.Attempt),
		label("ID:") + " " + fmt.Sprint(r.DatabaseID),
		label("URL:") + " " + valueOrDash(r.URL),
	}
	return strings.Join(lines, "\n")
}

func (m Model) SelectedRunID() string { return m.selectedID }

func label(s string) string { return labelStyle.Render(s) }

func valueOrDash(s string) string {
	if strings.TrimSpace(s) == "" {
		return "-"
	}
	return s
}

func formatTime(s string) string {
	if s == "" {
		return "-"
	}
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return s
	}
	return t.Local().Format("Mon Jan 2 15:04:05 2006")
}
