package uht

import (
	"errors"

	"uhtline/internal/ns"
)

var ErrNotRunning = errors.New("sterilization section is not running")

func (s *Sterilizer) Stop() error {
	if !s.Running {
		return ErrNotRunning
	}
	s.Stopped = true
	s.Running = false
	s.StopConfirmed = true
	s.State = ns.StateStopping
	return nil
}

func (s *Sterilizer) EmergencyStop() error {
	s.EmergencyStopped = true
	s.Stopped = true
	s.Running = false
	s.StopConfirmed = true
	return nil
}

func (s *Sterilizer) StoppedNow() bool {
	return s.StopConfirmed
}
