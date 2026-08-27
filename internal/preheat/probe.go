package preheat

type Probe struct {
	SensorID string
	Current  float64
	Base     float64
	Durable  bool
}

func (p *Probe) Measure(value float64) {
	p.Current = value
}

func (p *Probe) Delta() float64 {
	return p.Current - p.Base
}
