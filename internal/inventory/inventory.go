package inventory

import (
	"slices"
	"terminal-rpg/internal/item"
)

const DefaultInventoryCapacity = 20

type Inventory struct {
	items    []item.Item
	capacity int
}

func New(capacity int) (Inventory, error) {
	if capacity <= 0 {
		return Inventory{}, ErrInvalidCapacity
	}
	return Inventory{
		items:    make([]item.Item, 0, capacity),
		capacity: capacity,
	}, nil
}

func (i *Inventory) Add(newItem item.Item) error {
	if i.IsFull() {
		return ErrInventoryFull
	}
	i.items = append(i.items, newItem)
	return nil
}

func (i *Inventory) Items() []item.Item {
	return slices.Clone(i.items)
}

func (i *Inventory) Remove(idx int) (item.Item, error) {
	foundItem, err := i.Get(idx)
	if err != nil {
		return item.Item{}, err
	}
	i.items = slices.Delete(i.items, idx, idx+1)
	return foundItem, nil
}

func (i *Inventory) Get(idx int) (item.Item, error) {
	if idx < 0 || idx >= len(i.items) {
		return item.Item{}, ErrInvalidIndex
	}
	return i.items[idx], nil
}

func (i *Inventory) Len() int {
	return len(i.items)
}

func (i *Inventory) Capacity() int {
	return i.capacity
}

func (i *Inventory) IsEmpty() bool {
	return i.Len() == 0
}

func (i *Inventory) IsFull() bool {
	return i.Len() == i.capacity
}
