package character

import (
	"strings"
)

const (
	StartLevel int = 1
)

type characteristics struct {
	class        Class
	hp           int
	maxHP        int
	mana         int
	maxMana      int
	strength     int
	agility      int
	intelligence int
}

type Character struct {
	name  string
	level int
	xp    int
	gold  int
	characteristics
}

func (c *Character) IsAlive() bool {
	return c.hp > 0
}

func New(name string, class Class) (Character, error) {
	name = strings.TrimSpace(name)
	if len(name) == 0 {
		return Character{}, ErrUnsupportedName
	}
	var chars characteristics
	switch {
	case strings.EqualFold(string(Warrior), string(class)):
		chars = characteristics{
			class:        Warrior,
			hp:           warriorStartHP,
			maxHP:        warriorStartHP,
			mana:         WarriorStartMana,
			maxMana:      WarriorStartMana,
			strength:     15,
			agility:      8,
			intelligence: 5,
		}
	case strings.EqualFold(string(Mage), string(class)):
		chars = characteristics{
			class:        Mage,
			hp:           mageStartHP,
			maxHP:        mageStartHP,
			mana:         MageStartMana,
			maxMana:      MageStartMana,
			strength:     5,
			agility:      7,
			intelligence: 15,
		}
	case strings.EqualFold(string(Rogue), string(class)):
		chars = characteristics{
			class:        Rogue,
			hp:           rogueStartHP,
			maxHP:        rogueStartHP,
			mana:         RogueStartMana,
			maxMana:      RogueStartMana,
			strength:     10,
			agility:      15,
			intelligence: 8,
		}
	default:
		return Character{}, ErrUnsupportedClass
	}

	return Character{
		name:            name,
		level:           StartLevel,
		characteristics: chars,
	}, nil

}
