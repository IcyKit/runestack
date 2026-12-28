package character

import (
	"terminal-rpg/internal/safemath"
)

const (
	warriorMaxMana int = 30
	mageMaxMana    int = 150
	rogueMaxMana   int = 60
)

type mana struct {
	current int
	maximum int
}

func newMana(maxMana int) (mana, error) {
	if maxMana < 0 {
		return mana{}, ErrNegativeAmount
	}
	return mana{
		current: maxMana,
		maximum: maxMana,
	}, nil
}

func (m *mana) spend(amount int) error {
	if amount < 0 {
		return ErrNegativeAmount
	}
	if m.current < amount {
		return ErrNotEnoughMana
	}
	m.current -= amount
	return nil
}

func (m *mana) restore(amount int) (int, error) {
	if amount < 0 {
		return 0, ErrNegativeAmount
	}
	restoreAmount := min(amount, m.maximum-m.current)
	m.current += restoreAmount
	return restoreAmount, nil
}

func (m *mana) increaseMaximum(amount int) error {
	if amount < 0 {
		return ErrNegativeAmount
	}
	if safemath.WouldOverflow(amount, m.maximum) {
		return ErrManaOverflow
	}
	m.maximum += amount
	return nil
}

func (c *Character) SpendMana(amount int) error {
	if !c.IsAlive() {
		return ErrCharacterDead
	}
	return c.mana.spend(amount)
}

func (c *Character) RestoreMana(amount int) (int, error) {
	if !c.IsAlive() {
		return 0, ErrCharacterDead
	}
	return c.mana.restore(amount)
}

func (c *Character) Mana() int {
	return c.mana.current
}

func (c *Character) MaxMana() int {
	return c.mana.maximum
}

func manaFromValues(currMana, maxMana int) (mana, error) {
	if currMana > maxMana || currMana < 0 || maxMana < 0 {
		return mana{}, ErrInvalidMana
	}
	return mana{
		current: currMana,
		maximum: maxMana,
	}, nil
}
