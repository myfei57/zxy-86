package cip

type Alarm struct {
	Active bool
	Reason string
}

func (a *Alarm) Raise(reason string) {
	a.Active = true
	a.Reason = reason
}

func (a *Alarm) Clear() {
	a.Active = false
	a.Reason = ""
}

func (a *Alarm) ActiveNow() bool {
	return a.Active
}
