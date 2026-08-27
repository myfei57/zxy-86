package console

import "uhtline/internal/ns"

func (p *Plant) AddEvent(kind string, message string) {
	p.events = append(p.events, ns.NewEvent(kind, message))
}

func (p *Plant) ListEvents() []ns.Event {
	return p.events
}
