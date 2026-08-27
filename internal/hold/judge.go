package hold

import "errors"

// ErrSensorNotMapped is returned when a temperature reading is taken from a
// sensor that is not bound to the hold tube's active channel map. After a
// sensor swap the previously mapped sensor/channel is no longer authoritative;
// judging a raw reading from such a sensor would describe the stale position
// rather than the live one, so the sterilization verdict would disagree with
// the actual product temperature.
var ErrSensorNotMapped = errors.New("temperature sensor is not mapped to the hold tube")

// Judge records a temperature reading for the given sensor and returns the
// value used for the sterilization verdict. The reading is only accepted when
// the sensor is currently mapped onto the hold tube; otherwise the live
// (mapped) sensor position is unaffected and the stale reading is rejected so
// the verdict tracks the actual sterilization effect rather than the old
// sensor's position.
func (t *Tube) Judge(sensorID string, raw float64) (float64, error) {
	if t.Map == nil {
		return 0, ErrSensorNotMapped
	}
	if _, ok := t.Map.Channel(sensorID); !ok {
		return 0, ErrSensorNotMapped
	}
	t.TempReading = raw
	return raw, nil
}
