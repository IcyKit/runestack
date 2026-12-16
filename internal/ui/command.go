package ui

type Command int

const (
	Exit Command = iota
	Character
	Rest
	Inventory
	Explore
)
