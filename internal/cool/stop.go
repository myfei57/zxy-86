package cool

import (
	"errors"

	"uhtline/internal/uht"
)

var ErrSterilizerRunning = errors.New("sterilization section still running")

func (c *Cooler) Stop(s *uht.Sterilizer) error {
	if s == nil {
		return errors.New("missing sterilizer")
	}
	if !s.StoppedNow() {
		return ErrSterilizerRunning
	}
	c.Stopped = true
	return nil
}

func (c *Cooler) EmergencyStop(s *uht.Sterilizer) error {
	if s == nil {
		return errors.New("missing sterilizer")
	}
	if !s.StoppedNow() {
		return ErrSterilizerRunning
	}
	c.Stopped = true
	return nil
}
