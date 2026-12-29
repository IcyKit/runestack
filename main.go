package main

import (
	"bufio"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"terminal-rpg/internal/character"
	"terminal-rpg/internal/game"
	"terminal-rpg/internal/ui"
)

func newGame(reader *bufio.Reader) (*game.Game, error) {
	name, err := ui.ReadName(reader)
	if err != nil {
		return nil, err
	}
	fmt.Println()
	class, err := ui.ReadClass(reader)
	if err != nil {
		return nil, err
	}
	fmt.Println()
	player, err := character.New(name, class)
	if err != nil {
		return nil, err
	}
	return game.New(reader, &player)
}

func continueGame(reader *bufio.Reader) (*game.Game, error) {
	snap, err := game.LoadSnapshot(game.SavePath)
	if err != nil {
		return nil, err
	}
	return game.FromSnapshot(reader, snap)
}

func main() {
	reader := bufio.NewReader(os.Stdin)
	ui.PrintStartText()
	var gm *game.Game

	for {
		fmt.Println(ui.RenderStartMenu())
		fmt.Println()
		startCommand, err := ui.ReadStartCommand(reader)
		if err != nil {
			fmt.Println("error:", err)
			return
		}
		switch startCommand {
		case ui.ExitGame:
			return
		case ui.New:
			gm, err = newGame(reader)
			if err != nil {
				fmt.Println("error:", err)
				return
			}
		case ui.Continue:
			gm, err = continueGame(reader)
			if err != nil {
				if errors.Is(err, fs.ErrNotExist) {
					fmt.Println("no saved game found")
					continue
				}
				fmt.Println("error:", err)
				continue
			}
		}

		if err := gm.Run(); err != nil {
			fmt.Println("error:", err)
			break
		}
		return
	}
}
