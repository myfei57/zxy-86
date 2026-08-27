package uht

import "uhtline/internal/balance"

func (s *Sterilizer) Shutdown(tank *balance.Tank, feeder *balance.Feeder) error {
	s.Stopped = true
	s.Running = false
	return nil
}
