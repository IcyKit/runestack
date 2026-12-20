package game

import (
	"fmt"
	"terminal-rpg/internal/enemy"
	"terminal-rpg/internal/item"
	"terminal-rpg/internal/ui"
)

func (g *Game) showCharacter() {
	fmt.Println(ui.RenderCharacter(g.player))
	fmt.Println()
}

func (g *Game) rest() {
	err := g.player.Rest()
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println("You've rested!")
	fmt.Println()
}

func (g *Game) useItem(selectedItem item.Item) (bool, error) {
	effect := selectedItem.Effect()
	switch selectedItem.Type() {
	case item.HealthPotion:
		healAmount, err := g.player.Heal(effect.HealthRestore())
		if err != nil {
			return false, err
		}
		if healAmount == 0 {
			fmt.Println("Your HP is full")
			return false, nil
		}
		fmt.Printf("You restored %d HP\n", healAmount)
		return true, nil
	case item.ManaPotion:
		restoreAmount, err := g.player.RestoreMana(effect.ManaRestore())
		if err != nil {
			return false, err
		}
		if restoreAmount == 0 {
			fmt.Println("Your Mana is full")
			return false, nil
		}
		fmt.Printf("You restored %d mana\n", restoreAmount)
		return true, nil
	case item.Elixir:
		player := *g.player
		healAmount, err := player.Heal(effect.HealthRestore())
		if err != nil {
			return false, err
		}

		restoreAmount, err := player.RestoreMana(effect.ManaRestore())
		if err != nil {
			return false, err
		}
		if healAmount == 0 && restoreAmount == 0 {
			fmt.Println("Your HP and Mana are full")
			return false, nil
		}
		fmt.Printf("You restored %d HP and %d mana\n", healAmount, restoreAmount)
		*g.player = player
		return true, nil
	default:
		fmt.Println("Unknown")
		return false, nil
	}
}

func (g *Game) showInventory() error {
	fmt.Println()
	for {
		fmt.Println(ui.RenderInventory(g.inventory))
		fmt.Println()
		choice, err := ui.ReadInventoryChoice(g.reader, g.inventory.Len())
		if err != nil {
			return err
		}
		if choice == 0 {
			return nil
		}
		item, err := g.inventory.Get(choice - 1)
		if err != nil {
			return err
		}
		fmt.Println(ui.RenderItem(item))
		action, err := ui.ReadItemAction(g.reader)
		if err != nil {
			return err
		}
		switch action {
		case ui.Back:
			continue
		case ui.Use:
			used, err := g.useItem(item)
			if err != nil {
				return err
			}
			if !used {
				continue
			}
			_, err = g.inventory.Remove(choice - 1)
			if err != nil {
				return err
			}
		case ui.Drop:
			item, err := g.inventory.Remove(choice - 1)
			if err != nil {
				return err
			}
			fmt.Println("You dropped", item.Name())
		}
		fmt.Println()
	}
}

func (g *Game) explore() (bool, error) {
	enemyType := enemy.RandomType()
	opponent, err := enemy.New(enemyType)
	if err != nil {
		return false, err
	}
	player := *g.player
	lvlBefore := player.Level()
	if err := g.Battle(opponent); err != nil {
		return false, err
	}
	if !g.player.IsAlive() {
		fmt.Println("You are dead!")
		return true, nil
	}
	lvlAfter := g.player.Level()
	fmt.Println(ui.RenderRecapCard(g.player, opponent))
	if lvlAfter > lvlBefore {
		fmt.Println()
		fmt.Println(ui.RenderLevelUpCard(&player, g.player))
	}
	fmt.Println()
	return false, nil
}
