package game

import (
	"bufio"
	"terminal-rpg/internal/character"
	"terminal-rpg/internal/inventory"
)

type GameSnapshot struct {
	Player    character.CharacterSnapshot `json:"player"`
	Inventory inventory.InventorySnapshot `json:"inventory"`
}

func (g *Game) Snapshot() GameSnapshot {
	playerSnap := g.player.Snapshot()
	inventorySnap := g.inventory.Snapshot()
	return GameSnapshot{
		Player:    playerSnap,
		Inventory: inventorySnap,
	}
}

func FromSnapshot(reader *bufio.Reader, snap GameSnapshot) (*Game, error) {
	player, err := character.FromSnapshot(snap.Player)
	if err != nil {
		return nil, err
	}
	invent, err := inventory.FromSnapshot(snap.Inventory)
	if err != nil {
		return nil, err
	}
	return &Game{
		reader:    reader,
		player:    &player,
		inventory: &invent,
	}, nil
}
