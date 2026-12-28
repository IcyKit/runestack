package health

import "errors"

var (
	ErrInvalidMaxHP          = errors.New("max hp can't be 0 or less")
	ErrInvalidHealAmount     = errors.New("heal amount can't be less than 0")
	ErrInvalidDamageAmount   = errors.New("damage amount can't be less than 0")
	ErrInvalidIncreaseAmount = errors.New("invalid increase max hp amount")
	ErrDead                  = errors.New("character dead")
	ErrNegativeAmount        = errors.New("amount cannot be negative")
	ErrInvalidHP             = errors.New("invalid HP")
)
