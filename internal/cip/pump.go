package cip

import (
	"errors"
)

var ErrCleaningTempNotConfirmed = errors.New("cleaning temperature not confirmed")

type TempGate interface {
	CleaningTempConfirmed() bool
}

func (w *Wash) StartPump(gate TempGate) error {
	if w.Pump == nil {
		return errors.New("missing CIP pump")
	}
	if gate == nil || !gate.CleaningTempConfirmed() {
		return ErrCleaningTempNotConfirmed
	}
	w.Pump.Start()
	return nil
}

func (w *Wash) RewashPump(gate TempGate) error {
	if w.Pump == nil {
		return errors.New("missing CIP pump")
	}
	if gate == nil || !gate.CleaningTempConfirmed() {
		return ErrCleaningTempNotConfirmed
	}
	w.Pump.Start()
	return nil
}
