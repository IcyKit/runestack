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

func (g *Game) useItem(selectedItem item.Item) error {
	switch selectedItem.Type() {
	case item.HealthPotion:
		if g.player.HP() == g.player.MaxHP() {
			fmt.Println("Your HP is full")
			return nil
		}
		playerHP := g.player.HP()
		err := g.player.Heal(30)
		if err != nil {
			return err
		}
		fmt.Printf("You restored %d HP", g.player.HP()-playerHP)
	case item.ManaPotion:
		fmt.Println("Mana potion")
	case item.Elixir:
		fmt.Println("Elixir")
	default:
		fmt.Println("Unknown")
	}
	return nil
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
			err := g.useItem(item)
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
