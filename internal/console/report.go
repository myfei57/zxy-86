package console

func (p *Plant) Report() map[string]any {
	keys := p.store.List("")
	count := p.store.Count()
	export := p.store.Export()
	checksum := p.store.Checksum()
	valid := p.store.Verify(checksum)
	entries := p.tube.Map.Entries()
	sensorByChannel, found := p.tube.Map.FindSensor(p.sensor.Channel)
	return map[string]any{
		"store_keys":        keys,
		"store_count":       count,
		"export_size":       len(export),
		"store_valid":       valid,
		"map_entries":       entries,
		"map_version":       p.tube.Map.Version(),
		"dwell":             p.tube.DwellBase,
		"gain":              p.tube.Gain,
		"calibration":       p.calibration.Apply(84),
		"sensor_value":      p.sensor.Apply(84),
		"sensor_found":      found,
		"sensor_by_channel": sensorByChannel,
		"temp_history":      p.store.History("history/tube_temp", 5),
		"recovery_count":    p.tubeHistory.RecoveryCount(),
	}
}
