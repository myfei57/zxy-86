package audit

func (r *Recorder) ListByKind(kind string, limit int) []Event {
	out := make([]Event, 0)
	for _, event := range r.ListEvents(0) {
		if event.Kind == kind {
			out = append(out, event)
			if limit > 0 && len(out) >= limit {
				break
			}
		}
	}
	return out
}
