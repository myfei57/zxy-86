package intake

type Feed struct {
	Flowing bool
	Flow    float64
	Scaled  bool
	Limit   float64
}

func (f *Feed) StartFeed() {
	f.Flowing = true
}

func (f *Feed) StopFeed() {
	f.Flowing = false
	f.Flow = 0
}

func (f *Feed) SetFlow(flow float64) {
	f.Flow = flow
	if f.Flow > 0 {
		f.Scaled = true
	}
}

func (f *Feed) Scale() {
	f.Scaled = true
}

func (f *Feed) SetLimit(limit float64) {
	f.Limit = limit
}

func (f *Feed) WithinLimit() bool {
	return f.Limit <= 0 || f.Flow <= f.Limit
}
