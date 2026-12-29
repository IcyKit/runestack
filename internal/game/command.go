package game

import (
	"errors"
	"fmt"
	"terminal-rpg/internal/character"
	"terminal-rpg/internal/enemy"
	"terminal-rpg/internal/inventory"
	"terminal-rpg/internal/item"
	"terminal-rpg/internal/ui"
)

func (g *Game) showCharacter() error {
	for {
		fmt.Println(ui.RenderCharacter(g.player))
		fmt.Println()
		choice, err := ui.ReadCharacterAction(g.reader)
		if err != nil {
			return err
		}
		var category item.Category
		switch choice {
		case ui.CharacterBack:
			return nil
		case ui.UnequipWeapon:
			category = item.Weapon
		case ui.UnequipArmor:
			category = item.Armor
		default:
			continue
		}

		err = g.unequipItem(category)
		if err != nil {
			if errors.Is(err, character.ErrSlotEmpty) {
				fmt.Println(character.ErrSlotEmpty)
				continue
			}
			if errors.Is(err, inventory.ErrInventoryFull) {
				fmt.Println(inventory.ErrInventoryFull)
				continue
			}
			return err
		}
	}
}

func (g *Game) rest() error {
	p := *g.player
	if p.HP() == p.MaxHP() && p.Mana() == p.MaxMana() {
		return character.ErrStatsFull
	}
	err := p.SpendGold(RestPrice)
	if err != nil {
		return err
	}
	err = p.Rest()
	if err != nil {
		return err
	}
	*g.player = p
	fmt.Println("You've rested!")
	fmt.Println()
	return nil
}

func (g *Game) useItem(selectedItem item.Item) (bool, error) {
	p := *g.player
	effect := selectedItem.Effect()
	healAmount := effect.HealthRestore()
	manaAmount := effect.ManaRestore()
	healRestored, err := p.Heal(healAmount)
	if err != nil {
		return false, err
	}
	manaRestored, err := p.RestoreMana(manaAmount)
	if err != nil {
		return false, err
	}
	msg := ui.FormatRestoredStats(healRestored, manaRestored)
	fmt.Println(msg)
	if healRestored == 0 && manaRestored == 0 {
		return false, nil
	}
	*g.player = p
	return true, nil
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
		idx := choice - 1
		item, err := g.inventory.Get(idx)
		if err != nil {
			return err
		}
		fmt.Println(ui.RenderItem(item))
		action, err := ui.ReadItemAction(g.reader, item.Category())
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
			_, err = g.inventory.Remove(idx)
			if err != nil {
				return err
			}
		case ui.Drop:
			item, err := g.inventory.Remove(idx)
			if err != nil {
				return err
			}
			fmt.Println("You dropped", item.Name())
		case ui.Equip:
			err := g.player.Equip(item)
			if err != nil {
				if errors.Is(err, character.ErrSlotOccupied) {
					fmt.Println(err)
					continue
				}
				return err
			}
			_, err = g.inventory.Remove(idx)
			if err != nil {
				return err
			}
			fmt.Println("You successfully equipped item!")
		case ui.Sell:
			err := g.sellItem(idx)
			if err != nil {
				if errors.Is(err, character.ErrGoldOverflow) {
					fmt.Println(err)
					continue
				}
				return err
			}
			fmt.Printf("You successfully sold %s!\n", item.Name())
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
	loot, err := g.Battle(opponent)
	if err != nil {
		return false, err
	}
	if !g.player.IsAlive() {
		fmt.Println("You are dead!")
		return true, nil
	}
	lvlAfter := g.player.Level()
	fmt.Println(ui.RenderRecapCard(g.player, opponent, loot))
	if lvlAfter > lvlBefore {
		fmt.Println()
		fmt.Println(ui.RenderLevelUpCard(&player, g.player))
	}
	fmt.Println()
	return false, nil
}
