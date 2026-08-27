package console

import "uhtline/internal/ns"

func (p *Plant) RaiseAlarm(severity ns.Severity, message string) {
	p.alarms = append(p.alarms, ns.NewAlarm(severity, message))
}

func (p *Plant) ListAlarms() []ns.Alarm {
	return p.alarms
}
