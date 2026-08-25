package components

import (
	"fmt"
	"strings"

	"github.com/styx-tui/styx/internal/health"
	"github.com/styx-tui/styx/internal/tui/styles"
)

type HealthModel struct {
	styles      styles.Styles
	width       int
	height      int
	targets     []health.Target
	nodes       []string
	matrix      map[string]map[string]health.Result // node -> target -> result
	selectedRow int                                 // target row index (vertical)
	selectedCol int                                 // node col index (horizontal)
}

func NewHealthModel(styles styles.Styles) HealthModel {
	return HealthModel{
		styles: styles,
		matrix: make(map[string]map[string]health.Result),
	}
}

func (m HealthModel) SetSize(width, height int) HealthModel {
	m.width = width
	m.height = height
	return m
}

func (m HealthModel) SetTargets(targets []health.Target) HealthModel {
	m.targets = targets
	return m
}

func (m HealthModel) SetNodes(nodes []string) HealthModel {
	m.nodes = nodes
	return m
}

func (m HealthModel) Targets() []health.Target {
	return m.targets
}

func (m HealthModel) Nodes() []string {
	return m.nodes
}

func (m HealthModel) SetResult(node, target string, res health.Result) HealthModel {
	if m.matrix == nil {
		m.matrix = make(map[string]map[string]health.Result)
	}
	if _, ok := m.matrix[node]; !ok {
		m.matrix[node] = make(map[string]health.Result)
	}
	m.matrix[node][target] = res
	return m
}

func (m HealthModel) MoveUp() HealthModel {
	if m.selectedRow > 0 {
		m.selectedRow--
	}
	return m
}

func (m HealthModel) MoveDown() HealthModel {
	if m.selectedRow < len(m.targets)-1 {
		m.selectedRow++
	}
	return m
}

func (m HealthModel) MoveLeft() HealthModel {
	if m.selectedCol > 0 {
		m.selectedCol--
	}
	return m
}

func (m HealthModel) MoveRight() HealthModel {
	if m.selectedCol < len(m.nodes)-1 {
		m.selectedCol++
	}
	return m
}

func (m HealthModel) SelectedTarget() *health.Target {
	if len(m.targets) > 0 && m.selectedRow >= 0 && m.selectedRow < len(m.targets) {
		return &m.targets[m.selectedRow]
	}
	return nil
}

func (m HealthModel) SelectedNode() string {
	if len(m.nodes) > 0 && m.selectedCol >= 0 && m.selectedCol < len(m.nodes) {
		return m.nodes[m.selectedCol]
	}
	return ""
}

func (m HealthModel) BestNodeForSelectedTarget() (string, uint16) {
	target := m.SelectedTarget()
	if target == nil || len(m.nodes) == 0 {
		return "", 0
	}
	bestNode := ""
	var bestDelay uint16 = 0

	for _, node := range m.nodes {
		if res, ok := m.matrix[node][target.Name]; ok && res.Err == nil && res.DelayMS > 0 {
			if bestDelay == 0 || res.DelayMS < bestDelay {
				bestDelay = res.DelayMS
				bestNode = node
			}
		}
	}
	return bestNode, bestDelay
}

func (m HealthModel) View() string {
	innerWidth := maxInt(m.width-paneBorderOverhead, 1)

	if len(m.targets) == 0 {
		return m.styles.PaneActive.Width(m.width).Height(m.height).Render(
			padStyled(m.styles.Dim.Render("No health check targets configured"), innerWidth),
		)
	}

	if len(m.nodes) == 0 {
		return m.styles.PaneActive.Width(m.width).Height(m.height).Render(
			padStyled(m.styles.Dim.Render("No proxy nodes found for health checking. Waiting for proxies..."), innerWidth),
		)
	}

	// Design Matrix: Target as Rows, Nodes as Columns (up to 5 nodes shown horizontally)
	const targetColWidth = 18
	const expectedColWidth = 10
	const nodeColWidth = 12

	maxNodes := (innerWidth - targetColWidth - expectedColWidth - 2) / (nodeColWidth + 1)
	if maxNodes > 5 {
		maxNodes = 5
	}
	if maxNodes < 1 {
		maxNodes = 1
	}

	startNode := 0
	if m.selectedCol >= maxNodes {
		startNode = m.selectedCol - maxNodes + 1
	}
	endNode := startNode + maxNodes
	if endNode > len(m.nodes) {
		endNode = len(m.nodes)
	}

	var b strings.Builder

	// Header Row
	hdrTarget := padDisplay("Target", targetColWidth)
	hdrExpected := padDisplay("Expected", expectedColWidth)
	hdr := m.styles.Primary.Bold(true).Render(hdrTarget) + "  " + m.styles.Dim.Render(hdrExpected)

	for colIdx := startNode; colIdx < endNode; colIdx++ {
		nodeName := m.nodes[colIdx]
		hdrName := padDisplay(nodeName, nodeColWidth)
		if colIdx == m.selectedCol {
			hdr += "  " + m.styles.RowSelected.Render(hdrName)
		} else {
			hdr += "  " + m.styles.Secondary.Bold(true).Render(hdrName)
		}
	}
	b.WriteString(padStyled(hdr, innerWidth) + "\n")

	// Separator
	sep := strings.Repeat("─", targetColWidth) + "  " + strings.Repeat("─", expectedColWidth)
	for colIdx := startNode; colIdx < endNode; colIdx++ {
		sep += "  " + strings.Repeat("─", nodeColWidth)
	}
	b.WriteString(padStyled(m.styles.Border.Render(sep), innerWidth) + "\n")

	// Rows: Targets
	visibleTargets := m.height - 6
	if visibleTargets <= 0 {
		visibleTargets = len(m.targets)
	}

	startTarget := 0
	if m.selectedRow >= visibleTargets {
		startTarget = m.selectedRow - visibleTargets + 1
	}
	endTarget := startTarget + visibleTargets
	if endTarget > len(m.targets) {
		endTarget = len(m.targets)
	}

	for rowIdx := startTarget; rowIdx < endTarget; rowIdx++ {
		target := m.targets[rowIdx]
		isRowSelected := rowIdx == m.selectedRow

		tgtName := padDisplay(target.Name, targetColWidth)
		if isRowSelected {
			tgtName = m.styles.Primary.Bold(true).Render("▶ " + padDisplay(target.Name, targetColWidth-2))
		} else {
			tgtName = "  " + padDisplay(target.Name, targetColWidth-2)
		}

		expCode := padDisplay(target.Expected, expectedColWidth)
		line := tgtName + "  " + m.styles.Dim.Render(expCode)

		for colIdx := startNode; colIdx < endNode; colIdx++ {
			nodeName := m.nodes[colIdx]
			cellVal := "-"
			cellStyle := m.styles.Dim

			if res, ok := m.matrix[nodeName][target.Name]; ok {
				if res.Err != nil {
					cellVal = "ERR"
					cellStyle = m.styles.DelayFail
				} else if res.DelayMS == 0 {
					cellVal = "T/O"
					cellStyle = m.styles.DelayFail
				} else {
					cellVal = fmt.Sprintf("%dms", res.DelayMS)
					if res.DelayMS < 300 {
						cellStyle = m.styles.DelayFast
					} else if res.DelayMS < 800 {
						cellStyle = m.styles.DelayMed
					} else {
						cellStyle = m.styles.DelaySlow
					}
				}
			}

			cellStr := padDisplay(cellVal, nodeColWidth)
			if isRowSelected && colIdx == m.selectedCol {
				renderedCell := m.styles.RowSelected.Render(cellStr)
				line += "  " + renderedCell
			} else {
				line += "  " + cellStyle.Render(cellStr)
			}
		}

		b.WriteString(padStyled(line, innerWidth) + "\n")
	}

	// Bottom Insight Bar
	bestNode, bestDelay := m.BestNodeForSelectedTarget()
	insight := "Insight: Press 't' to test current target row, 'r' to retest all"
	if bestNode != "" {
		insight = fmt.Sprintf("Best for %s: %s (%dms) · Press Enter to apply", m.SelectedTarget().Name, bestNode, bestDelay)
	}
	b.WriteString("\n" + padStyled(m.styles.Secondary.Render("💡 "+insight), innerWidth))

	return m.styles.PaneActive.Width(m.width).Height(m.height).Render(b.String())
}
