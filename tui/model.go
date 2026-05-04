package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type page int

const (
	pageHome page = iota
	pageAbout
	pageTeam
	pageProjects
	pageEvents
	pageContact
	pageHelp
)

var pageOrder = []page{pageHome, pageAbout, pageTeam, pageProjects, pageEvents, pageContact, pageHelp}

func (p page) title() string {
	return [...]string{"Home", "About", "Team", "Projects", "Events", "Contact", "Help"}[p]
}

type keymap struct {
	Up, Down, Quit, Help key.Binding
	Num                  []key.Binding
}

func defaultKeymap() keymap {
	num := make([]key.Binding, len(pageOrder))
	for i := range pageOrder {
		num[i] = key.NewBinding(key.WithKeys(fmt.Sprintf("%d", i+1)))
	}
	return keymap{
		Up:   key.NewBinding(key.WithKeys("up", "k"), key.WithHelp("↑/k", "prev")),
		Down: key.NewBinding(key.WithKeys("down", "j"), key.WithHelp("↓/j", "next")),
		Help: key.NewBinding(key.WithKeys("?"), key.WithHelp("?", "help")),
		Quit: key.NewBinding(key.WithKeys("q", "ctrl+c", "esc"), key.WithHelp("q", "quit")),
		Num:  num,
	}
}

type Model struct {
	width, height int
	user          string
	current       page
	keys          keymap
}

func New(width, height int, user string) Model {
	if user == "" {
		user = "guest"
	}
	return Model{width: width, height: height, user: user, current: pageHome, keys: defaultKeymap()}
}

func (m Model) Init() tea.Cmd { return nil }

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case tea.KeyMsg:
		switch {
		case key.Matches(msg, m.keys.Quit):
			return m, tea.Quit
		case key.Matches(msg, m.keys.Down):
			m.current = page((int(m.current) + 1) % len(pageOrder))
		case key.Matches(msg, m.keys.Up):
			m.current = page((int(m.current) - 1 + len(pageOrder)) % len(pageOrder))
		case key.Matches(msg, m.keys.Help):
			m.current = pageHelp
		default:
			for i, b := range m.keys.Num {
				if key.Matches(msg, b) {
					m.current = pageOrder[i]
				}
			}
		}
	}
	return m, nil
}

func (m Model) View() string {
	if m.width < 60 || m.height < 20 {
		return lipgloss.NewStyle().
			Foreground(lipgloss.Color("203")).
			Render(fmt.Sprintf("terminal too small (%dx%d) — need at least 60x20", m.width, m.height))
	}

	header := renderHeader(m.width)
	footer := renderFooter(m.width, m.user)

	sidebarW := 22
	contentW := m.width - sidebarW - 4
	bodyH := m.height - lipgloss.Height(header) - lipgloss.Height(footer) - 2

	sidebar := renderSidebar(m.current, sidebarW, bodyH)
	content := renderContent(m.current, contentW, bodyH)

	body := lipgloss.JoinHorizontal(lipgloss.Top, sidebar, content)
	return lipgloss.JoinVertical(lipgloss.Left, header, body, footer)
}

func renderHeader(w int) string {
	banner := strings.Join([]string{
		"  _____ _          _     _                                ",
		" |_   _| |__   ___| |   (_)_ __  _   ___  _____ _ __ ___  ",
		"   | | | '_ \\ / _ \\ |   | | '_ \\| | | \\ \\/ / _ \\ '__/ __| ",
		"   | | | | | |  __/ |___| | | | | |_| |>  <  __/ |  \\__ \\ ",
		"   |_| |_| |_|\\___|_____|_|_| |_|\\__,_/_/\\_\\___|_|  |___/ ",
	}, "\n")
	style := lipgloss.NewStyle().
		Foreground(lipgloss.Color("82")).
		Bold(true).
		Width(w).
		Align(lipgloss.Center).
		Padding(0, 1)
	tag := lipgloss.NewStyle().
		Foreground(lipgloss.Color("245")).
		Italic(true).
		Width(w).
		Align(lipgloss.Center).
		Render("// open-source · linux · community //")
	return style.Render(banner) + "\n" + tag
}

func renderSidebar(current page, w, h int) string {
	itemStyle := lipgloss.NewStyle().Padding(0, 1).Width(w - 2)
	activeStyle := itemStyle.
		Foreground(lipgloss.Color("16")).
		Background(lipgloss.Color("82")).
		Bold(true)

	var items []string
	for i, p := range pageOrder {
		label := fmt.Sprintf(" %d. %s", i+1, p.title())
		if p == current {
			items = append(items, activeStyle.Render(label))
		} else {
			items = append(items, itemStyle.Render(label))
		}
	}
	body := strings.Join(items, "\n")
	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("82")).
		Width(w).
		Height(h).
		Render(body)
}

func renderContent(current page, w, h int) string {
	titleStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("214")).
		Bold(true).
		Underline(true).
		MarginBottom(1)
	bodyStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("252"))

	title := titleStyle.Render("» " + current.title())
	body := bodyStyle.Render(pageContent(current))

	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("63")).
		Width(w).
		Height(h).
		Padding(1, 2).
		Render(title + "\n" + body)
}

func renderFooter(w int, user string) string {
	left := lipgloss.NewStyle().
		Foreground(lipgloss.Color("245")).
		Render(fmt.Sprintf("logged in as %s", user))
	right := lipgloss.NewStyle().
		Foreground(lipgloss.Color("245")).
		Render("↑/↓ nav · 1-7 jump · ? help · q quit")
	gap := w - lipgloss.Width(left) - lipgloss.Width(right) - 2
	if gap < 1 {
		gap = 1
	}
	return lipgloss.NewStyle().
		Padding(0, 1).
		Width(w).
		Render(left + strings.Repeat(" ", gap) + right)
}
