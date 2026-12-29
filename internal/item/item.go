package item

type Type string

const (
	HealthPotion Type = "health_potion"
	ManaPotion   Type = "mana_potion"
	Elixir       Type = "elixir"
	IronSword    Type = "iron_sword"
	LeatherArmor Type = "leather_armor"
)

type Category string

const (
	Consumable Category = "consumable"
	Weapon     Category = "weapon"
	Armor      Category = "armor"
)

type Item struct {
	name           string
	description    string
	price          int
	itemType       Type
	effect         Effect
	category       Category
	equipmentStats EquipmentStats
}

var items = map[Type]Item{
	HealthPotion: {
		name:        "Health Potion",
		price:       15,
		description: "Recover HP",
		itemType:    HealthPotion,
		effect: Effect{
			healthRestore: 30,
		},
		category: Consumable,
	},
	ManaPotion: {
		name:        "Mana Potion",
		price:       15,
		description: "Recover mana",
		itemType:    ManaPotion,
		effect: Effect{
			manaRestore: 30,
		},
		category: Consumable,
	},
	Elixir: {
		name:        "Elixir",
		price:       25,
		description: "Recover HP and Mana",
		itemType:    Elixir,
		effect: Effect{
			healthRestore: 30,
			manaRestore:   30,
		},
		category: Consumable,
	},
	IronSword: {
		name:        "Iron Sword",
		price:       50,
		description: "Basic iron sword",
		itemType:    IronSword,
		equipmentStats: EquipmentStats{
			attack: 5,
		},
		category: Weapon,
	},
	LeatherArmor: {
		name:        "Leather Armor",
		price:       40,
		description: "Armor made from leather",
		itemType:    LeatherArmor,
		equipmentStats: EquipmentStats{
			defense: 3,
		},
		category: Armor,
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

func (i Item) SellPrice() int {
	return i.price / 2
}

func (i Item) Type() Type {
	return i.itemType
}

func (i Item) Effect() Effect {
	return i.effect
}

func (i Item) Category() Category {
	return i.category
}

func (i Item) EquipmentStats() EquipmentStats {
	return i.equipmentStats
}
