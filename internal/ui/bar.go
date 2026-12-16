package ui

import "strings"

const DefaultBarWidth = 10

func DrawBar(currAmount, maxAmount, width int) string {
	if width <= 0 {
		return ""
	}
	if maxAmount <= 0 || currAmount < 0 {
		return strings.Repeat("░", width)
	}
	if currAmount > maxAmount {
		return strings.Repeat("█", width)
	}
	var bar string
	symCount := currAmount * width / maxAmount
	bar += strings.Repeat("█", symCount)
	bar += strings.Repeat("░", width-symCount)
	return bar
}
