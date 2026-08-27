package cip

type Pump struct {
	Running bool
}

func (p *Pump) Start() {
	p.Running = true
}

func (p *Pump) Stop() {
	p.Running = false
}

type Wash struct {
	Pump  *Pump
	Latch *Latch
	Alarm *Alarm
	cycle int
}

func NewWash() *Wash {
	return &Wash{Pump: &Pump{}, Latch: &Latch{}, Alarm: &Alarm{}}
}
