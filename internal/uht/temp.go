package uht

import (
	"errors"

	"uhtline/internal/preheat"
)

var errMissingProbe = errors.New("missing temperature probe")
var errCleaningTempLow = errors.New("cleaning temperature below threshold")

func (s *Sterilizer) ConfirmCleaningTemp(probe *preheat.Probe, threshold float64) error {
	if probe == nil {
		return errMissingProbe
	}
	if probe.Current < threshold {
		s.CleaningTempOK = false
		return errCleaningTempLow
	}
	s.CleaningTempOK = true
	return nil
}

func (s *Sterilizer) CleaningTempConfirmed() bool {
	return s.CleaningTempOK
}
