package hold

func (t *Tube) ResetLatch() {
	t.LatchEngaged = false
	t.Diverting = false
}

func (t *Tube) DivertingNow() bool {
	return t.Diverting
}
