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
	Equip
	Sell
)

func (a ItemAction) String() string {
	switch a {
	case Use:
		return "Use"
	case Drop:
		return "Drop"
	case Sell:
		return "Sell"
	case Back:
		return "Back"
	case Equip:
		return "Equip"
	default:
		return "Unknown"
	}
}

func (action ItemAction) Key() int {
	switch action {
	case Back:
		return 0
	case Use, Equip:
		return 1
	case Drop:
		return 2
	case Sell:
		return 3
	default:
		return 0
	}
}

func primaryAction(category item.Category) ItemAction {
	switch category {
	case item.Weapon,
		item.Armor:
		return Equip
	case item.Consumable:
		return Use
	default:
		return Use
	}
}

func RenderItem(selectedItem item.Item) string {
	mainAction := primaryAction(selectedItem.Category())

	actions := []ItemAction{
		mainAction,
		Drop,
		Sell,
		Back,
	}

	box := NewBox(DefaultCardWidth)
	box.AddLine(selectedItem.Name())
	box.AddSeparator()

	box.AddLine(fmt.Sprintf("%-*s%s", DefaultLabelWidth, "Description:", selectedItem.Description()))
	box.AddLine(fmt.Sprintf("%-*s%d gold", DefaultLabelWidth, "Sell price:", selectedItem.SellPrice()))

	box.AddSeparator()

	switch selectedItem.Category() {
	case item.Consumable:
		healthRestore := selectedItem.Effect().HealthRestore()
		manaRestore := selectedItem.Effect().ManaRestore()
		if healthRestore != 0 {
			box.AddLine(fmt.Sprintf("%-*s+%d HP", DefaultLabelWidth, "Health:", healthRestore))
		}
		if manaRestore != 0 {
			box.AddLine(fmt.Sprintf("%-*s+%d MP", DefaultLabelWidth, "Mana:", manaRestore))
		}
	case item.Weapon:
		dmg := selectedItem.EquipmentStats().Attack()
		box.AddLine(fmt.Sprintf("%-*s+%d", DefaultLabelWidth, "Attack:", dmg))
	case item.Armor:
		defense := selectedItem.EquipmentStats().Defense()
		box.AddLine(fmt.Sprintf("%-*s+%d", DefaultLabelWidth, "Defense:", defense))
	}

	box.AddSeparator()
	for _, action := range actions {
		box.AddLine(fmt.Sprintf("[%d] %s", action.Key(), action))
	}

	return box.String()
}
