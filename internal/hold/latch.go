package hold

func (t *Tube) UpdateTemp(value float64) {
	t.TempReading = value
	if value >= t.Threshold {
		t.LatchEngaged = false
		t.Diverting = false
		t.recovered = true
		return
	}
	t.LatchEngaged = true
	t.Diverting = true
	t.recovered = false
}

func (t *Tube) LatchEngagedNow() bool {
	return t.LatchEngaged
}

func (t *Tube) Recovered() bool {
	return t.recovered
}

func (t *Tube) TempNormal() bool {
	return t.TempReading >= t.Threshold
}
