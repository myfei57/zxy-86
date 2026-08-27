package balance

type Level struct {
	Value float64
}

func (l *Level) Update(value float64) {
	l.Value = value
}

func (l *Level) Reading() float64 {
	return l.Value
}
