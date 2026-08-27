package aseptic

func (t *Tank) PressureStatus() map[string]any {
	return map[string]any{
		"ok":           t.PressureOk(),
		"alarm_active": t.AlarmActive,
	}
}
