package hold

type TempSample struct {
	Value float64
	Index int
}

type TubeHistory struct {
	samples    []TempSample
	recoveries int
}

func NewTubeHistory() *TubeHistory {
	return &TubeHistory{}
}

func (h *TubeHistory) Record(value float64, threshold float64) {
	h.samples = append(h.samples, TempSample{Value: value, Index: len(h.samples)})
	if value >= threshold {
		h.recoveries++
	}
}

func (h *TubeHistory) Samples() []TempSample {
	return h.samples
}

func (h *TubeHistory) RecoveryCount() int {
	return h.recoveries
}
