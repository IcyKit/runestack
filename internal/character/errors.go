package character

import "errors"

var (
	ErrCharacterDead    = errors.New("character dead")
	ErrNegativeAmount   = errors.New("amount cannot be negative")
	ErrUnsupportedClass = errors.New("unsupported class")
	ErrUnsupportedName  = errors.New("unsupported name")
	ErrNotEnoughMana    = errors.New("not enough mana")
	ErrNotEnoughGold    = errors.New("not enough gold")
	ErrGoldOverflow     = errors.New("gold overflowed")
	ErrXPOverflow       = errors.New("xp overflowed")
)
