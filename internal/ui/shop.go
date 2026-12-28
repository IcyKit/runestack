package ui

import (
	"fmt"
	"strings"
	"terminal-rpg/internal/item"
	"unicode/utf8"
)

func RenderShop(items []item.Item, gold int) string {
	box := NewBox(DefaultCardWidth)
	box.AddLine("SHOP")
	box.AddSeparator()

	box.AddLine(fmt.Sprintf("Gold: %d", gold))
	box.AddSeparator()

	for idx, it := range items {
		label := fmt.Sprintf("[%d] %s", idx+1, it.Name())
		price := fmt.Sprintf("%d gold", it.Price())
		freeSpace := DefaultCardWidth - (utf8.RuneCountInString(label) + utf8.RuneCountInString(price)) - 2
		box.AddLine(fmt.Sprintf("%s%s%s", label, strings.Repeat(" ", max(freeSpace, 1)), price))
	}
	box.AddSeparator()
	box.AddLine("[0] Back")
	return box.String()
}
