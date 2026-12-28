package game

func (g *GameSnapshot) Validate() error {
	if err := g.Player.Validate(); err != nil {
		return err
	}
	return g.Inventory.Validate()
}
