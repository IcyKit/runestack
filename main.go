package main

import (
	"bufio"
	"fmt"
	"os"
	"terminal-rpg/internal/character"
	"terminal-rpg/internal/game"
	"terminal-rpg/internal/ui"
)

func main() {
	ui.PrintStartText()

	reader := bufio.NewReader(os.Stdin)

	name, err := ui.ReadName(reader)
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println()

	class, err := ui.ReadClass(reader)
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println()

	player, err := character.New(name, class)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	gm, err := game.New(reader, &player)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	err = gm.Run()
	if err != nil {
		fmt.Println("error:", err)
		return
	}
}
