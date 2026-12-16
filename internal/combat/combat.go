package combat

type Fighter interface {
	AttackPower() int
	TakeDamage(dmg int) error
	IsAlive() bool
}

func Attack(attacker, defender Fighter) error {
	if !attacker.IsAlive() || !defender.IsAlive() {
		return ErrDead
	}
	return defender.TakeDamage(attacker.AttackPower())
}

func Round(attacker, defender Fighter) error {
	if err := Attack(attacker, defender); err != nil {
		return err
	}
	if !defender.IsAlive() {
		return nil
	}
	return Attack(defender, attacker)
}

func Fight(attacker, defender Fighter) error {
	for {
		if err := Round(attacker, defender); err != nil {
			return err
		}
		if !attacker.IsAlive() || !defender.IsAlive() {
			return nil
		}
	}
}
