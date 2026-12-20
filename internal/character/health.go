package character

const (
	warriorMaxHP int = 150
	mageMaxHP    int = 80
	rogueMaxHP   int = 100
)

func (c *Character) TakeDamage(dmg int) error {
	return c.hp.TakeDamage(dmg)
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
