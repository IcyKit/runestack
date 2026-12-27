package item

type EquipmentStats struct {
	attack  int
	defense int
}

func (eq EquipmentStats) Attack() int {
	return eq.attack
}

func (eq EquipmentStats) Defense() int {
	return eq.defense
}
