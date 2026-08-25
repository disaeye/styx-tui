package components

import (
	"fmt"
	"strings"

	"github.com/styx-tui/styx/internal/api"
	"github.com/styx-tui/styx/internal/tui/styles"
)

type LogsModel struct {
	styles  styles.Styles
	width   int
	height  int
	cursor  int
	level   string // "", "info", "warning", "error", "debug"
	paused  bool
	entries []api.LogEntry
}

func NewLogsModel(st styles.Styles) LogsModel {
	return LogsModel{
		styles:  st,
		level:   "info",
		entries: make([]api.LogEntry, 0, 500),
	}
}

func (m LogsModel) SetSize(w, h int) LogsModel {
	m.width = w
	m.height = h
	return m
}

func (m LogsModel) Append(logs []api.LogEntry) LogsModel {
	if m.paused {
		return m
	}
	m.entries = append(m.entries, logs...)
	if len(m.entries) > 500 {
		m.entries = m.entries[len(m.entries)-500:]
	}
	m.cursor = len(m.entries) - 1
	return m
}

func (m LogsModel) TogglePause() LogsModel {
	m.paused = !m.paused
	return m
}

func (m LogsModel) CycleLevel() (LogsModel, string) {
	levels := []string{"debug", "info", "warning", "error"}
	nextIdx := 0
	for i, l := range levels {
		if l == m.level {
			nextIdx = (i + 1) % len(levels)
			break
		}
	}
	m.level = levels[nextIdx]
	return m, m.level
}

func (m LogsModel) MoveDown() LogsModel {
	if len(m.entries) == 0 {
		return m
	}
	if m.cursor < len(m.entries)-1 {
		m.cursor++
	}
	return m
}

func (m LogsModel) MoveUp() LogsModel {
	if m.cursor > 0 {
		m.cursor--
	}
	return m
}

func (m LogsModel) View() string {
	var sb strings.Builder

	pauseStatus := ""
	if m.paused {
		pauseStatus = " [PAUSED]"
	}

	headerText := fmt.Sprintf(" Logs (%s)%s [Toggle Pause: P, Level: l] ", strings.ToUpper(m.level), pauseStatus)
	sb.WriteString(m.styles.SectionTitle.Render(headerText))
	sb.WriteString("\n")

	var filtered []api.LogEntry
	for _, e := range m.entries {
		if m.level == "" || strings.EqualFold(e.Level, m.level) || m.level == "debug" {
			filtered = append(filtered, e)
		}
	}

	if len(filtered) == 0 {
		sb.WriteString(m.styles.Dim.Render(" No log entries received yet (listening to core websocket stream)"))
		return m.styles.ActivePane.Width(m.width - 2).Height(m.height - 2).Render(sb.String())
	}

	maxVisible := m.height - 3
	if maxVisible < 1 {
		maxVisible = 1
	}

	start := 0
	if len(filtered) > maxVisible {
		start = len(filtered) - maxVisible
	}

	for i := start; i < len(filtered); i++ {
		e := filtered[i]
		typeStyle := m.styles.Primary
		switch strings.ToLower(e.Level) {
		case "info":
			typeStyle = m.styles.Success
		case "warning":
			typeStyle = m.styles.Warning
		case "error":
			typeStyle = m.styles.Danger
		case "debug":
			typeStyle = m.styles.Dim
		}

		timeStr := e.Time
		if timeStr != "" {
			timeStr = timeStr + " "
		}
		line := fmt.Sprintf("%s[%s] %s", timeStr, typeStyle.Render(strings.ToUpper(e.Level)), e.Message)
		sb.WriteString(line)
		sb.WriteString("\n")
	}

	return m.styles.ActivePane.Width(m.width - 2).Height(m.height - 2).Render(sb.String())
}
