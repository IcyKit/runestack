package character

const (
	WarriorStartMana int = 30
	MageStartMana    int = 150
	RogueStartMana   int = 60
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
