package console

func (p *Plant) AuditReport() map[string]any {
	events := p.recorder.ListEvents(0)
	count := p.recorder.Count()
	summary := p.recorder.Summary()
	recent := p.recorder.Recent("start", 3)
	byKind := p.recorder.ListByKind("shutdown", 2)
	return map[string]any{
		"events":  events,
		"count":   count,
		"summary": summary,
		"recent":  recent,
		"by_kind": byKind,
	}
}
