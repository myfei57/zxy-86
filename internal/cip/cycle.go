package cip

func (w *Wash) Cycle() int {
	if w.Pump == nil || !w.Pump.Running {
		return w.cycle
	}
	w.cycle++
	return w.cycle
}

func (w *Wash) CycleCount() int {
	return w.cycle
}

func (w *Wash) StopPump() {
	if w.Pump != nil {
		w.Pump.Stop()
	}
}

func (w *Wash) CycleInProgress() bool {
	return w.Pump != nil && w.Pump.Running && w.cycle > 0
}
