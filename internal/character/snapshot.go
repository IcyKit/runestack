package character

import (
	"strings"
	"terminal-rpg/internal/health"
	"terminal-rpg/internal/item"
)

type CharacterSnapshot struct {
	Name         string    `json:"name"`
	Class        Class     `json:"class"`
	Level        int       `json:"level"`
	XP           int       `json:"xp"`
	Gold         int       `json:"gold"`
	Strength     int       `json:"strength"`
	Agility      int       `json:"agility"`
	Intelligence int       `json:"intelligence"`
	HP           int       `json:"hp"`
	MaxHP        int       `json:"max_hp"`
	Mana         int       `json:"mana"`
	MaxMana      int       `json:"max_mana"`
	Weapon       item.Type `json:"weapon,omitempty"`
	Armor        item.Type `json:"armor,omitempty"`
}

func (c *Character) Snapshot() CharacterSnapshot {
	snap := CharacterSnapshot{
		Name:         c.Name(),
		Class:        c.Class(),
		Level:        c.Level(),
		XP:           c.XP(),
		Gold:         c.Gold(),
		Strength:     c.Strength(),
		Agility:      c.Agility(),
		Intelligence: c.Intelligence(),
		HP:           c.HP(),
		MaxHP:        c.MaxHP(),
		Mana:         c.Mana(),
		MaxMana:      c.MaxMana(),
	}
	equipment := c.Equipment()
	weapon, isEquipped := equipment.Weapon()
	if isEquipped {
		snap.Weapon = weapon.Type()
	}
	armor, isEquipped := equipment.Armor()
	if isEquipped {
		snap.Armor = armor.Type()
	}
	return snap
}

func FromSnapshot(snap CharacterSnapshot) (Character, error) {
	if err := snap.Validate(); err != nil {
		return Character{}, err
	}
	hp, err := health.FromValues(snap.HP, snap.MaxHP)
	if err != nil {
		return Character{}, err
	}
	mana, err := manaFromValues(snap.Mana, snap.MaxMana)
	if err != nil {
		return Character{}, err
	}
	char := Character{
		name:  strings.TrimSpace(snap.Name),
		class: snap.Class,
		level: snap.Level,
		xp:    snap.XP,
		gold:  snap.Gold,
		hp:    hp,
		mana:  mana,
		attributes: attributes{
			strength:     snap.Strength,
			agility:      snap.Agility,
			intelligence: snap.Intelligence,
		},
	}

	equip := []item.Type{
		snap.Weapon,
		snap.Armor,
	}

	for _, eq := range equip {
		if eq == "" {
			continue
		}
		createdItem, err := item.New(eq)
		if err != nil {
			return Character{}, err
		}
		if err := char.Equip(createdItem); err != nil {
			return Character{}, err
		}
	}
	return char, nil
}
