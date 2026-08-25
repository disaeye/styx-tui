package components

import (
	"strings"

	"github.com/charmbracelet/x/ansi"
	"github.com/mattn/go-runewidth"
)

const paneBorderOverhead = 2

func paneContentWidth(outerWidth int) int {
	if outerWidth <= paneBorderOverhead {
		return 1
	}
	return outerWidth - paneBorderOverhead
}
func truncateDisplay(text string, width int) string {
	if width <= 0 {
		return ""
	}
	return runewidth.Truncate(text, width, "…")
}
func padDisplay(text string, width int) string {
	text = truncateDisplay(text, width)
	if remaining := width - runewidth.StringWidth(text); remaining > 0 {
		text += strings.Repeat(" ", remaining)
	}
	return text
}

// padStyled uses ANSI-aware truncation and never invokes Lip Gloss wrapping.
func padStyled(text string, width int) string {
	if width <= 0 {
		return ""
	}
	text = ansi.Truncate(text, width, "")
	if remaining := width - ansi.StringWidth(text); remaining > 0 {
		text += strings.Repeat(" ", remaining)
	}
	return text
}
