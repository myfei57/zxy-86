package aseptic

type Latch struct {
	Engaged bool
}

func (l *Latch) Engage() {
	l.Engaged = true
}

func (l *Latch) Release() {
	l.Engaged = false
}

func (l *Latch) EngagedState() bool {
	return l.Engaged
}

func (l *Latch) FollowPressure(alarmActive bool) {
	if alarmActive {
		l.Engaged = true
		return
	}
	l.Engaged = false
}
