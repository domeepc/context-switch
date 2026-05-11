package tui

import (
	"fmt"
	"sort"
	"strings"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/domeepc/context-switch/internal/config"
)

// styles

var (
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("205")).
			MarginLeft(2)

	selectedItemStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color("205"))

	normalItemStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("252"))

	dimStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("240"))

	successStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("82")).
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("82")).
			Padding(0, 2)

	previewTitleStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color("39")).
				MarginLeft(2).
				MarginTop(1)

	previewVarStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("240")).
			MarginLeft(4)

	appStyle = lipgloss.NewStyle().Margin(1, 2)
)

// contextItem satisfies list.Item

type contextItem struct {
	ctx config.Context
}

func (i contextItem) Title() string       { return i.ctx.Name }
func (i contextItem) Description() string { return fmt.Sprintf("%d variable(s)", len(i.ctx.Vars)) }
func (i contextItem) FilterValue() string { return i.ctx.Name }

// Model is the top-level Bubble Tea model.

type Model struct {
	list     list.Model
	contexts []config.Context
	chosen   *config.Context
	quitting bool
	err      error
}

func New(contexts []config.Context) Model {
	items := make([]list.Item, len(contexts))
	for i, ctx := range contexts {
		items[i] = contextItem{ctx: ctx}
	}

	delegate := list.NewDefaultDelegate()
	delegate.Styles.SelectedTitle = selectedItemStyle
	delegate.Styles.SelectedDesc = dimStyle
	delegate.Styles.NormalTitle = normalItemStyle
	delegate.Styles.NormalDesc = dimStyle

	l := list.New(items, delegate, 0, 0)
	l.Title = "context-switch"
	l.Styles.Title = titleStyle
	l.SetShowStatusBar(false)
	l.SetFilteringEnabled(true)
	l.SetShowHelp(true)

	return Model{
		list:     l,
		contexts: contexts,
	}
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		// Reserve vertical space for the preview panel (approx 6 lines)
		h, v := appStyle.GetFrameSize()
		m.list.SetSize(msg.Width-h, msg.Height-v-6)

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			m.quitting = true
			return m, tea.Quit
		case "enter":
			selected, ok := m.list.SelectedItem().(contextItem)
			if ok {
				m.chosen = &selected.ctx
			}
			return m, tea.Quit
		}
	}

	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

func (m Model) View() string {
	if m.quitting || m.chosen != nil {
		return ""
	}

	preview := m.previewPanel()
	return appStyle.Render(m.list.View() + "\n" + preview)
}

func (m Model) previewPanel() string {
	selected, ok := m.list.SelectedItem().(contextItem)
	if !ok || len(selected.ctx.Vars) == 0 {
		return dimStyle.MarginLeft(2).Render("No variables defined.")
	}

	keys := make([]string, 0, len(selected.ctx.Vars))
	for k := range selected.ctx.Vars {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	var lines []string
	for _, k := range keys {
		v := selected.ctx.Vars[k]
		if len(v) > 40 {
			v = v[:37] + "..."
		}
		lines = append(lines, previewVarStyle.Render(k+"="+v))
	}

	title := previewTitleStyle.Render("Variables for " + selected.ctx.Name)
	return title + "\n" + strings.Join(lines, "\n")
}

// Chosen returns the context the user selected, or nil if they quit.
func (m Model) Chosen() *config.Context {
	return m.chosen
}

// SuccessBanner renders a styled success message after context is applied.
func SuccessBanner(contextName string) string {
	msg := fmt.Sprintf(" Context switched to %q — .env written ", contextName)
	return "\n" + appStyle.Render(successStyle.Render(msg)) + "\n"
}
