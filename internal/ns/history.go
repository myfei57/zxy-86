package ns

type History struct {
	items []Reading
	limit int
}

func NewHistory(limit int) *History {
	if limit <= 0 {
		limit = 64
	}
	return &History{limit: limit}
}

func (h *History) Add(sensor string, value float64) {
	h.items = append(h.items, Reading{Sensor: sensor, Value: value})
	if len(h.items) > h.limit {
		h.items = h.items[len(h.items)-h.limit:]
	}
}

func (h *History) Count() int {
	return len(h.items)
}

func (h *History) Latest() (Reading, bool) {
	if len(h.items) == 0 {
		return Reading{}, false
	}
	return h.items[len(h.items)-1], true
}

func (h *History) Snapshot() []Reading {
	out := make([]Reading, len(h.items))
	copy(out, h.items)
	return out
}
