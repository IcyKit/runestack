package ui

import "fmt"

const DefaultLabelWidth = 14
const DefaultCardWidth = 35

func PrintStartText() {
	fmt.Println("RuneStack")
	fmt.Println("v0.0.5")
	fmt.Println("Приветствую тебя, странник!")
	fmt.Println("─────────────── ✦ ─────────────────")
	fmt.Println("Когда-то древние руны поддерживали равновесие между мирами, но после Великого Раскола их сила начала угасать.\nКоролевства пали, забытые существа пробудились, а дороги стали опаснее самих подземелий.\nТы начинаешь свой путь обычным странником, которому предстоит найти своё место среди руин погибшей цивилизации.\nСтанешь ли ты её спасителем или причиной окончательной гибели?")
	fmt.Println()
}

func RenderMenu() string {
	box := NewBox(DefaultCardWidth)
	box.AddLine("GAME MENU")
	box.AddSeparator()
	box.AddLine(fmt.Sprintf("[%d] Character", Character))
	box.AddLine(fmt.Sprintf("[%d] Explore", Explore))
	box.AddLine(fmt.Sprintf("[%d] Inventory", Inventory))
	box.AddLine(fmt.Sprintf("[%d] Shop", Shop))
	box.AddLine(fmt.Sprintf("[%d] Rest", Rest))
	box.AddLine(fmt.Sprintf("[%d] Exit", Exit))
	return box.String()
}
