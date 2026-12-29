package ui

import (
	"fmt"
)

func ClearScreen() {
	fmt.Print("\033[2J\033[H")
}

func DrawMainScreen(restPrice int) {
	ClearScreen()
	fmt.Println(RenderMenu(restPrice))
	fmt.Println()
}
