package item

type Type string

const (
	HealthPotion Type = "health_potion"
	ManaPotion   Type = "mana_potion"
	Elixir       Type = "elixir"
)

type Item struct {
	name        string
	description string
	price       int
	itemType    Type
}

var items = map[Type]Item{
	HealthPotion: {
		name:        "Health Potion",
		price:       15,
		description: "Recover HP",
		itemType:    HealthPotion,
	},
	ManaPotion: {
		name:        "Mana Potion",
		price:       15,
		description: "Recover mana",
		itemType:    ManaPotion,
	},
	Elixir: {
		name:        "Elixir",
		price:       40,
		description: "Recover HP and Mana",
		itemType:    Elixir,
	},
}

func New(itemType Type) (Item, error) {
	item, ok := items[itemType]
	if !ok {
		return Item{}, ErrItemNotFound
	}
	return item, nil
}

func (i Item) Name() string {
	return i.name
}

func (i Item) Description() string {
	return i.description
}

func (i Item) Price() int {
	return i.price
}

func (i Item) Type() Type {
	return i.itemType
}
