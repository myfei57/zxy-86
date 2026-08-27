package console

func (p *Plant) History() map[string]any {
	p.history.Add("balance_level", p.balanceTank.LevelValue())
	latest, has := p.history.Latest()
	return map[string]any{
		"count":         p.history.Count(),
		"latest":        latest,
		"has_latest":    has,
		"snapshot":      p.history.Snapshot(),
		"tube_samples":  p.tubeHistory.Samples(),
		"recoveries":    p.tubeHistory.RecoveryCount(),
		"store_history": p.store.History("history/ramp_temp", 5),
	}
}
