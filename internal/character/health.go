package character

const (
	warriorMaxHP int = 150
	mageMaxHP    int = 80
	rogueMaxHP   int = 100
)

func (c *Character) TakeDamage(dmg int) error {
	if dmg < 0 {
		return ErrNegativeAmount
	}
	if dmg == 0 {
		return c.hp.TakeDamage(0)
	}
	finalDamage := max(1, dmg-c.Defense())
	return c.hp.TakeDamage(finalDamage)
}

func (c *Character) Heal(amount int) (int, error) {
	return c.hp.Heal(amount)
}

func (c *Character) IsAlive() bool {
	return c.hp.IsAlive()
}

func (c *Character) HP() int {
	return c.hp.Current()
}

func (c *Character) MaxHP() int {
	return c.hp.Maximum()
}
