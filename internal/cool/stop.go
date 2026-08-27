package cool

import (
	"uhtline/internal/uht"
)

func (c *Cooler) Stop(s *uht.Sterilizer) error {
	c.Stopped = true
	return nil
}

func (c *Cooler) EmergencyStop(s *uht.Sterilizer) error {
	c.Stopped = true
	return nil
}
