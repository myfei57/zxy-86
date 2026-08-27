package hold

func (t *Tube) UpdateTemp(value float64) {
	t.TempReading = value
	if value < t.Threshold {
		// 温度掉到阈值以下：接合闩锁，把不合格奶排到旁路。
		t.LatchEngaged = true
		t.Diverting = true
		t.recovered = false
		return
	}
	// 温度恢复达标：释放闩锁，让分流阀回到正向出料，合格奶不再被排走。
	t.LatchEngaged = false
	t.Diverting = false
	t.recovered = true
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
