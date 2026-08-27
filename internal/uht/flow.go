package uht

import (
	"errors"

	"uhtline/internal/hold"
)

var ErrHoldDiverting = errors.New("hold tube is diverting product")

func (s *Sterilizer) Flow(tube *hold.Tube) error {
	if tube == nil {
		return errors.New("missing hold tube")
	}
	if tube.LatchEngagedNow() || !tube.TempNormal() || !tube.Recovered() {
		return ErrHoldDiverting
	}
	s.Forward = true
	return nil
}
