package hold

import "errors"

var ErrSensorUnbound = errors.New("temperature sensor is not bound in the current map")

func (t *Tube) Judge(sensorID string, raw float64) (float64, error) {
	if t.Map == nil {
		return 0, errors.New("sensor map is missing")
	}
	if _, ok := t.Map.Channel(sensorID); !ok {
		return 0, ErrSensorUnbound
	}
	t.TempReading = raw
	return raw, nil
}
