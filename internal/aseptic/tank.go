package aseptic

type Tank struct {
	Level       float64
	Capacity    float64
	Filling     bool
	PressureOK  bool
	AlarmActive bool
	Latch       *Latch
}

func NewTank(capacity float64) *Tank {
	return &Tank{Capacity: capacity, PressureOK: true, Latch: &Latch{}}
}

func (t *Tank) RaisePressureAlarm() {
	t.AlarmActive = true
	t.PressureOK = false
}

func (t *Tank) ClearPressureAlarm() {
	t.AlarmActive = false
	t.PressureOK = true
}

func (t *Tank) PressureOk() bool {
	return t.PressureOK
}

func (t *Tank) LevelReading() float64 {
	return t.Level
}

func (t *Tank) Available() float64 {
	return t.Capacity - t.Level
}
