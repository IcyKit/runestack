package character

import "errors"

var (
	ErrCharacterDead     = errors.New("character dead")
	ErrNegativeAmount    = errors.New("amount cannot be negative")
	ErrMaximumOverflow   = errors.New("amount more than maximum stat")
	ErrUnsupportedClass  = errors.New("unsupported class")
	ErrUnsupportedName   = errors.New("unsupported name")
	ErrNotEnoughMana     = errors.New("not enough mana")
	ErrManaOverflow      = errors.New("mana would overflow")
	ErrNotEnoughGold     = errors.New("not enough gold")
	ErrGoldOverflow      = errors.New("gold overflowed")
	ErrXPOverflow        = errors.New("xp overflowed")
	ErrEquipCategory     = errors.New("equip not wearable")
	ErrUnsupportedEquip  = errors.New("unsupported equip category")
	ErrSlotOccupied      = errors.New("slot already occupied")
	ErrSlotEmpty         = errors.New("slot is empty")
	ErrInvalidLevel      = errors.New("invalid level")
	ErrInvalidHP         = errors.New("invalid HP")
	ErrInvalidMana       = errors.New("invalid mana")
	ErrInvalidAttributes = errors.New("invalid attributes")
	ErrInvalidEquip      = errors.New("invalid equipment")
	ErrStatsFull         = errors.New("Your HP and MP are already full")
	ErrNameLen           = errors.New("name is too long")
)
