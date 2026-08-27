package uht

import (
	"errors"

	"uhtline/internal/ns"
	"uhtline/internal/preheat"
	"uhtline/internal/store"
)

var ErrTempNotDurable = errors.New("preheat temperature must be persisted before ramp")
var errPreheatTooLow = errors.New("persisted preheat temperature below minimum")

func (s *Sterilizer) Ramp(probe *preheat.Probe, st *store.Store, target float64) error {
	if probe == nil || st == nil {
		return errors.New("missing probe or store")
	}
	if !probe.Durable || !preheat.TempDurable(st, probe.SensorID) {
		return ErrTempNotDurable
	}
	baseline, ok := st.ReadFloat("temp/" + probe.SensorID)
	if !ok {
		return ErrTempNotDurable
	}
	if baseline < PreheatMinimum {
		return errPreheatTooLow
	}
	s.PreheatBase = baseline
	s.RampTemp = target
	s.Target = target
	s.State = ns.StateHeating
	return nil
}
