package uht

import (
	"errors"

	"uhtline/internal/hold"
)

var ErrDwellTooShort = errors.New("dwell time below the sterilization requirement")

func (s *Sterilizer) ExpectedDwell(flow float64) float64 {
	if flow <= 0 {
		return 0
	}
	return flow * s.FlowGain
}

func (s *Sterilizer) DwellLimit() float64 {
	return 2.0
}

func (s *Sterilizer) Supervise(tube *hold.Tube, flow float64) (float64, error) {
	if tube == nil {
		return 0, errors.New("missing hold tube")
	}
	if !s.ConfirmedNow() {
		return 0, ErrSterilizationNotConfirmed
	}
	required := s.ExpectedDwell(flow)
	if required < s.DwellLimit() {
		return 0, ErrDwellTooShort
	}
	dwell, err := tube.Dwell(flow, s.FlowGain)
	if err != nil {
		return 0, err
	}
	if dwell < required {
		return 0, ErrDwellTooShort
	}
	return dwell, nil
}

func (s *Sterilizer) Evaluate(tube *hold.Tube, sensorID string, raw float64) (float64, error) {
	judged, err := tube.Judge(sensorID, raw)
	if err != nil {
		return 0, err
	}
	if judged < SterilizationTemp {
		return 0, errors.New("judged temperature below sterilization temperature")
	}
	s.RampTemp = judged
	return judged, nil
}

func (s *Sterilizer) Ready() bool {
	return s.Confirmed && s.Forward && !s.Stopped
}
