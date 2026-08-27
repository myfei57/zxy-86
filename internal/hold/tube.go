package hold

import "uhtline/internal/temp"

type Tube struct {
	TempReading  float64
	Threshold    float64
	LatchEngaged bool
	Diverting    bool
	Gain         float64
	DwellBase    float64
	Map          *temp.Map
	recovered    bool
}

func NewTube(threshold float64) *Tube {
	return &Tube{
		Threshold:    threshold,
		LatchEngaged: true,
		Diverting:    true,
		Gain:         1,
		DwellBase:    10,
		Map:          temp.NewMap(),
	}
}

func (t *Tube) BindSensor(sensor *temp.Sensor, channel string) {
	t.Map.Bind(sensor.ID, channel)
}

func (t *Tube) RefreshMap(m *temp.Map) {
	t.Map = m
}

func (t *Tube) SetGain(gain float64) {
	t.Gain = gain
}
