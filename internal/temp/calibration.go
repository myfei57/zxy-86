package temp

type Calibration struct {
	Gain   float64
	Offset float64
}

func NewCalibration(gain float64, offset float64) *Calibration {
	return &Calibration{Gain: gain, Offset: offset}
}

func (c *Calibration) Apply(raw float64) float64 {
	return raw*c.Gain + c.Offset
}
