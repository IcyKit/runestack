package character

func (c *Character) Name() string {
	return c.name
}

func (c *Character) Class() Class {
	return c.class
}

func (c *Character) Level() int {
	return c.level
}

func (c *Character) XP() int {
	return c.xp
}

func (c *Character) HP() int {
	return c.hp
}

func (c *Character) MaxHP() int {
	return c.maxHP
}

func (c *Character) Mana() int {
	return c.mana
}

func (c *Character) MaxMana() int {
	return c.maxMana
}

func (c *Character) Strength() int {
	return c.strength
}

func (c *Character) Agility() int {
	return c.agility
}

func (c *Character) Intelligence() int {
	return c.intelligence
}

func (c *Character) Gold() int {
	return c.gold
}
