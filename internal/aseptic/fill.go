package aseptic

import (
	"errors"

	"uhtline/internal/uht"
)

var ErrAsepticNotReady = errors.New("aseptic tank is not ready for product")

func (t *Tank) Fill(s *uht.Sterilizer, volume float64) error {
	if s == nil {
		return errors.New("missing sterilizer")
	}
	if !s.ConfirmedNow() {
		return uht.ErrSterilizationNotConfirmed
	}
	if t.Latch.EngagedState() {
		return ErrAsepticNotReady
	}
	t.Filling = true
	t.Level += volume
	return nil
}

func (t *Tank) Refill(s *uht.Sterilizer, volume float64) error {
	if s == nil {
		return errors.New("missing sterilizer")
	}
	if !s.ConfirmedNow() {
		return uht.ErrSterilizationNotConfirmed
	}
	if t.Latch.EngagedState() {
		return ErrAsepticNotReady
	}
	t.Filling = true
	t.Level += volume
	return nil
}
