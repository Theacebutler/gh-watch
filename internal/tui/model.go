package tui

import (
	"fmt"
	"strings"
	"time"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/list"
	"charm.land/bubbles/v2/textinput"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/Theacebutler/gh-watch/internal/gh"
)

const watchInterval = 3 * time.Second

type runItem struct {
	run      gh.Run
	repo     string
	showRepo bool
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
	desc := fmt.Sprintf("%s • %s • %s • %s", i.run.WorkflowName, i.run.Event, conclusion, when)
	if i.showRepo && i.repo != "" {
		desc += " • " + i.repo
	}
	return faintStyle.Render(desc)
}

func (i runItem) FilterValue() string {
	return strings.Join([]string{
		i.run.DisplayTitle,
		i.run.WorkflowName,
		i.run.HeadBranch,
		i.run.Status,
		i.run.Conclusion,
		i.run.Event,
		i.repo,
		fmt.Sprint(i.run.DatabaseID),
	}, " ")
}

type runsLoadedMsg struct {
	seq  int
	runs []gh.Run
	err  error
}

type runDetailLoadedMsg struct {
	seq    int
	detail gh.RunDetail
	err    error
}

type watchTickMsg struct {
	seq int
	at  time.Time
}

type screenState int

const (
	screenList screenState = iota
	screenWatch
)

type Model struct {
	client      *gh.Client
	target      gh.Target
	watchTarget gh.Target
	list        list.Model
	runs        []gh.Run
	loading     bool
	err         error
	width       int
	height      int

	screen      screenState
	selectedID  string
	watchDetail *gh.RunDetail
	watchErr    error
	viewport    viewport.Model

	search        textinput.Model
	searchFocused bool
	searchErr     error
	runsSeq       int
	detailSeq     int

	quitting bool
}

func New(client *gh.Client) Model {
	return NewForTarget(client, gh.Target{})
}

// NewForTarget starts the program scoped to the target: a repo, a user's
// aggregated runs, an actor filter, or a direct run to watch.
func NewForTarget(client *gh.Client, target gh.Target) Model {
	delegate := list.NewDefaultDelegate()
	delegate.Styles.SelectedTitle = delegate.Styles.SelectedTitle.Foreground(lipgloss.Color("212")).Bold(true)
	delegate.Styles.SelectedDesc = delegate.Styles.SelectedDesc.Foreground(lipgloss.Color("245"))
	l := list.New([]list.Item{}, delegate, 0, 0)
	l.SetShowStatusBar(true)
	l.SetFilteringEnabled(true)
	l.SetShowHelp(true)
	l.AdditionalShortHelpKeys = func() []key.Binding {
		return []key.Binding{
			key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "watch")),
			key.NewBinding(key.WithKeys("r"), key.WithHelp("r", "refresh")),
			key.NewBinding(key.WithKeys("s"), key.WithHelp("s", "search")),
			key.NewBinding(key.WithKeys("q"), key.WithHelp("q", "quit")),
		}
	}
	l.AdditionalFullHelpKeys = l.AdditionalShortHelpKeys

	search := textinput.New()
	search.Prompt = ""
	search.Placeholder = "owner/repo, user, or @actor"
	search.SetValue(targetInput(target))

	m := Model{
		client:      withTarget(client, target),
		target:      target,
		watchTarget: target,
		list:        l,
		loading:     true,
		viewport:    viewport.New(),
		search:      search,
	}
	m.updateTitle()
	if target.RunID != "" {
		m.screen = screenWatch
		m.selectedID = target.RunID
		m.loading = false
	}
	return m
}

func withTarget(client *gh.Client, target gh.Target) *gh.Client {
	if client == nil {
		return nil
	}
	return client.ForTarget(target)
}

func (m Model) currentRepo() string {
	if m.target.Repo != "" {
		return m.target.Repo
	}
	if m.client == nil {
		return ""
	}
	return m.client.Repo()
}

func (m *Model) updateTitle() {
	title := "GitHub Actions Runs"
	switch {
	case m.target.Repo != "":
		title += " • " + m.target.Repo
	case m.target.User != "":
		title += " • user " + m.target.User
	case m.target.Actor != "":
		title += " • actor " + m.target.Actor
	}
	m.list.Title = title
}

func (m Model) Init() tea.Cmd {
	if m.screen == screenWatch && m.selectedID != "" {
		return loadRunDetailCmd(m.client, m.watchTarget, m.detailSeq, m.selectedID)
	}
	return loadRunsCmd(m.client, m.target, m.runsSeq)
}

func loadRunsCmd(client *gh.Client, target gh.Target, seq int) tea.Cmd {
	return func() tea.Msg {
		var runs []gh.Run
		var err error
		if target.User != "" {
			runs, err = client.ListUserRuns(target.User, 50)
		} else {
			runs, err = client.ListRuns(50)
		}
		return runsLoadedMsg{seq: seq, runs: runs, err: err}
	}
}

func loadRunDetailCmd(client *gh.Client, target gh.Target, seq int, id string) tea.Cmd {
	return func() tea.Msg {
		detail, err := client.ForTarget(target).ViewRun(id)
		return runDetailLoadedMsg{seq: seq, detail: detail, err: err}
	}
}

func (m *Model) refreshRuns() tea.Cmd {
	m.runsSeq++
	m.loading = true
	m.err = nil
	return loadRunsCmd(m.client, m.target, m.runsSeq)
}

func (m *Model) loadDetail(id string) tea.Cmd {
	m.detailSeq++
	m.selectedID = id
	m.watchDetail = nil
	m.watchErr = nil
	m.viewport.GotoTop()
	return loadRunDetailCmd(m.client, m.watchTarget, m.detailSeq, id)
}

func (m *Model) submitSearch() (Model, tea.Cmd) {
	value := strings.TrimSpace(m.search.Value())
	target := m.target
	var err error
	if value != "" {
		target, err = gh.ParseTarget(value)
		if err != nil {
			m.searchErr = err
			return *m, nil
		}
	}
	// Keep an actor filter set on the command line sticky across searches.
	if target.Actor == "" && m.target.Actor != "" {
		target.Actor = m.target.Actor
	}

	m.target = target
	m.watchTarget = target
	m.client = withTarget(m.client, target)
	m.search.SetValue(targetInput(target))
	m.updateTitle()
	m.searchErr = nil
	m.searchFocused = false
	m.search.Blur()

	if target.RunID != "" {
		m.screen = screenWatch
		cmd := m.loadDetail(target.RunID)
		return *m, cmd
	}

	m.screen = screenList
	m.watchDetail = nil
	m.watchErr = nil
	cmd := m.refreshRuns()
	return *m, cmd
}

func targetInput(t gh.Target) string {
	switch {
	case t.Repo != "":
		return t.Repo
	case t.User != "":
		return t.User
	case t.Actor != "":
		return "@" + t.Actor
	}
	return ""
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.layout()
		return m, nil

	case runsLoadedMsg:
		if msg.seq != m.runsSeq {
			return m, nil
		}
		m.loading = false
		m.err = msg.err
		if msg.err == nil {
			m.runs = msg.runs
			items := make([]list.Item, 0, len(msg.runs))
			for _, r := range msg.runs {
				items = append(items, runItem{
					run:      r,
					repo:     runRepo(r),
					showRepo: m.target.User != "",
				})
			}
			m.list.SetItems(items)
			if len(items) > 0 {
				m.list.Select(0)
			}
		}
		return m, nil

	case runDetailLoadedMsg:
		if msg.seq != m.detailSeq || m.screen != screenWatch {
			return m, nil
		}
		m.watchErr = msg.err
		if msg.err == nil {
			detail := msg.detail
			m.watchDetail = &detail
			m.setWatchContent()
		}
		if m.watchErr == nil && m.watchDetail != nil && m.watchDetail.Status != "completed" {
			seq := m.detailSeq
			return m, tea.Tick(watchInterval, func(t time.Time) tea.Msg {
				return watchTickMsg{seq: seq, at: t}
			})
		}
		return m, nil

	case watchTickMsg:
		if msg.seq != m.detailSeq || m.screen != screenWatch || m.watchDetail == nil || m.watchDetail.Status == "completed" {
			return m, nil
		}
		return m, m.loadDetail(m.selectedID)

	case tea.KeyPressMsg:
		if msg.String() == "ctrl+c" {
			m.quitting = true
			return m, tea.Quit
		}
		if m.searchFocused {
			switch msg.String() {
			case "esc":
				m.searchFocused = false
				m.search.Blur()
				return m, nil
			case "enter":
				return m.submitSearch()
			}
			var cmd tea.Cmd
			m.search, cmd = m.search.Update(msg)
			return m, cmd
		}

		switch msg.String() {
		case "q":
			m.quitting = true
			return m, tea.Quit
		case "s":
			if m.searchAreaWidth() == 0 {
				break
			}
			if m.screen == screenList && m.list.FilterState() != list.Unfiltered {
				break
			}
			m.searchFocused = true
			return m, m.search.Focus()
		case "r":
			if m.screen == screenWatch {
				return m, m.loadDetail(m.selectedID)
			}
			return m, m.refreshRuns()
		case "esc":
			if m.screen == screenWatch {
				m.screen = screenList
				m.watchDetail = nil
				m.watchErr = nil
				m.client = withTarget(m.client, m.target)
				return m, nil
			}
		case "enter":
			if m.screen == screenList {
				if it, ok := m.list.SelectedItem().(runItem); ok {
					m.screen = screenWatch
					m.watchTarget = watchTargetFor(m.target, it)
					m.client = withTarget(m.client, m.watchTarget)
					return m, m.loadDetail(fmt.Sprint(it.run.DatabaseID))
				}
			}
		}
	}

	if m.searchFocused {
		var cmd tea.Cmd
		m.search, cmd = m.search.Update(msg)
		return m, cmd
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

// watchTargetFor scopes a watch view to the repository of the selected run,
// derived from its URL. This keeps enter-to-watch working for lists that
// aggregate runs across many repositories.
func watchTargetFor(list gh.Target, item runItem) gh.Target {
	t := gh.Target{Repo: list.Repo}
	if item.repo != "" {
		t.Repo = item.repo
	}
	return t
}

func runRepo(r gh.Run) string {
	if u := r.URL; u != "" {
		if parsed, err := gh.ParseTarget(u); err == nil && parsed.Repo != "" {
			return parsed.Repo
		}
	}
	return ""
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

	// Search box takes 1 row at the top of the left area
	searchHeight := 1
	h := m.height - searchHeight - 5
	if h < 10 {
		h = m.height - 5
	}
	m.list.SetSize(listWidth, h)

	// textinput reserves one extra column for the cursor at end of input.
	m.search.SetWidth(max(0, m.searchAreaWidth()-5-lipgloss.Width(m.searchLabel())))

	m.viewport.SetWidth(max(20, m.width-4))
	m.viewport.SetHeight(max(5, m.height-9))
}

func (m Model) searchAreaWidth() int {
	if m.width < 45 {
		return 0
	}
	available := m.width - 4 // appStyle horizontal padding
	// Increase max width from 40 to 60 for larger search box
	return min(60, max(24, available*2/5))
}

func (m Model) searchLabel() string {
	return searchLabelStyle.Render("repo ")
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
		header := m.headerBlock()
		switch {
		case m.loading:
			content = appStyle.Render(lipgloss.JoinVertical(lipgloss.Left, header, searchStyle.Render(m.search.View()), "", "Loading workflow runs..."))
		case m.err != nil:
			content = appStyle.Render(lipgloss.JoinVertical(lipgloss.Left, header, searchStyle.Render(m.search.View()), "", errorStyle.Render(m.err.Error()), "", "Press r to retry, q to quit."))
		case len(m.runs) == 0:
			where := "the current repository"
			if repo := m.currentRepo(); repo != "" {
				where = repo
			} else if user := m.target.User; user != "" {
				where = user + "'s repositories"
			} else if actor := m.target.Actor; actor != "" {
				where = "runs triggered by " + actor
			}
			content = appStyle.Render(lipgloss.JoinVertical(lipgloss.Left, header, searchStyle.Render(m.search.View()), "", fmt.Sprintf("No workflow runs found in %s.", where), "", "Press r to refresh, q to quit."))
		default:
			listView := m.list.View()
			detail := m.detailView()
			searchView := searchStyle.Render(m.search.View())
			if m.width < 90 {
				content = appStyle.Render(lipgloss.JoinVertical(lipgloss.Left, header, searchView, listView, "", detail))
			} else {
				left := lipgloss.JoinVertical(lipgloss.Left, searchView, boxStyle.Width(m.list.Width()+2).Render(listView))
				right := boxStyle.Width(max(30, m.width-m.list.Width()-8)).Render(detail)
				body := lipgloss.JoinHorizontal(lipgloss.Top, left, right)
				help := faintStyle.Render("enter: watch run • r: refresh • /: filter • s: search • q: quit")
				content = appStyle.Render(lipgloss.JoinVertical(lipgloss.Left, header, body, help))
			}
		}
	}

	v := tea.NewView(content)
	v.AltScreen = true
	return v
}

func (m Model) headerBlock() string {
	header := m.headerView()
	if notice := m.noticeView(); notice != "" {
		header = lipgloss.JoinVertical(lipgloss.Left, header, notice)
	}
	return header
}

func (m Model) headerView() string {
	return headerStyle.MarginBottom(0).Render("gh-watch")
}

func (m Model) noticeView() string {
	if m.searchErr == nil {
		return ""
	}
	return errorStyle.Render(m.searchErr.Error())
}

func (m Model) watchView() string {
	header := m.headerBlock()
	context := "run " + m.selectedID
	if repo := m.watchTarget.Repo; repo != "" {
		context = repo + " • run " + m.selectedID
	}
	var body string
	switch {
	case m.watchErr != nil:
		body = errorStyle.Render(m.watchErr.Error()) + "\n\nPress r to retry, esc to go back, q to quit."
	case m.watchDetail == nil:
		body = "Loading run status..."
	default:
		body = m.viewport.View()
	}
	help := faintStyle.Render("r: refresh • s: search • esc: back to runs • ↑/↓: scroll • q: quit")
	return appStyle.Render(lipgloss.JoinVertical(lipgloss.Left, header, faintStyle.Render(context), "", body, "", help))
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
	repo := it.repo
	if repo == "" {
		repo = m.currentRepo()
	}
	status := strings.ToLower(r.Status)
	conclusion := strings.ToLower(r.Conclusion)
	lines := []string{
		titleStyle.Render("Run details"),
		"",
		label("Repository:") + " " + valueOrDash(repo),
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
