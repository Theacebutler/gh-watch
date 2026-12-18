package tui

import (
	"fmt"
	"strings"
	"time"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/list"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/Theacebutler/gh-watch/internal/gh"
)

const watchInterval = 3 * time.Second

type runItem struct {
	run gh.Run
}

func (i runItem) Title() string {
	status := strings.ToLower(i.run.Status)
	conclusion := strings.ToLower(i.run.Conclusion)
	marker := statusStyle(status, conclusion).Render(statusIcon(status, conclusion))
	title := displayTitle(i.run.DisplayTitle, i.run.WorkflowName)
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

type runDetailLoadedMsg struct {
	detail gh.RunDetail
	err    error
}

type watchTickMsg time.Time

type screenState int

const (
	screenList screenState = iota
	screenWatch
)

type Model struct {
	client  *gh.Client
	list    list.Model
	runs    []gh.Run
	loading bool
	err     error
	width   int
	height  int

	screen      screenState
	selectedID  string
	watchDetail *gh.RunDetail
	watchErr    error
	viewport    viewport.Model

	quitting bool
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
		client:   client,
		list:     l,
		loading:  true,
		viewport: viewport.New(),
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

func loadRunDetailCmd(client *gh.Client, id string) tea.Cmd {
	return func() tea.Msg {
		detail, err := client.ViewRun(id)
		return runDetailLoadedMsg{detail: detail, err: err}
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

	case runDetailLoadedMsg:
		if m.screen != screenWatch {
			return m, nil
		}
		m.watchErr = msg.err
		if msg.err == nil {
			detail := msg.detail
			m.watchDetail = &detail
			m.setWatchContent()
		}
		if m.watchErr == nil && m.watchDetail != nil && m.watchDetail.Status != "completed" {
			return m, tea.Tick(watchInterval, func(t time.Time) tea.Msg {
				return watchTickMsg(t)
			})
		}
		return m, nil

	case watchTickMsg:
		if m.screen != screenWatch || m.watchDetail == nil || m.watchDetail.Status == "completed" {
			return m, nil
		}
		return m, loadRunDetailCmd(m.client, m.selectedID)

	case tea.KeyPressMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			m.quitting = true
			return m, tea.Quit
		case "r":
			if m.screen == screenWatch {
				return m, loadRunDetailCmd(m.client, m.selectedID)
			}
			m.loading = true
			m.err = nil
			return m, loadRunsCmd(m.client)
		case "esc":
			if m.screen == screenWatch {
				m.screen = screenList
				m.watchDetail = nil
				m.watchErr = nil
				return m, nil
			}
		case "enter":
			if m.screen == screenList {
				if it, ok := m.list.SelectedItem().(runItem); ok {
					m.screen = screenWatch
					m.selectedID = fmt.Sprint(it.run.DatabaseID)
					m.watchDetail = nil
					m.watchErr = nil
					m.viewport.GotoTop()
					return m, loadRunDetailCmd(m.client, m.selectedID)
				}
			}
		}
	}

	if m.screen == screenWatch {
		var cmd tea.Cmd
		m.viewport, cmd = m.viewport.Update(msg)
		return m, cmd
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

	m.viewport.SetWidth(max(20, m.width-4))
	m.viewport.SetHeight(max(5, m.height-8))
}

func (m *Model) setWatchContent() {
	if m.watchDetail == nil {
		m.viewport.SetContent("")
		return
	}
	m.viewport.SetContent(renderRunDetail(*m.watchDetail))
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
	case m.quitting:
		// Blank frame, but still on the alternate screen so teardown happens
		// when Bubble Tea shuts down rather than during this final render.
		content = ""
	case m.screen == screenWatch:
		content = m.watchView()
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

func (m Model) watchView() string {
	header := headerStyle.Render("gh-watch • run " + m.selectedID)
	var body string
	switch {
	case m.watchErr != nil:
		body = errorStyle.Render(m.watchErr.Error()) + "\n\nPress r to retry, esc to go back, q to quit."
	case m.watchDetail == nil:
		body = "Loading run status..."
	default:
		body = m.viewport.View()
	}
	help := faintStyle.Render("r: refresh • esc: back to runs • ↑/↓: scroll • q: quit")
	return appStyle.Render(lipgloss.JoinVertical(lipgloss.Left, header, "", body, "", help))
}

func renderRunDetail(d gh.RunDetail) string {
	status := strings.ToLower(d.Status)
	conclusion := strings.ToLower(d.Conclusion)
	lines := []string{
		label("Workflow:") + " " + valueOrDash(d.WorkflowName),
		label("Title:") + " " + displayTitle(d.DisplayTitle, d.WorkflowName),
		label("Status:") + " " + statusStyle(status, conclusion).Render(statusIcon(status, conclusion)+" "+valueOrDash(d.Status)),
		label("Conclusion:") + " " + valueOrDash(d.Conclusion),
		label("Branch:") + " " + valueOrDash(d.HeadBranch),
		label("Event:") + " " + valueOrDash(d.Event),
		label("Started:") + " " + formatTime(d.StartedAt),
		label("Updated:") + " " + formatTime(d.UpdatedAt),
		label("ID:") + " " + fmt.Sprint(d.DatabaseID),
		label("URL:") + " " + valueOrDash(d.URL),
		"",
		titleStyle.Render("Jobs"),
	}

	if len(d.Jobs) == 0 {
		lines = append(lines, faintStyle.Render("No jobs reported yet."))
	}
	for _, j := range d.Jobs {
		js, jc := strings.ToLower(j.Status), strings.ToLower(j.Conclusion)
		lines = append(lines, statusStyle(js, jc).Render(statusIcon(js, jc))+" "+valueOrDash(j.Name)+"  "+faintStyle.Render(valueOrDash(j.Status)+"/"+valueOrDash(j.Conclusion)))
		for _, s := range j.Steps {
			ss, sc := strings.ToLower(s.Status), strings.ToLower(s.Conclusion)
			lines = append(lines, "  "+statusStyle(ss, sc).Render(statusIcon(ss, sc))+" "+valueOrDash(s.Name)+"  "+faintStyle.Render(valueOrDash(s.Status)+"/"+valueOrDash(s.Conclusion)))
		}
	}
	return strings.Join(lines, "\n")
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
		label("Title:") + " " + displayTitle(r.DisplayTitle, r.WorkflowName),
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

func label(s string) string { return labelStyle.Render(s) }

func displayTitle(title, workflow string) string {
	if strings.TrimSpace(title) == "" {
		return valueOrDash(workflow)
	}
	return title
}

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
