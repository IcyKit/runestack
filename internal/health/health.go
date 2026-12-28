package health

import (
	"terminal-rpg/internal/safemath"
)

type Health struct {
	current int
	maximum int
}

func New(maxHP int) (Health, error) {
	if maxHP <= 0 {
		return Health{}, ErrInvalidMaxHP
	}
	return Health{
		current: maxHP,
		maximum: maxHP,
	}, nil
}

func (h *Health) Current() int {
	return h.current
}

func (h *Health) Maximum() int {
	return h.maximum
}

func (h *Health) IsAlive() bool {
	return h.current > 0
}

func (h *Health) TakeDamage(dmg int) error {
	if dmg < 0 {
		return ErrInvalidDamageAmount
	}
	if !h.IsAlive() {
		return ErrDead
	}
	h.current = max(0, h.current-dmg)
	return nil
}

func (h *Health) Heal(amount int) (int, error) {
	if amount < 0 {
		return 0, ErrInvalidHealAmount
	}
	if !h.IsAlive() {
		return 0, ErrDead
	}

	healAmount := min(h.maximum-h.current, amount)
	h.current += healAmount
	return healAmount, nil
}

func (h *Health) IncreaseMaximum(amount int) error {
	if amount < 0 {
		return ErrNegativeAmount
	}
	if safemath.WouldOverflow(amount, h.maximum) {
		return ErrInvalidIncreaseAmount
	}
	h.maximum += amount
	return nil
}

func FromValues(HP, maxHP int) (Health, error) {
	if HP > maxHP || HP < 0 || maxHP <= 0 {
		return Health{}, ErrInvalidHP
	}
	return Health{
		current: HP,
		maximum: maxHP,
	}, nil
}
