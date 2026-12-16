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

type Character struct {
	name  string
	class Class
	level int
	xp    int
	gold  int
	hp    health.Health
	mana  int
	characteristics
}

func New(name string, class Class) (Character, error) {
	name = strings.TrimSpace(name)
	if len(name) == 0 {
		return Character{}, ErrUnsupportedName
	}
	stats, ok := characterCharacteristics[class]
	if !ok {
		return Character{}, ErrUnsupportedClass
	}
	hp, err := health.New(stats.maxHP)
	if err != nil {
		return Character{}, err
	}
	return Character{
		name:            name,
		class:           class,
		hp:              hp,
		mana:            stats.maxMana,
		level:           StartLevel,
		characteristics: stats,
	}, nil
}

func (c *Character) Rest() error {
	if err := c.Heal(c.MaxHP() * 25 / 100); err != nil {
		return err
	}
	if err := c.RestoreMana(c.MaxMana() * 40 / 100); err != nil {
		return err
	}
	return nil
}

func (c *Character) ReceiveReward(exp, gold int) error {
	char := *c
	if err := char.GainXP(exp); err != nil {
		return err
	}
	if err := char.AddGold(gold); err != nil {
		return err
	}
	*c = char
	return nil
}

func (c *Character) XPForNextLevel() int {
	return c.level * NextLevelRate
}

func (c *Character) levelUp() {
	if c.xp >= c.XPForNextLevel() {
		c.xp -= c.XPForNextLevel()
		c.level++
	}
}
