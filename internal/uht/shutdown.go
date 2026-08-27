package uht

import (
	"errors"

	"uhtline/internal/balance"
)

func (s *Sterilizer) Shutdown(tank *balance.Tank, feeder *balance.Feeder) error {
	if tank == nil || feeder == nil {
		return errors.New("missing balance tank or feeder")
	}
	if err := tank.StopFeed(feeder); err != nil {
		return err
	}
	if feeder.Feeding() {
		return errors.New("balance feed must stop before the UHT stops")
	}
	s.Stopped = true
	s.Running = false
	s.StopConfirmed = true
	return nil
}
