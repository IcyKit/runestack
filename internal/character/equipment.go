package character

import "terminal-rpg/internal/item"

type Equipment struct {
	weapon *item.Item
	armor  *item.Item
}

func (c *Character) Equipment() Equipment {
	return c.equipment
}

func (eq Equipment) Weapon() (item.Item, bool) {
	if eq.weapon == nil {
		return item.Item{}, false
	}
	return *eq.weapon, true
}

func (eq Equipment) Armor() (item.Item, bool) {
	if eq.armor == nil {
		return item.Item{}, false
	}
	return *eq.armor, true
}

func (c *Character) Equip(equipmentItem item.Item) error {
	if equipmentItem.Category() == item.Consumable {
		return ErrEquipCategory
	}
	if !c.IsAlive() {
		return ErrCharacterDead
	}

	switch equipmentItem.Category() {
	case item.Armor:
		if c.equipment.armor == nil {
			c.equipment.armor = &equipmentItem
			return nil
		}
		return ErrSlotOccupied
	case item.Weapon:
		if c.equipment.weapon == nil {
			c.equipment.weapon = &equipmentItem
			return nil
		}
		return ErrSlotOccupied
	default:
		return ErrUnsupportedEquip
	}
}

func (c *Character) Unequip(category item.Category) (item.Item, error) {
	if !c.IsAlive() {
		return item.Item{}, ErrCharacterDead
	}
	switch category {
	case item.Weapon:
		equippedItem, ok := c.equipment.Weapon()
		if !ok {
			return equippedItem, ErrSlotEmpty
		}
		c.equipment.weapon = nil
		return equippedItem, nil
	case item.Armor:
		equippedItem, ok := c.equipment.Armor()
		if !ok {
			return equippedItem, ErrSlotEmpty
		}
		c.equipment.armor = nil
		return equippedItem, nil
	default:
		return item.Item{}, ErrUnsupportedEquip
	}
}
