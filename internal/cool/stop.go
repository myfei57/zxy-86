package cool

import (
	"errors"

	"uhtline/internal/uht"
)

// ErrSterilizerStillRunning guards the planned-stop sequence. The cooler must
// not withdraw from production while the sterilization section is still
// working: uncooled product would leave the line at sterilization
// temperature and scorch the packaging seal. Stop therefore refuses to take
// the cooler out of service until the sterilizer reports a confirmed stop.
var ErrSterilizerStillRunning = errors.New("cooling must stop after the sterilization section")

func (c *Cooler) Stop(s *uht.Sterilizer) error {
	if s == nil {
		return errors.New("missing sterilizer")
	}
	if !s.StoppedNow() {
		return ErrSterilizerStillRunning
	}
	c.Stopped = true
	return nil
}

// EmergencyStop bypasses the interlock: an emergency drops the cooler
// immediately regardless of the sterilizer's state.
func (c *Cooler) EmergencyStop(s *uht.Sterilizer) error {
	c.Stopped = true
	return nil
}
