package character

import (
	"math"
	"strings"
	"terminal-rpg/internal/item"
)

func validateEquipment(itemType item.Type, expectedCategory item.Category) error {
	if itemType != "" {
		createdItem, err := item.New(itemType)
		if err != nil {
			return err
		}
		if createdItem.Category() != expectedCategory {
			return ErrInvalidEquip
		}
	}
	return nil
}

func (c *CharacterSnapshot) Validate() error {
	if strings.TrimSpace(c.Name) == "" {
		return ErrUnsupportedName
	}
	_, ok := characterCharacteristics[c.Class]
	if !ok {
		return ErrUnsupportedClass
	}
	if c.Level < StartLevel || c.Level > math.MaxInt/NextLevelRate {
		return ErrInvalidLevel
	}
	if c.XP < 0 || c.Gold < 0 {
		return ErrNegativeAmount
	}
	if c.XP >= c.Level*NextLevelRate {
		return ErrInvalidLevel
	}
	if c.HP < 1 || c.HP > c.MaxHP || c.MaxHP <= 0 {
		return ErrInvalidHP
	}
	if c.Mana < 0 || c.Mana > c.MaxMana || c.MaxMana < 0 {
		return ErrInvalidMana
	}
	if c.Strength <= 0 || c.Agility <= 0 || c.Intelligence <= 0 {
		return ErrInvalidAttributes
	}

	if err := validateEquipment(c.Weapon, item.Weapon); err != nil {
		return err
	}

	if err := validateEquipment(c.Armor, item.Armor); err != nil {
		return err
	}

	return nil
}
