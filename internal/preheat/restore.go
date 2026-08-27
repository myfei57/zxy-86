package preheat

import "uhtline/internal/store"

func RestoreTemp(s *store.Store, probe *Probe) error {
	if probe == nil || s == nil {
		return ErrTempNotDurable
	}
	value, ok := s.ReadFloat("temp/" + probe.SensorID)
	if !ok {
		return ErrTempNotDurable
	}
	probe.Current = value
	return nil
}
