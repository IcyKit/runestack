package ui

import (
	"fmt"
	"terminal-rpg/internal/character"
	"terminal-rpg/internal/enemy"
	"terminal-rpg/internal/item"
)

type CharacterAction int

const (
	CharacterBack CharacterAction = iota
	UnequipWeapon
	UnequipArmor
)

func (action CharacterAction) String() string {
	switch action {
	case CharacterBack:
		return "Back"
	case UnequipArmor:
		return "Unequip armor"
	case UnequipWeapon:
		return "Unequip weapon"
	default:
		return "Unknown"
	}
}

func equipmentName(selectedItem item.Item, isEquipped bool) string {
	if !isEquipped {
		return "Empty"
	}
	return selectedItem.Name()
}

func RenderCharacter(c *character.Character) string {
	var actions = []CharacterAction{
		UnequipWeapon,
		UnequipArmor,
		CharacterBack,
	}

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
	box.AddLine("EQUIPMENT")
	equipName := equipmentName(c.Equipment().Weapon())
	box.AddLine(fmt.Sprintf("%-*s%s", DefaultLabelWidth, "Weapon:", equipName))
	equipName = equipmentName(c.Equipment().Armor())
	box.AddLine(fmt.Sprintf("%-*s%s", DefaultLabelWidth, "Armor:", equipName))
	box.AddSeparator()
	box.AddLine("COMBAT")
	box.AddLine(fmt.Sprintf("%-*s%d", DefaultLabelWidth, "Attack:", c.AttackPower()))
	box.AddLine(fmt.Sprintf("%-*s%d", DefaultLabelWidth, "Defense:", c.Defense()))
	box.AddSeparator()
	box.AddLine(fmt.Sprintf("%-*s%d", DefaultLabelWidth, "Gold:", c.Gold()))
	box.AddSeparator()
	for _, action := range actions {
		box.AddLine(fmt.Sprintf("[%d] %s", action, action))
	}
	return box.String()
}

func RenderRecapCard(c *character.Character, e *enemy.Enemy, collected []item.Item) string {
	box := NewBox(DefaultCardWidth)
	box.AddLine("VICTORY")
	box.AddSeparator()
	box.AddLine(fmt.Sprintf("%-*s%s", DefaultLabelWidth, "Enemy:", e.Type()))
	box.AddLine(fmt.Sprintf("%-*s%+d", DefaultLabelWidth, "XP gained:", e.XPReward()))
	box.AddLine(fmt.Sprintf("%-*s%+d", DefaultLabelWidth, "Gold gained:", e.GoldReward()))
	box.AddLine(fmt.Sprintf("%-*s%d/%d", DefaultLabelWidth, "HP:", c.HP(), c.MaxHP()))
	if len(collected) != 0 {
		box.AddSeparator()
		box.AddLine("LOOT")
		for _, loot := range collected {
			box.AddLine(fmt.Sprintf("+ %s", loot.Name()))
		}
	}
	return box.String()
}

func RenderLevelUpCard(snapshot, current *character.Character) string {
	box := NewBox(DefaultCardWidth)
	box.AddLine("LEVEL UP!")
	box.AddSeparator()
	box.AddLine(fmt.Sprintf("%-*s%d -> %d", DefaultLabelWidth, "Level:", snapshot.Level(), current.Level()))
	box.AddLine(fmt.Sprintf("%-*s%+d", DefaultLabelWidth, "Max HP:", current.MaxHP()-snapshot.MaxHP()))
	box.AddLine(fmt.Sprintf("%-*s%+d", DefaultLabelWidth, "Max Mana:", current.MaxMana()-snapshot.MaxMana()))
	box.AddLine(fmt.Sprintf("%-*s%+d", DefaultLabelWidth, "Strength:", current.Strength()-snapshot.Strength()))
	box.AddLine(fmt.Sprintf("%-*s%+d", DefaultLabelWidth, "Agility:", current.Agility()-snapshot.Agility()))
	box.AddLine(fmt.Sprintf("%-*s%+d", DefaultLabelWidth, "Intelligence:", current.Intelligence()-snapshot.Intelligence()))
	return box.String()
}
