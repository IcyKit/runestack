package game

import (
	"bufio"
	"errors"
	"fmt"
	"terminal-rpg/internal/character"
	"terminal-rpg/internal/combat"
	"terminal-rpg/internal/enemy"
	"terminal-rpg/internal/inventory"
	"terminal-rpg/internal/item"
	"terminal-rpg/internal/loot"
	"terminal-rpg/internal/ui"
)

const SavePath = "save.json"

const RestPrice = 20

type Game struct {
	player    *character.Character
	reader    *bufio.Reader
	inventory *inventory.Inventory
}

func New(reader *bufio.Reader, player *character.Character) (*Game, error) {
	gameInventory, err := inventory.New(inventory.DefaultInventoryCapacity)
	if err != nil {
		return nil, err
	}
	game := &Game{
		player:    player,
		reader:    reader,
		inventory: &gameInventory,
	}
	if err := game.giveStarterItems(); err != nil {
		return nil, err
	}
	return game, nil
}

func (g *Game) giveStarterItems() error {
	startItems := []item.Type{
		item.HealthPotion,
		item.HealthPotion,
		item.ManaPotion,
		item.Elixir,
		item.IronSword,
		item.LeatherArmor,
	}
	for _, itemType := range startItems {
		createdItem, err := item.New(itemType)
		if err != nil {
			return err
		}
		err = g.inventory.Add(createdItem)
		if err != nil {
			return err
		}
	}
	return nil
}

func (g *Game) Run() error {
	ui.DrawMainScreen(RestPrice)
	for {
		command, err := ui.ReadCommand(g.reader)
		if err != nil {
			return err
		}
		ui.DrawMainScreen(RestPrice)
		switch command {
		case ui.Exit:
			return nil
		case ui.Character:
			err := g.showCharacter()
			if err != nil {
				return err
			}
		case ui.Explore:
			gameOver, err := g.explore()
			if err != nil {
				return err
			}
			if gameOver {
				return nil
			}
		case ui.Rest:
			err := g.rest()
			if err != nil {
				if errors.Is(err, character.ErrStatsFull) || errors.Is(err, character.ErrNotEnoughGold) {
					fmt.Println("error:", err)
					continue
				}
				return err
			}
		case ui.Save:
			if err := g.Save(SavePath); err != nil {
				fmt.Println("error while saving game:", err)
				continue
			}
			fmt.Println("Game saved")
		case ui.Inventory:
			err := g.showInventory()
			if err != nil {
				return err
			}
		case ui.Shop:
			err := g.showShop()
			if err != nil {
				return err
			}
		default:
			fmt.Println("В разработке")
		}
	}
}

func (g *Game) Battle(opponent *enemy.Enemy) ([]item.Item, error) {
	if err := combat.Fight(g.player, opponent); err != nil {
		return nil, err
	}
	if !g.player.IsAlive() {
		return nil, nil
	}
	if err := g.player.ReceiveReward(opponent.XPReward(), opponent.GoldReward()); err != nil {
		return nil, err
	}
	return g.collectLoot(opponent.Type())

}

func (g *Game) collectLoot(enemyType enemy.Type) ([]item.Item, error) {
	looted := loot.Generate(enemyType)
	var collected []item.Item
	for _, itemType := range looted {
		newItem, err := item.New(itemType)
		if err != nil {
			return collected, err
		}
		err = g.inventory.Add(newItem)
		if err != nil {
			if errors.Is(err, inventory.ErrInventoryFull) {
				break
			}
			return collected, err
		}
		collected = append(collected, newItem)
	}
	return collected, nil
}

func (g *Game) unequipItem(category item.Category) error {
	p := *g.player
	unequippedItem, err := p.Unequip(category)
	if err != nil {
		return err
	}
	err = g.inventory.Add(unequippedItem)
	if err != nil {
		return err
	}
	*g.player = p
	return nil
}
