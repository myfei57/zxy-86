package console

func (p *Plant) Summary() map[string]any {
	audit := p.recorder.Summary()
	return map[string]any{
		"state":   p.state.String(),
		"batches": audit["start"],
		"level":   p.asepticTank.LevelReading(),
		"alarms":  len(p.alarms),
	}
}
