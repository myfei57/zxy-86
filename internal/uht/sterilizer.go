package uht

import "uhtline/internal/ns"

const SterilizationTemp = 135.0
const PreheatMinimum = 60.0
const CleaningTempThreshold = 60.0

type Sterilizer struct {
	PreheatBase      float64
	RampTemp         float64
	Target           float64
	Confirmed        bool
	Stopped          bool
	EmergencyStopped bool
	CleaningTempOK   bool
	FlowGain         float64
	MapVersion       int
	Forward          bool
	CycleRunning     bool
	Running          bool
	StopConfirmed    bool
	State            ns.PlantState
}

func NewSterilizer() *Sterilizer {
	return &Sterilizer{FlowGain: 1, MapVersion: 1, State: ns.StateIdle}
}

func (s *Sterilizer) Start() error {
	s.Running = true
	s.State = ns.StateHeating
	return nil
}

func (s *Sterilizer) Idle() {
	s.Running = false
	s.State = ns.StateIdle
}
