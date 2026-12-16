package character

import "math"

const (
	StartLevel int = 1
)

type characteristics struct {
	maxHP        int
	maxMana      int
	strength     int
	agility      int
	intelligence int
}

var characterCharacteristics = map[Class]characteristics{
	Warrior: {
		maxHP:        warriorMaxHP,
		maxMana:      warriorMaxMana,
		strength:     15,
		agility:      8,
		intelligence: 5,
	},
	Mage: {
		maxHP:        mageMaxHP,
		maxMana:      mageMaxMana,
		strength:     5,
		agility:      7,
		intelligence: 15,
	},
	Rogue: {
		maxHP:        rogueMaxHP,
		maxMana:      rogueMaxMana,
		strength:     10,
		agility:      15,
		intelligence: 8,
	},
}

func (c *Character) GainXP(amount int) error {
	if amount < 0 {
		return ErrNegativeAmount
	}
	if amount > math.MaxInt-c.xp {
		return ErrXPOverflow
	}
	c.xp += amount
	for c.xp >= c.XPForNextLevel() {
		c.levelUp()
	}
	return nil
}
