package uht

import (
	"errors"

	"uhtline/internal/hold"
	"uhtline/internal/temp"
)

func (s *Sterilizer) Recalibrate(holder *hold.Tube, calibration *temp.Calibration) error {
	if holder == nil || calibration == nil {
		return errors.New("missing hold tube or calibration")
	}
	if calibration.Gain <= 0 {
		return errors.New("flow gain must be positive")
	}
	s.FlowGain = calibration.Gain
	holder.SetGain(calibration.Gain)
	return nil
}
