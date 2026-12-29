package ui

import "fmt"

const DefaultLabelWidth = 14
const DefaultCardWidth = 35

type StartCommand int

const (
	ExitGame StartCommand = iota
	New
	Continue
)

func PrintStartText() {
	fmt.Println()
	fmt.Println("RuneStack")
	fmt.Println("v1.0.0")
	fmt.Println()
	fmt.Println("Приветствую тебя, странник!")
	fmt.Println("─────────────── ✦ ─────────────────")
	fmt.Println("Когда-то древние руны поддерживали равновесие между мирами, но после Великого Раскола их сила начала угасать.\nКоролевства пали, забытые существа пробудились, а дороги стали опаснее самих подземелий.\nТы начинаешь свой путь обычным странником, которому предстоит найти своё место среди руин погибшей цивилизации.\nСтанешь ли ты её спасителем или причиной окончательной гибели?")
	fmt.Println()
}

func RenderMenu(restPrice int) string {
	box := NewBox(DefaultCardWidth)
	box.AddLine("GAME MENU")
	box.AddSeparator()
	box.AddLine(fmt.Sprintf("[%d] Character", Character))
	box.AddLine(fmt.Sprintf("[%d] Explore", Explore))
	box.AddLine(fmt.Sprintf("[%d] Inventory", Inventory))
	box.AddLine(fmt.Sprintf("[%d] Shop", Shop))
	box.AddLine(fmt.Sprintf("[%d] Rest (%d gold)", Rest, restPrice))
	box.AddLine(fmt.Sprintf("[%d] Save", Save))
	box.AddLine(fmt.Sprintf("[%d] Exit", Exit))
	return box.String()
}

func RenderStartMenu() string {
	box := NewBox(DefaultCardWidth)
	box.AddLine("RuneStack")
	box.AddSeparator()
	box.AddLine(fmt.Sprintf("[%d] New Game", New))
	box.AddLine(fmt.Sprintf("[%d] Continue", Continue))
	box.AddLine(fmt.Sprintf("[%d] Exit", ExitGame))
	return box.String()
}
