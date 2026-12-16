package character

const (
	warriorStartHP int = 150
	mageStartHP    int = 80
	rogueStartHP   int = 100
)

func (c *Character) TakeDamage(dmg int) error {
	if dmg < 0 {
		return ErrNegativeAmount
	}
	if !c.IsAlive() {
		return ErrCharacterDead
	}
	if c.hp < dmg {
		c.hp = 0
		return nil
	}

	c.hp -= dmg
	return nil
}

func (c *Character) Heal(amount int) error {
	if amount < 0 {
		return ErrNegativeAmount
	}
	if !c.IsAlive() {
		return ErrCharacterDead
	}

	c.hp += min(c.maxHP-c.hp, amount)
	return nil
}
