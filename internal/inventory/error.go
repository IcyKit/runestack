package inventory

import "errors"

var (
	ErrInvalidCapacity = errors.New("capacity can't be 0 or less")
	ErrInventoryFull   = errors.New("inventory full")
	ErrInvalidIndex    = errors.New("invalid inventory index")
)
