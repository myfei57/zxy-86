package uht

import (
	"errors"

	"uhtline/internal/ns"
)

var ErrSterilizationNotConfirmed = errors.New("sterilization not confirmed")

func (s *Sterilizer) Confirm() error {
	if s.RampTemp < SterilizationTemp {
		return ErrSterilizationNotConfirmed
	}
	s.Confirmed = true
	s.State = ns.StateSterilizing
	return nil
}

func (s *Sterilizer) ConfirmedNow() bool {
	return s.Confirmed
}
