package ui

type Command int

const (
	Exit Command = iota
	Character
	Explore
	Inventory
	Rest
)
