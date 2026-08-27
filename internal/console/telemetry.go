package console

import "uhtline/internal/ns"

func (p *Plant) Telemetry() map[string]any {
	telemetry := &ns.Telemetry{}
	telemetry.Add("preheat_temp", p.probe.Current)
	telemetry.Add("ramp_temp", p.sterilizer.RampTemp)
	telemetry.Add("balance_level", p.balanceTank.LevelValue())
	telemetry.Add("tank_level", p.asepticTank.LevelReading())
	latest, has := telemetry.Latest("ramp_temp")
	return map[string]any{
		"readings":    telemetry.Readings,
		"sum":         telemetry.Sum(),
		"latest_ramp": latest,
		"has_ramp":    has,
	}
}
