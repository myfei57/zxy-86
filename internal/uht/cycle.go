package uht

import (
	"errors"

	"uhtline/internal/cip"
)

var ErrCipLatchEngaged = errors.New("CIP pump latch still engaged")

func (s *Sterilizer) ResumeCycle(wash *cip.Wash) error {
	if wash == nil {
		return errors.New("missing CIP wash")
	}
	wash.Latch.FollowAlarm(wash.Alarm)
	if wash.Latch.EngagedState() {
		return ErrCipLatchEngaged
	}
	s.CycleRunning = true
	_ = wash.Cycle()
	return nil
}
