package item

type Effect struct {
	healthRestore int
	manaRestore   int
}

func (e Effect) HealthRestore() int {
	return e.healthRestore
}

func (e Effect) ManaRestore() int {
	return e.manaRestore
}
