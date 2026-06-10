package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type sessionState int

const (
	menuView sessionState = iota
	recordView
	statsView
	overviewView
)

type Submission struct {
	Title     string   `json:"title"`
	Tags      []string `json:"tags"`
	MoneyGain float64  `json:"money_gain"`
	TimeTaken float64  `json:"time_taken"`
	FunRating int      `json:"fun_rating"`
}

type model struct {
	state         sessionState
	menuIndex     int
	menuChoices   []string
	submissions   []Submission
	inputs        []textinput.Model
	focusIndex    int
	overviewIndex int
}

func initialModel() model {
	inputs := make([]textinput.Model, 5)
	inputs[0] = textinput.New()
	inputs[0].Placeholder = "e.g., Zealot Farming"
	inputs[0].Focus()

	inputs[1] = textinput.New()
	inputs[1].Placeholder = "e.g., #combat #farming"

	inputs[2] = textinput.New()
	inputs[2].Placeholder = "e.g., 5000000"

	inputs[3] = textinput.New()
	inputs[3].Placeholder = "e.g., 30"

	inputs[4] = textinput.New()
	inputs[4].Placeholder = "1 to 5"

	for i := range inputs {
		inputs[i].TextStyle = lipgloss.NewStyle().Background(lipgloss.Color("#FFFF87")).Foreground(lipgloss.Color("#000000"))
		inputs[i].PlaceholderStyle = lipgloss.NewStyle().Background(lipgloss.Color("#FFFF87")).Foreground(lipgloss.Color("#555555"))
	}

	m := model{
		state:       menuView,
		menuChoices: []string{"Record Submission", "Statistics", "Overview", "Quit"},
		inputs:      inputs,
	}
	m.loadJSON()
	return m
}

func (m *model) saveJSON() {
	data, _ := json.MarshalIndent(m.submissions, "", "  ")
	_ = os.WriteFile("skyblock_data.json", data, 0644)
}

func (m *model) loadJSON() {
	file, err := os.ReadFile("skyblock_data.json")
	if err == nil {
		_ = json.Unmarshal(file, &m.submissions)
	}
}

func (m model) Init() tea.Cmd {
	return textinput.Blink
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if key, ok := msg.(tea.KeyMsg); ok {
		if key.String() == "ctrl+c" {
			return m, tea.Quit
		}
	}

	switch m.state {
	case menuView:
		return m.updateMenu(msg)
	case recordView:
		return m.updateRecord(msg)
	case statsView:
		return m.updateStats(msg)
	case overviewView:
		return m.updateOverview(msg)
	}
	return m, nil
}

func (m model) updateMenu(msg tea.Msg) (tea.Model, tea.Cmd) {
	key, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}

	switch key.String() {
	case "up", "k":
		if m.menuIndex > 0 {
			m.menuIndex--
		}
	case "down", "j":
		if m.menuIndex < len(m.menuChoices)-1 {
			m.menuIndex++
		}
	case "enter":
		switch m.menuIndex {
		case 0:
			m.state = recordView
			m.focusIndex = 0
			for i := range m.inputs {
				m.inputs[i].Reset()
			}
			m.inputs[0].Focus()
		case 1:
			m.state = statsView
		case 2:
			m.state = overviewView
			m.overviewIndex = 0
		case 3:
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m model) viewMenu() string {
	titleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#00FFFF")).MarginBottom(1)
	s := titleStyle.Render("=== SkyTrack ===") + "\n\n"

	for i, choice := range m.menuChoices {
		if m.menuIndex == i {
			s += lipgloss.NewStyle().Foreground(lipgloss.Color("#FF00FF")).Render(fmt.Sprintf("> %s\n", choice))
		} else {
			s += fmt.Sprintf("  %s\n", choice)
		}
	}
	s += lipgloss.NewStyle().Foreground(lipgloss.Color("#555555")).Render("\n(Arrows to navigate • Enter to select)")
	return s
}

func (m model) updateRecord(msg tea.Msg) (tea.Model, tea.Cmd) {
	key, ok := msg.(tea.KeyMsg)
	if !ok {
		var cmds []tea.Cmd
		for i := range m.inputs {
			var cmd tea.Cmd
			m.inputs[i], cmd = m.inputs[i].Update(msg)
			cmds = append(cmds, cmd)
		}
		return m, tea.Batch(cmds...)
	}

	switch key.String() {
	case "esc":
		m.state = menuView
		return m, nil
	case "tab", "down":
		if m.focusIndex < 5 {
			m.inputs[m.focusIndex].Blur()
		}
		m.focusIndex = (m.focusIndex + 1) % 6
		if m.focusIndex < 5 {
			m.inputs[m.focusIndex].Focus()
		}
	case "up":
		if m.focusIndex > 0 {
			if m.focusIndex < 5 {
				m.inputs[m.focusIndex].Blur()
			}
			m.focusIndex--
			m.inputs[m.focusIndex].Focus()
		}
	case "enter":
		if m.focusIndex == 5 {
			title := m.inputs[0].Value()
			rawTags := m.inputs[1].Value()
			money, _ := strconv.ParseFloat(m.inputs[2].Value(), 64)
			timeSpent, _ := strconv.ParseFloat(m.inputs[3].Value(), 64)
			fun, _ := strconv.Atoi(m.inputs[4].Value())

			var tags []string
			for _, tag := range strings.Fields(rawTags) {
				if tag != "" {
					if !strings.HasPrefix(tag, "#") {
						tag = "#" + tag
					}
					tags = append(tags, strings.ToLower(tag))
				}
			}

			if title == "" {
				title = "Untitled Session"
			}

			m.submissions = append(m.submissions, Submission{
				Title:     title,
				Tags:      tags,
				MoneyGain: money,
				TimeTaken: timeSpent,
				FunRating: fun,
			})
			m.saveJSON()
			m.state = menuView
			return m, nil
		}
	}

	var cmds []tea.Cmd
	if m.focusIndex < 5 {
		var cmd tea.Cmd
		m.inputs[m.focusIndex], cmd = m.inputs[m.focusIndex].Update(msg)
		cmds = append(cmds, cmd)
	}
	return m, tea.Batch(cmds...)
}

func (m model) viewRecord() string {
	postItStyle := lipgloss.NewStyle().
		Background(lipgloss.Color("#FFFF87")).
		Foreground(lipgloss.Color("#000000")).
		Padding(1, 2).
		Width(45)

	var formBody string
	labels := []string{
		"1. Session Title:",
		"2. Tags (space separated):",
		"3. Money Gained (Coins):",
		"4. Time Taken (Mins):",
		"5. Fun Level (1-5):",
	}

	for i := range m.inputs {
		label := labels[i]
		if m.focusIndex == i {
			label = lipgloss.NewStyle().Bold(true).Background(lipgloss.Color("#FFFF87")).Foreground(lipgloss.Color("#D70000")).Render(label)
		} else {
			label = lipgloss.NewStyle().Background(lipgloss.Color("#FFFF87")).Foreground(lipgloss.Color("#000000")).Render(label)
		}
		formBody += fmt.Sprintf("%s\n%s\n\n", label, m.inputs[i].View())
	}

	btnText := "[ SUBMIT NOTE ]"
	if m.focusIndex == 5 {
		btnText = lipgloss.NewStyle().Background(lipgloss.Color("#000000")).Foreground(lipgloss.Color("#00FF00")).Bold(true).Render(btnText)
	}
	formBody += "\n" + btnText

	return postItStyle.Render("   --- NEW POST-IT NOTE ---\n\n"+formBody) + "\n\n(Esc to cancel • Tab to cycle)"
}

func (m model) updateStats(msg tea.Msg) (tea.Model, tea.Cmd) {
	if key, ok := msg.(tea.KeyMsg); ok && (key.String() == "esc" || key.String() == "enter") {
		m.state = menuView
	}
	return m, nil
}

func (m model) viewStats() string {
	var totalMoney float64
	var totalTime float64

	for _, sub := range m.submissions {
		totalMoney += sub.MoneyGain
		totalTime += sub.TimeTaken
	}

	statsStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#FFAF00")).
		Padding(1, 3)

	content := fmt.Sprintf(
		"Total Coins Made:  %.2f\nTotal Time Logged: %.1f minutes\nTotal Entries:     %d",
		totalMoney, totalTime, len(m.submissions),
	)

	return "=== PROFILE STATISTICS ===\n\n" + statsStyle.Render(content) + "\n\n(Press Esc/Enter to go back)"
}

func (m model) updateOverview(msg tea.Msg) (tea.Model, tea.Cmd) {
	key, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}

	switch key.String() {
	case "esc", "enter":
		m.state = menuView
	case "up", "k":
		if m.overviewIndex > 0 {
			m.overviewIndex--
		}
	case "down", "j":
		if m.overviewIndex < len(m.submissions)-1 {
			m.overviewIndex++
		}
	case "x", "delete", "backspace":
		if len(m.submissions) > 0 {
			m.submissions = append(m.submissions[:m.overviewIndex], m.submissions[m.overviewIndex+1:]...)
			m.saveJSON()
			if m.overviewIndex >= len(m.submissions) && m.overviewIndex > 0 {
				m.overviewIndex--
			}
		}
	}
	return m, nil
}

func (m model) viewOverview() string {
	s := "=== POST-IT OVERVIEW ===\n\n"

	if len(m.submissions) == 0 {
		s += "No submissions recorded yet.\n"
		s += lipgloss.NewStyle().Foreground(lipgloss.Color("#555555")).Render("\n(Press Esc/Enter to go back)")
		return s
	}

	for i, sub := range m.submissions {
		postItStyle := lipgloss.NewStyle().
			Background(lipgloss.Color("#FFFF87")).
			Foreground(lipgloss.Color("#000000")).
			Padding(0, 1).
			MarginBottom(1).
			Width(50)

		if m.overviewIndex == i {
			postItStyle = postItStyle.Border(lipgloss.NormalBorder(), false, false, false, true).BorderLeftForeground(lipgloss.Color("#FF00FF"))
		}

		tagsStr := strings.Join(sub.Tags, " ")
		noteContent := fmt.Sprintf(
			"Title: %s\nTags:  %s\nCoins: %.0f | Time: %.0fm | Fun: %d/5",
			sub.Title, tagsStr, sub.MoneyGain, sub.TimeTaken, sub.FunRating,
		)

		s += postItStyle.Render(noteContent) + "\n"
	}

	s += lipgloss.NewStyle().Foreground(lipgloss.Color("#555555")).Render("(Arrows to scroll • X to delete • Esc/Enter to go back)")
	return s
}

func (m model) View() string {
	switch m.state {
	case menuView:
		return m.viewMenu()
	case recordView:
		return m.viewRecord()
	case statsView:
		return m.viewStats()
	case overviewView:
		return m.viewOverview()
	}
	return ""
}

func main() {
	p := tea.NewProgram(initialModel())
	if _, err := p.Run(); err != nil {
		fmt.Printf("Fatal runtime error: %v", err)
		os.Exit(1)
	}
}
