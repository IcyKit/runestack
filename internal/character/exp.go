package character

import "math"

func (c *Character) GainXP(amount int) error {
	if amount < 0 {
		return ErrNegativeAmount
	}
	if amount > math.MaxInt-c.xp {
		return ErrXPOverflow
	}
	c.xp += amount
	return nil
}
