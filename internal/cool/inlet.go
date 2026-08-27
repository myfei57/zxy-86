package cool

import (
	"errors"

	"uhtline/internal/aseptic"
)

var ErrInletLatched = errors.New("aseptic inlet valve latch still engaged")

func (c *Cooler) Inlet(tank *aseptic.Tank) error {
	if tank == nil {
		return errors.New("missing aseptic tank")
	}
	if tank.Latch.EngagedState() {
		return ErrInletLatched
	}
	c.Stopped = false
	return nil
}
