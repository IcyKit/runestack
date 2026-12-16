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
			fmt.Println(ui.RenderCharacter(g.player))
			fmt.Println()
		case ui.Explore:
			enemyType := enemy.RandomType()
			opponent, err := enemy.New(enemyType)
			if err != nil {
				return err
			}
			if err := g.Battle(opponent); err != nil {
				return err
			}
			if !g.player.IsAlive() {
				fmt.Println("You are dead!")
				return nil
			}
			fmt.Println(ui.RenderRecapCard(g.player, opponent))
			fmt.Println()
		case ui.Rest:
			err := g.player.Rest()
			if err != nil {
				fmt.Println("error:", err)
				break
			}
			fmt.Println("You've rested!")
			fmt.Println()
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
