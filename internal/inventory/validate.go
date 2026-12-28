package inventory

import "terminal-rpg/internal/item"

func (i *InventorySnapshot) Validate() error {
	if i.Capacity <= 0 {
		return ErrInvalidCapacity
	}
	if len(i.Items) > i.Capacity {
		return ErrInventoryFull
	}

	for _, v := range i.Items {
		_, err := item.New(v)
		if err != nil {
			return err
		}
	}
	return nil
}
