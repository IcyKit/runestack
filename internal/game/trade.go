package game

import (
	"errors"
	"fmt"
	"terminal-rpg/internal/character"
	"terminal-rpg/internal/inventory"
	"terminal-rpg/internal/item"
	"terminal-rpg/internal/ui"
)

func (g *Game) buyItem(item item.Item) error {
	p := *g.player
	err := p.SpendGold(item.Price())
	if err != nil {
		return err
	}
	err = g.inventory.Add(item)
	if err != nil {
		return err
	}
	*g.player = p
	return nil
}

func (g *Game) sellItem(idx int) error {
	p := *g.player
	selectedItem, err := g.inventory.Get(idx)
	if err != nil {
		return err
	}
	sellPrice := selectedItem.Price() / 2
	err = p.AddGold(int(sellPrice))
	if err != nil {
		return err
	}
	_, err = g.inventory.Remove(idx)
	if err != nil {
		return err
	}
	*g.player = p
	return nil
}

func shopItems() ([]item.Item, error) {
	shopItems := []item.Type{
		item.HealthPotion,
		item.ManaPotion,
		item.Elixir,
		item.IronSword,
		item.LeatherArmor,
	}
	var result []item.Item
	for _, it := range shopItems {
		createdItem, err := item.New(it)
		if err != nil {
			return nil, err
		}
		result = append(result, createdItem)
	}
	return result, nil
}

func (g *Game) showShop() error {
	items, err := shopItems()
	if err != nil {
		return err
	}
	for {
		fmt.Println(ui.RenderShop(items, g.player.Gold()))
		command, err := ui.ReadInventoryChoice(g.reader, len(items))
		if err != nil {
			return err
		}
		if command == 0 {
			return nil
		}
		if err := g.buyItem(items[command-1]); err != nil {
			if errors.Is(err, character.ErrNotEnoughGold) || errors.Is(err, inventory.ErrInventoryFull) {
				fmt.Println(err)
				continue
			}
			return err
		}
	}
}
