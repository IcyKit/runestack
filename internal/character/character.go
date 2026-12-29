package character

import (
	"strings"
	"terminal-rpg/internal/health"
)

type Class string

const (
	Warrior Class = "Warrior"
	Mage    Class = "Mage"
	Rogue   Class = "Rogue"
)

const NextLevelRate = 100
const MaxNameLength = 19

type Character struct {
	name      string
	class     Class
	level     int
	xp        int
	gold      int
	hp        health.Health
	mana      mana
	equipment Equipment
	attributes
}

func New(name string, class Class) (Character, error) {
	name = strings.TrimSpace(name)
	err := validateName(name)
	if err != nil {
		return Character{}, err
	}
	stats, ok := characterCharacteristics[class]
	if !ok {
		return Character{}, ErrUnsupportedClass
	}
	hp, err := health.New(stats.maxHP)
	if err != nil {
		return Character{}, err
	}
	mana, err := newMana(stats.maxMana)
	if err != nil {
		return Character{}, err
	}
	return Character{
		name:       name,
		class:      class,
		hp:         hp,
		mana:       mana,
		level:      StartLevel,
		attributes: stats.attributes,
	}, nil
}

func (c *Character) Rest() error {
	if _, err := c.Heal(c.MaxHP() * 25 / 100); err != nil {
		return err
	}
	if _, err := c.RestoreMana(c.MaxMana() * 40 / 100); err != nil {
		return err
	}
	return nil
}

func (c *Character) Defense() int {
	armor, equipped := c.Equipment().Armor()
	if !equipped {
		return 0
	}
	return armor.EquipmentStats().Defense()
}
