package ui

import (
	"fmt"
)

func ClearScreen() {
	fmt.Print("\033[2J\033[H")
}

func DrawMainScreen() {
	ClearScreen()
	fmt.Println(RenderMenu())
	fmt.Println()
}
