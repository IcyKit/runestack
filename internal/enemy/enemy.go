package enemy

import (
	"maps"
	"math/rand/v2"
	"slices"
	"terminal-rpg/internal/health"
)

type Type string

const (
	Rat      Type = "Rat"
	Goblin   Type = "Goblin"
	Skeleton Type = "Skeleton"
)

var enemyCharacteristics = map[Type]startCharacteristics{
	Rat: {
		maxHP:      30,
		strength:   3,
		agility:    8,
		xpReward:   10,
		goldReward: 5,
	},
	Goblin: {
		maxHP:      60,
		strength:   7,
		agility:    10,
		xpReward:   25,
		goldReward: 15,
	},
	Skeleton: {
		maxHP:      100,
		strength:   12,
		agility:    5,
		xpReward:   50,
		goldReward: 30,
	},
}

type Enemy struct {
	enemyType            Type
	hp                   health.Health
	startCharacteristics startCharacteristics
}

type startCharacteristics struct {
	maxHP      int
	strength   int
	agility    int
	xpReward   int
	goldReward int
}

func New(enemyType Type) (*Enemy, error) {
	stats, ok := enemyCharacteristics[enemyType]
	if !ok {
		return nil, ErrUnsupportedEnemyType
	}

	hp, err := health.New(stats.maxHP)
	if err != nil {
		return nil, err
	}
	return &Enemy{
		enemyType:            enemyType,
		hp:                   hp,
		startCharacteristics: stats,
	}, nil
}

func (e *Enemy) TakeDamage(dmg int) error {
	return e.hp.TakeDamage(dmg)
}

func (e *Enemy) IsAlive() bool {
	return e.hp.IsAlive()
}

func (e *Enemy) HP() int {
	return e.hp.Current()
}

func (e *Enemy) MaxHP() int {
	return e.hp.Maximum()
}

func (e *Enemy) AttackPower() int {
	return e.startCharacteristics.strength
}

func (e *Enemy) XPReward() int {
	return e.startCharacteristics.xpReward
}

func (e *Enemy) GoldReward() int {
	return e.startCharacteristics.goldReward
}

func (e *Enemy) Type() Type {
	return e.enemyType
}

// Возвращает рандомный тип противника
func RandomType() Type {
	types := slices.Collect(maps.Keys(enemyCharacteristics))
	num := rand.IntN(len(types))
	return types[num]
}
