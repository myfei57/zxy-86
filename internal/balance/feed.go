package balance

type Feeder struct {
	Running bool
	Rate    float64
}

func (f *Feeder) Start(rate float64) {
	f.Running = true
	f.Rate = rate
}

func (f *Feeder) Stop() {
	f.Running = false
	f.Rate = 0
}

func (f *Feeder) Feeding() bool {
	return f.Running
}
