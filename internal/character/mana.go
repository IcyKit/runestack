package character

const (
	warriorMaxMana int = 30
	mageMaxMana    int = 150
	rogueMaxMana   int = 60
)

func (c *Character) SpendMana(amount int) error {
	if amount < 0 {
		return ErrNegativeAmount
	}
	if !c.IsAlive() {
		return ErrCharacterDead
	}
	if amount > c.mana {
		return ErrNotEnoughMana
	}

	c.mana -= amount
	return nil
}

func (c *Character) RestoreMana(amount int) error {
	if amount < 0 {
		return ErrNegativeAmount
	}
	if !c.IsAlive() {
		return ErrCharacterDead
	}

	c.mana += min(c.maxMana-c.mana, amount)
	return nil
}

func (c *Character) Mana() int {
	return c.mana
}

func (c *Character) MaxMana() int {
	return c.maxMana
}
