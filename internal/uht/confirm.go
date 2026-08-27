package uht

import "errors"

var ErrSterilizationNotConfirmed = errors.New("sterilization not confirmed")

func (s *Sterilizer) Confirm() error {
	s.Confirmed = true
	return nil
}

func (s *Sterilizer) ConfirmedNow() bool {
	return s.Confirmed
}
