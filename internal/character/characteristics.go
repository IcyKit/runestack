package character

import (
	"terminal-rpg/internal/safemath"
)

const (
	StartLevel int = 1
)

type attributes struct {
	strength     int
	agility      int
	intelligence int
}

type statGrowth struct {
	attributes
	maxHP   int
	maxMana int
}

type characteristics struct {
	attributes
	maxHP   int
	maxMana int
}

var charsStatGrowth = map[Class]statGrowth{
	Warrior: {
		attributes: attributes{
			strength:     3,
			agility:      2,
			intelligence: 1,
		},
		maxHP:   20,
		maxMana: 5,
	},
	Mage: {
		attributes: attributes{
			strength:     1,
			agility:      1,
			intelligence: 3,
		},
		maxHP:   10,
		maxMana: 20,
	},
	Rogue: {
		attributes: attributes{
			strength:     2,
			agility:      3,
			intelligence: 1,
		},
		maxHP:   15,
		maxMana: 10,
	},
}

var characterCharacteristics = map[Class]characteristics{
	Warrior: {
		maxHP:   warriorMaxHP,
		maxMana: warriorMaxMana,
		attributes: attributes{
			strength:     15,
			agility:      8,
			intelligence: 5,
		},
	},
	Mage: {
		maxHP:   mageMaxHP,
		maxMana: mageMaxMana,
		attributes: attributes{
			strength:     5,
			agility:      7,
			intelligence: 15,
		},
	},
	Rogue: {
		maxHP:   rogueMaxHP,
		maxMana: rogueMaxMana,
		attributes: attributes{
			strength:     10,
			agility:      15,
			intelligence: 8,
		},
	},
}

func (c *Character) GainXP(amount int) error {
	char := *c
	if amount < 0 {
		return ErrNegativeAmount
	}
	if safemath.WouldOverflow(amount, char.xp) {
		return ErrXPOverflow
	}
	char.xp += amount
	for char.xp >= char.XPForNextLevel() {
		if err := char.levelUp(); err != nil {
			return err
		}
	}
	*c = char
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

func (c *Character) levelUp() error {
	if c.xp < c.XPForNextLevel() {
		return nil
	}
	growth := charsStatGrowth[c.class]
	if err := c.hp.IncreaseMaximum(growth.maxHP); err != nil {
		return err
	}
	if err := c.mana.increaseMaximum(growth.maxMana); err != nil {
		return err
	}
	c.xp -= c.XPForNextLevel()
	c.strength += growth.strength
	c.agility += growth.agility
	c.intelligence += growth.intelligence
	c.level++

	return nil
}

func (c *Character) baseDamageAttribute() int {
	switch c.class {
	case Warrior:
		return c.strength
	case Mage:
		return c.intelligence
	case Rogue:
		return c.agility
	default:
		return 0
	}
}
