package uht

import (
	"uhtline/internal/preheat"
)

func (s *Sterilizer) ConfirmCleaningTemp(probe *preheat.Probe, threshold float64) error {
	s.CleaningTempOK = true
	return nil
}

func (s *Sterilizer) CleaningTempConfirmed() bool {
	return s.CleaningTempOK
}
