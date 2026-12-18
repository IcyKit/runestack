package ui

import (
	"fmt"
	"terminal-rpg/internal/item"
)

type ItemAction int

const (
	Back ItemAction = iota
	Use
	Drop
)

func (a ItemAction) String() string {
	switch a {
	case Use:
		return "Use"
	case Drop:
		return "Drop"
	case Back:
		return "Back"
	default:
		return "Unknown"
	}
}

func RenderItem(item item.Item) string {
	actions := []ItemAction{
		Use,
		Drop,
		Back,
	}

	box := NewBox(DefaultCardWidth)
	box.AddLine(item.Name())
	box.AddSeparator()
	box.AddLine(fmt.Sprintf("%-*s%s", DefaultLabelWidth, "Description:", item.Description()))
	box.AddLine(fmt.Sprintf("%-*s%d gold", DefaultLabelWidth, "Price:", item.Price()))
	box.AddSeparator()
	for _, action := range actions {
		box.AddLine(fmt.Sprintf("[%d] %s", action, action))
	}
	return box.String()
}
