package character

func (c *Character) Rest() error {
	if err := c.Heal(c.MaxHP() * 25 / 100); err != nil {
		return err
	}
	if err := c.RestoreMana(c.MaxMana() * 40 / 100); err != nil {
		return err
	}
	return nil
}
