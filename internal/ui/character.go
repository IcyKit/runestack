package ui

import (
	"fmt"
	"terminal-rpg/internal/character"
)

func RenderCharacter(c *character.Character) string {
	box := NewBox(DefaultCardWidth)
	box.AddLine(fmt.Sprintf("%-*s%s", DefaultLabelWidth, "Name:", c.Name()))
	box.AddLine(fmt.Sprintf("%-*s%s", DefaultLabelWidth, "Class:", c.Class()))
	box.AddLine(fmt.Sprintf("%-*s%d", DefaultLabelWidth, "Level:", c.Level()))
	box.AddLine(fmt.Sprintf("%-*s%d", DefaultLabelWidth, "XP:", c.XP()))
	box.AddSeparator()
	box.AddLine(fmt.Sprintf("%-*s%s %d/%d", DefaultLabelWidth, "HP:", DrawBar(c.HP(), c.MaxHP(), DefaultBarWidth), c.HP(), c.MaxHP()))
	box.AddLine(fmt.Sprintf("%-*s%s %d/%d", DefaultLabelWidth, "Mana:", DrawBar(c.Mana(), c.MaxMana(), DefaultBarWidth), c.Mana(), c.MaxMana()))
	box.AddSeparator()
	box.AddLine(fmt.Sprintf("%-*s%d", DefaultLabelWidth, "Strength:", c.Strength()))
	box.AddLine(fmt.Sprintf("%-*s%d", DefaultLabelWidth, "Agility:", c.Agility()))
	box.AddLine(fmt.Sprintf("%-*s%d", DefaultLabelWidth, "Intelligence:", c.Intelligence()))
	box.AddSeparator()
	box.AddLine(fmt.Sprintf("%-*s%d", DefaultLabelWidth, "Gold:", c.Gold()))
	return box.String()
}
