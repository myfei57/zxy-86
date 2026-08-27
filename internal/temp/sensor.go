package temp

type Sensor struct {
	ID      string
	Channel string
	Gain    float64
	Offset  float64
}

func NewSensor(id string, channel string) *Sensor {
	return &Sensor{ID: id, Channel: channel, Gain: 1, Offset: 0}
}

func (s *Sensor) Apply(raw float64) float64 {
	return raw*s.Gain + s.Offset
}
