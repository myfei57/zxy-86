package uht

import (
	"errors"

	"uhtline/internal/preheat"
)

var ErrCleaningTempBelowThreshold = errors.New("cleaning temperature below threshold")

func (s *Sterilizer) ConfirmCleaningTemp(probe *preheat.Probe, threshold float64) error {
	if probe == nil {
		return errors.New("missing cleaning temperature probe")
	}
	if probe.Current < threshold {
		return ErrCleaningTempBelowThreshold
	}
	s.CleaningTempOK = true
	return nil
}

func (s *Sterilizer) CleaningTempConfirmed() bool {
	return s.CleaningTempOK
}
