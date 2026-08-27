package intake

type Pump struct {
	Running bool
	Rate    float64
}

func (p *Pump) Start() {
	p.Running = true
}

func (p *Pump) Stop() {
	p.Running = false
	p.Rate = 0
}

func (p *Pump) SetRate(rate float64) {
	p.Rate = rate
}
