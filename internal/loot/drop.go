package loot

import (
	"math/rand/v2"
	"terminal-rpg/internal/enemy"
	"terminal-rpg/internal/item"
)

type Drop struct {
	itemType item.Type
	chance   int
}

var lootMap = map[enemy.Type][]Drop{
	enemy.Rat: {
		{
			itemType: item.HealthPotion,
			chance:   20,
		},
	},
	enemy.Goblin: {
		{
			itemType: item.HealthPotion,
			chance:   35,
		},
		{
			itemType: item.ManaPotion,
			chance:   20,
		},
	},
	enemy.Skeleton: {
		{
			itemType: item.HealthPotion,
			chance:   40,
		},
		{
			itemType: item.ManaPotion,
			chance:   30,
		},
		{
			itemType: item.Elixir,
			chance:   10,
		},
	},
}

func (d Drop) roll() bool {
	randNum := rand.IntN(100)
	return d.chance > randNum
}

func Generate(enemyType enemy.Type) []item.Type {
	var result []item.Type
	drops := lootMap[enemyType]
	for _, drop := range drops {
		if drop.roll() {
			result = append(result, drop.itemType)
		}
	}
	return result
}
