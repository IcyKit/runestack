package inventory

import "terminal-rpg/internal/item"

type InventorySnapshot struct {
	Items    []item.Type `json:"items"`
	Capacity int         `json:"capacity"`
}

func (i *Inventory) Snapshot() InventorySnapshot {
	itemsType := make([]item.Type, 0, i.Len())
	for _, item := range i.items {
		itemsType = append(itemsType, item.Type())
	}
	return InventorySnapshot{
		Items:    itemsType,
		Capacity: i.Capacity(),
	}
}

func FromSnapshot(snap InventorySnapshot) (Inventory, error) {
	if err := snap.Validate(); err != nil {
		return Inventory{}, err
	}
	items := make([]item.Item, 0, len(snap.Items))
	for _, it := range snap.Items {
		createdItem, err := item.New(it)
		if err != nil {
			return Inventory{}, err
		}
		items = append(items, createdItem)
	}

	return Inventory{
		items:    items,
		capacity: snap.Capacity,
	}, nil
}
