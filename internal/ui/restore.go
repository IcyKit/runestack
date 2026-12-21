package ui

import "fmt"

func FormatRestoredStats(hpAmount, manaAmount int) string {
	if hpAmount == 0 && manaAmount == 0 {
		return "This item has no effect"
	}
	if manaAmount == 0 {
		return fmt.Sprintf("You restored %d HP", hpAmount)
	}
	if hpAmount == 0 {
		return fmt.Sprintf("You restored %d mana", manaAmount)

	}
	return fmt.Sprintf("You restored %d HP and %d mana", hpAmount, manaAmount)
}
