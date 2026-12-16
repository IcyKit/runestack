package character

import (
	"strings"
	"terminal-rpg/internal/health"
)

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
