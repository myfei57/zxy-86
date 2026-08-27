package uht

func (s *Sterilizer) Status() map[string]any {
	return map[string]any{
		"preheat_base":      s.PreheatBase,
		"ramp_temp":         s.RampTemp,
		"target":            s.Target,
		"confirmed":         s.Confirmed,
		"stopped":           s.Stopped,
		"emergency_stopped": s.EmergencyStopped,
		"cleaning_temp_ok":  s.CleaningTempOK,
		"flow_gain":         s.FlowGain,
		"map_version":       s.MapVersion,
		"forward":           s.Forward,
		"cycle_running":     s.CycleRunning,
		"running":           s.Running,
		"state":             s.State.String(),
	}
}
