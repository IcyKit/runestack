package character

import "math"

func (c *Character) SpendGold(amount int) error {
	if amount < 0 {
		return ErrNegativeAmount
	}
	if amount > c.gold {
		return ErrNotEnoughGold
	}

	c.gold -= amount
	return nil
}

func (c *Character) AddGold(amount int) error {
	if amount < 0 {
		return ErrNegativeAmount
	}
	if amount > math.MaxInt-c.gold {
		return ErrGoldOverflow
	}
	c.gold += amount
	return nil
}
