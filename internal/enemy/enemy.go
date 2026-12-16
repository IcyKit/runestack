package enemy

import "terminal-rpg/internal/health"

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
	err := e.hp.TakeDamage(dmg)
	if err != nil {
		return err
	}
	return nil
}

func (e *Enemy) IsAlive() bool {
	return e.hp.IsAlive()
}

func (e *Enemy) HP() int {
	return e.hp.Current()
}

func (e *Enemy) MaxHP() int {
	return e.MaxHP()
}
