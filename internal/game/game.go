package game

import (
	"bufio"
	"fmt"
	"terminal-rpg/internal/character"
	"terminal-rpg/internal/combat"
	"terminal-rpg/internal/enemy"
	"terminal-rpg/internal/ui"
)

type Game struct {
	player *character.Character
	reader *bufio.Reader
}

func New(reader *bufio.Reader, player *character.Character) *Game {
	return &Game{
		player: player,
		reader: reader,
	}
}

func (g *Game) Run() error {
	for {
		fmt.Println(ui.RenderMenu())
		fmt.Println()
		command, err := ui.ReadCommand(g.reader)
		if err != nil {
			return err
		}
		switch command {
		case ui.Exit:
			return nil
		case ui.Character:
			g.showCharacter()
		case ui.Explore:
			gameOver, err := g.explore()
			if err != nil {
				return err
			}
			if gameOver {
				return nil
			}
		case ui.Rest:
			g.rest()
		default:
			fmt.Println("В разработке")
		}
	}
}

func (g *Game) Battle(opponent *enemy.Enemy) error {
	if err := combat.Fight(g.player, opponent); err != nil {
		return err
	}
	if g.player.IsAlive() {
		return g.player.ReceiveReward(opponent.XPReward(), opponent.GoldReward())
	}
	return nil
}
