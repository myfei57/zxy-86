package hold

func (t *Tube) Judge(sensorID string, raw float64) (float64, error) {
	t.TempReading = raw
	return raw, nil
}
