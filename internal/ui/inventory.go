package ui

import (
	"fmt"
	"terminal-rpg/internal/inventory"
)

func RenderInventory(inv *inventory.Inventory) string {
	box := NewBox(DefaultCardWidth)
	box.AddLine("INVENTORY")
	box.AddSeparator()
	box.AddLine(fmt.Sprintf("%-*s%d/%d", DefaultLabelWidth, "Slots:", inv.Len(), inv.Capacity()))
	box.AddSeparator()
	if inv.IsEmpty() {
		box.AddLine("Inventory is empty")
	}
	for i, v := range inv.Items() {
		box.AddLine(fmt.Sprintf("[%d] %v", i+1, v.Name()))
	}
	box.AddSeparator()
	box.AddLine("[0] Back")
	return box.String()
}
