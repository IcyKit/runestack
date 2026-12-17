package game

import (
	"fmt"
	"terminal-rpg/internal/enemy"
	"terminal-rpg/internal/ui"
)

func (g *Game) showCharacter() {
	fmt.Println(ui.RenderCharacter(g.player))
	fmt.Println()
}

func (g *Game) rest() {
	err := g.player.Rest()
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println("You've rested!")
	fmt.Println()
}

func (g *Game) showInventory() {
	fmt.Println(ui.RenderInventory(g.inventory))
	fmt.Println()
}

func (g *Game) explore() (bool, error) {
	enemyType := enemy.RandomType()
	opponent, err := enemy.New(enemyType)
	if err != nil {
		return false, err
	}
	player := *g.player
	lvlBefore := player.Level()
	if err := g.Battle(opponent); err != nil {
		return false, err
	}
	if !g.player.IsAlive() {
		fmt.Println("You are dead!")
		return true, nil
	}
	lvlAfter := g.player.Level()
	fmt.Println(ui.RenderRecapCard(g.player, opponent))
	if lvlAfter > lvlBefore {
		fmt.Println()
		fmt.Println(ui.RenderLevelUpCard(&player, g.player))
	}
	fmt.Println()
	return false, nil
}
