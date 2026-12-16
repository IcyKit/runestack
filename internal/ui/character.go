package ui

import (
	"fmt"
	"terminal-rpg/internal/character"
	"terminal-rpg/internal/enemy"
)

func RenderCharacter(c *character.Character) string {
	box := NewBox(DefaultCardWidth)
	box.AddLine(fmt.Sprintf("%-*s%s", DefaultLabelWidth, "Name:", c.Name()))
	box.AddLine(fmt.Sprintf("%-*s%s", DefaultLabelWidth, "Class:", c.Class()))
	box.AddLine(fmt.Sprintf("%-*s%d", DefaultLabelWidth, "Level:", c.Level()))
	box.AddLine(fmt.Sprintf("%-*s%s %d/%d", DefaultLabelWidth, "XP:", DrawBar(c.XP(), c.XPForNextLevel(), DefaultBarWidth), c.XP(), c.XPForNextLevel()))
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

func RenderRecapCard(c *character.Character, e *enemy.Enemy) string {
	box := NewBox(DefaultCardWidth)
	box.AddLine("VICTORY")
	box.AddSeparator()
	box.AddLine(fmt.Sprintf("%-*s%s", DefaultLabelWidth, "Enemy:", e.Type()))
	box.AddLine(fmt.Sprintf("%-*s%+d", DefaultLabelWidth, "XP gained:", e.XPReward()))
	box.AddLine(fmt.Sprintf("%-*s%+d", DefaultLabelWidth, "Gold gained:", e.GoldReward()))
	box.AddLine(fmt.Sprintf("%-*s%d/%d", DefaultLabelWidth, "HP:", c.HP(), c.MaxHP()))
	return box.String()
}
