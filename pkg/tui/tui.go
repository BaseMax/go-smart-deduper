package tui

import (
	"fmt"
	"strings"

	"github.com/BaseMax/go-smart-deduper/pkg/deduper"
	"github.com/BaseMax/go-smart-deduper/pkg/scanner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var (
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("212")).
			MarginBottom(1)

	itemStyle = lipgloss.NewStyle().
			PaddingLeft(2)

	selectedItemStyle = lipgloss.NewStyle().
				PaddingLeft(1).
				Foreground(lipgloss.Color("170")).
				Bold(true)

	statusStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("241"))

	helpStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("241")).
			MarginTop(1)
)

type state int

const (
	stateScanning state = iota
	stateResults
	stateConfirm
)

type model struct {
	scanner    *scanner.Scanner
	deduper    *deduper.Deduper
	paths      []string
	state      state
	cursor     int
	selected   map[int]bool
	duplicates map[string][]string
	groups     [][]string
	err        error
	scanning   bool
	status     string
}

type scanCompleteMsg struct {
	duplicates map[string][]string
	err        error
}

// App represents the TUI application
type App struct {
	scanner *scanner.Scanner
	deduper *deduper.Deduper
}

// New creates a new TUI App
func New(scanner *scanner.Scanner, deduper *deduper.Deduper) *App {
	return &App{
		scanner: scanner,
		deduper: deduper,
	}
}

// Run starts the TUI application
func (a *App) Run(paths []string) error {
	m := model{
		scanner:  a.scanner,
		deduper:  a.deduper,
		paths:    paths,
		state:    stateScanning,
		selected: make(map[int]bool),
		scanning: true,
		status:   "Starting scan...",
	}

	p := tea.NewProgram(m, tea.WithAltScreen())
	_, err := p.Run()
	return err
}

func (m model) Init() tea.Cmd {
	return m.startScan()
}

func (m model) startScan() tea.Cmd {
	return func() tea.Msg {
		// Scan files
		files, err := m.scanner.Scan(m.paths)
		if err != nil {
			return scanCompleteMsg{err: err}
		}

		// Find duplicates
		duplicates, err := m.deduper.FindDuplicates(files)
		if err != nil {
			return scanCompleteMsg{err: err}
		}

		return scanCompleteMsg{duplicates: duplicates}
	}
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit

		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}

		case "down", "j":
			if m.state == stateResults && m.cursor < len(m.groups)-1 {
				m.cursor++
			}

		case " ":
			if m.state == stateResults {
				if _, ok := m.selected[m.cursor]; ok {
					delete(m.selected, m.cursor)
				} else {
					m.selected[m.cursor] = true
				}
			}

		case "enter":
			if m.state == stateResults {
				m.state = stateConfirm
			} else if m.state == stateConfirm {
				// TODO: Implement actual file deletion in TUI mode
				// Currently, TUI mode only displays duplicates for review
				// Users should use CLI mode (--delete or --interactive) for file operations
				// This prevents accidental deletions in the interactive UI
				return m, tea.Quit
			}

		case "esc":
			if m.state == stateConfirm {
				m.state = stateResults
			}
		}

	case scanCompleteMsg:
		m.scanning = false
		if msg.err != nil {
			m.err = msg.err
			m.status = fmt.Sprintf("Error: %v", msg.err)
		} else {
			m.duplicates = msg.duplicates
			// Convert to groups
			for _, files := range msg.duplicates {
				if len(files) > 1 {
					m.groups = append(m.groups, files)
				}
			}
			if len(m.groups) == 0 {
				m.status = "No duplicates found!"
			} else {
				m.state = stateResults
				m.status = fmt.Sprintf("Found %d duplicate groups", len(m.groups))
			}
		}
	}

	return m, nil
}

func (m model) View() string {
	if m.scanning {
		return fmt.Sprintf("\n  %s\n\n  Scanning directories and detecting duplicates...\n\n", 
			titleStyle.Render("go-smart-deduper"))
	}

	if m.err != nil {
		return fmt.Sprintf("\n  %s\n\n  %s\n\n", 
			titleStyle.Render("go-smart-deduper"),
			m.status)
	}

	var s strings.Builder

	s.WriteString(titleStyle.Render("go-smart-deduper"))
	s.WriteString("\n\n")

	if m.state == stateResults {
		s.WriteString(statusStyle.Render(m.status))
		s.WriteString("\n\n")

		if len(m.groups) == 0 {
			s.WriteString("  No duplicates found!\n")
		} else {
			for i, group := range m.groups {
				cursor := " "
				if m.cursor == i {
					cursor = ">"
				}

				checked := " "
				if m.selected[i] {
					checked = "x"
				}

				style := itemStyle
				if m.cursor == i {
					style = selectedItemStyle
				}

				s.WriteString(style.Render(fmt.Sprintf("%s [%s] Group %d (%d files)", 
					cursor, checked, i+1, len(group))))
				s.WriteString("\n")

				if m.cursor == i {
					for _, file := range group {
						s.WriteString(itemStyle.Render(fmt.Sprintf("    - %s", file)))
						s.WriteString("\n")
					}
				}
			}

			s.WriteString(helpStyle.Render("\n  ↑/k up • ↓/j down • space select • enter confirm • q quit"))
		}
	} else if m.state == stateConfirm {
		s.WriteString("  Confirm deletion of selected groups?\n\n")
		s.WriteString(fmt.Sprintf("  Selected: %d groups\n", len(m.selected)))
		s.WriteString("\n  Press enter to confirm, esc to cancel\n")
	}

	return s.String()
}
