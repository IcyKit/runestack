package game

import (
	"bufio"
	"fmt"
	"terminal-rpg/internal/character"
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
