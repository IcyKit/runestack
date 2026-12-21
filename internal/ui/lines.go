package ui

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

const (
	HorizontalSepLeftLine  = "├"
	HorizontalSepRightLine = "┤"
	HorizontalTopLeftLine  = "╭"
	HorizontalTopRightLine = "╮"
	HorizontalBotLeftLine  = "╰"
	HorizontalBotRightLine = "╯"
)

func RenderHorizontalLine(width int, leftSymbol, rightSymbol string) string {
	if width < 0 {
		return ""
	}
	return fmt.Sprintf("%s%s%s", leftSymbol, strings.Repeat("─", width), rightSymbol)
}

func RenderContentLine(text string, width int) string {
	if width < 0 {
		return ""
	}
	return fmt.Sprintf("│ %-*s │", width-2, text)
}

func wrapText(text string, maxWidth int) []string {
	lines := []string{}
	var currentLine string
	words := strings.Fields(text)
	for _, word := range words {
		if currentLine == "" {
			currentLine += word
			continue
		}
		candidate := currentLine + " " + word
		candidateLen := utf8.RuneCountInString(candidate)
		if candidateLen <= maxWidth {
			currentLine = candidate
			continue
		}
		lines = append(lines, currentLine)
		currentLine = word
	}
	if currentLine != "" {
		lines = append(lines, currentLine)
	}
	return lines
}
