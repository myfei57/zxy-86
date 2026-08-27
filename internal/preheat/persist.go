package preheat

import (
	"errors"

	"uhtline/internal/store"
)

var ErrTempNotDurable = errors.New("preheat temperature not persisted")

func TempDurable(s *store.Store, sensorID string) bool {
	if s == nil {
		return false
	}
	_, ok := s.ReadFloat("temp/" + sensorID)
	return ok
}

func PersistTemp(s *store.Store, probe *Probe, value float64) error {
	if probe == nil {
		return errors.New("missing temperature probe")
	}
	if s == nil {
		return errors.New("missing store")
	}
	if err := s.WriteFloat("temp/"+probe.SensorID, value); err != nil {
		return err
	}
	probe.Current = value
	probe.Base = value
	probe.Durable = true
	return nil
}
