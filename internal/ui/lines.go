package ui

import (
	"fmt"
	"strings"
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
