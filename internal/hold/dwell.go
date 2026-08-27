package hold

import "errors"

var ErrStaleGain = errors.New("dwell is computed with a stale flow gain")

func (t *Tube) Dwell(flow float64, expectedGain float64) (float64, error) {
	if t.Gain == 0 {
		return 0, errors.New("flow gain not set")
	}
	if t.Gain != expectedGain {
		return 0, ErrStaleGain
	}
	t.DwellBase = t.DwellBase + flow*t.Gain
	return t.DwellBase, nil
}
