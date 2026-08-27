package hold

func (t *Tube) Dwell(flow float64, expectedGain float64) (float64, error) {
	t.DwellBase = t.DwellBase + flow*t.Gain
	return t.DwellBase, nil
}
