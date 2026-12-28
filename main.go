package main

import (
	"bufio"
	"fmt"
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
	snap, err := game.LoadSnapshot("save.json")
	if err != nil {
		return nil, err
	}
	return game.FromSnapshot(reader, snap)
}

func main() {
	reader := bufio.NewReader(os.Stdin)
	ui.PrintStartText()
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
		gm, err := newGame(reader)
		if err != nil {
			fmt.Println("error:", err)
			return
		}
		if err := gm.Run(); err != nil {
			fmt.Println("error:", err)
			return
		}
	case ui.Continue:
		gm, err := continueGame(reader)
		if err != nil {
			fmt.Println("error:", err)
			return
		}
		if err := gm.Run(); err != nil {
			fmt.Println("error:", err)
			return
		}
	}
}
