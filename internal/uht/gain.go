package uht

import (
	"errors"

	"uhtline/internal/hold"
	"uhtline/internal/temp"
)

func (s *Sterilizer) Recalibrate(holder *hold.Tube, calibration *temp.Calibration) error {
	if calibration == nil {
		return errors.New("missing calibration")
	}
	if calibration.Gain <= 0 {
		return errors.New("flow gain must be positive")
	}
	s.FlowGain = calibration.Gain
	return nil
}
