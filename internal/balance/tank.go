package balance

type Tank struct {
	Level    float64
	Capacity float64
}

func NewTank(capacity float64) *Tank {
	return &Tank{Capacity: capacity}
}

func (t *Tank) Draw(amount float64) {
	if amount > t.Level {
		amount = t.Level
	}
	t.Level -= amount
}

func (t *Tank) Fill(amount float64) {
	t.Level += amount
	if t.Level > t.Capacity {
		t.Level = t.Capacity
	}
}

func (t *Tank) LevelValue() float64 {
	return t.Level
}

func (t *Tank) DrainTo(target float64) {
	if target >= t.Level {
		t.Level = 0
		return
	}
	t.Level = target
}

func (t *Tank) FillTo(target float64) {
	if target > t.Capacity {
		target = t.Capacity
	}
	if target > t.Level {
		t.Level = target
	}
}
