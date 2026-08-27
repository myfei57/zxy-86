package console

import (
	"uhtline/internal/ns"
	"uhtline/internal/preheat"
	"uhtline/internal/temp"
	"uhtline/internal/uht"
)

func (p *Plant) Simulation() map[string]any {
	startErr := p.Start()
	produceErr := p.Produce()
	maintainErr := p.Maintain()
	shutdownErr := p.Shutdown()
	return map[string]any{
		"start_error":    startErr != nil,
		"produce_error":  produceErr != nil,
		"maintain_error": maintainErr != nil,
		"shutdown_error": shutdownErr != nil,
		"telemetry":      p.Telemetry(),
		"report":         p.Report(),
		"summary":        p.Summary(),
		"audit":          p.AuditReport(),
		"integration":    p.IntegrationReport(),
	}
}

func (p *Plant) SelfTest() map[string]any {
	return p.Simulation()
}

func (p *Plant) IntegrationReport() map[string]any {
	p.heater.TurnOn()
	p.heater.SetPower(70)
	p.heater.TurnOff()
	heaterOn := p.heater.IsOn()
	profile := p.heater.RampProfile(60, 80, 5)
	p.feed.StartFeed()
	p.feed.SetFlow(80)
	p.feed.SetLimit(120)
	withinLimit := p.feed.WithinLimit()
	p.feed.Scale()
	p.feed.StopFeed()
	p.intakePump.Start()
	p.intakePump.SetRate(60)
	p.intakePump.Stop()
	p.gate.OpenGate()
	p.gate.CloseGate()
	gateOpen := p.gate.IsOpen()
	p.screen.Block()
	p.screen.Clean()
	p.balanceTank.Fill(50)
	p.balanceTank.Draw(10)
	p.balanceTank.FillTo(200)
	p.balanceTank.DrainTo(150)
	balanceLevel := p.balanceTank.LevelValue()
	p.feeder.Start(35)
	feeding := p.feeder.Feeding()
	p.level.Update(70)
	levelReading := p.level.Reading()
	p.probe.Measure(83)
	probeDelta := p.probe.Delta()
	persistErr := preheat.PersistTemp(p.store, p.probe, 83)
	durable := preheat.TempDurable(p.store, p.probe.SensorID)
	restoreErr := preheat.RestoreTemp(p.store, p.probe)
	_ = p.sterilizer.Start()
	_ = p.sterilizer.Ramp(p.probe, p.store, 143)
	_ = p.sterilizer.Confirm()
	confirmed := p.sterilizer.ConfirmedNow()
	_ = p.sterilizer.ConfirmCleaningTemp(&preheat.Probe{SensorID: "cip-t", Current: 72}, uht.CleaningTempThreshold)
	cleaningOK := p.sterilizer.CleaningTempConfirmed()
	_ = p.wash.StartPump(p.sterilizer)
	_ = p.wash.RewashPump(p.sterilizer)
	washCycles := p.wash.Cycle()
	cycleProgress := p.wash.CycleInProgress()
	p.tube.UpdateTemp(143)
	_ = p.sterilizer.Flow(p.tube)
	forward := p.sterilizer.Forward
	_ = p.asepticTank.Fill(p.sterilizer, 20)
	_ = p.asepticTank.Refill(p.sterilizer, 10)
	p.wash.Alarm.Raise("pump overtemp")
	p.wash.Latch.FollowAlarm(p.wash.Alarm)
	p.wash.Alarm.Clear()
	p.wash.Latch.FollowAlarm(p.wash.Alarm)
	alarmActive := p.wash.Alarm.ActiveNow()
	_ = p.sterilizer.ResumeCycle(p.wash)
	p.asepticTank.RaisePressureAlarm()
	p.asepticTank.Latch.FollowPressure(p.asepticTank.AlarmActive)
	p.asepticTank.ClearPressureAlarm()
	p.asepticTank.Latch.FollowPressure(p.asepticTank.AlarmActive)
	pressureOK := p.asepticTank.PressureOk()
	_ = p.cooler.Inlet(p.asepticTank)
	swapSensor := temp.NewSensor("t-spare", "c3")
	_ = p.sterilizer.SensorSwap(p.tube, swapSensor, "c3")
	_ = p.sterilizer.Recalibrate(p.tube, temp.NewCalibration(1.3, 0))
	dwell, dwellErr := p.tube.Dwell(90, 1.3)
	judged, judgeErr := p.tube.Judge(swapSensor.ID, 143)
	p.tube.ResetLatch()
	diverting := p.tube.DivertingNow()
	_ = p.sterilizer.Stop()
	stopped := p.sterilizer.StoppedNow()
	_ = p.cooler.Stop(p.sterilizer)
	_ = p.sterilizer.EmergencyStop()
	emergency := p.sterilizer.EmergencyStopped
	_ = p.cooler.EmergencyStop(p.sterilizer)
	_ = p.sterilizer.Shutdown(p.balanceTank, p.feeder)
	status := p.sterilizer.Status()
	target := p.sterilizer.TargetValue()
	ready := p.sterilizer.Ready()
	p.sterilizer.Idle()
	metrics := ns.NewMetrics()
	metrics.Inc("integration")
	metrics.Add("integration", 2)
	metrics.Set("integration", 1)
	metrics.Observe("integration", 1)
	metricGet := metrics.Get("integration")
	metricGauge := metrics.Gauge("integration")
	metricAverage := metrics.Average("integration")
	metricSnapshot := metrics.Snapshot()
	severity := ns.SeverityWarning
	severityText := severity.String()
	cloneMap := p.tube.Map.Clone()
	cloneEntries := cloneMap.Entries()
	p.tube.Map.Replace(cloneMap)
	calApplied := p.calibration.Apply(84)
	sensorApplied := swapSensor.Apply(84)
	storeKeys := p.store.List("")
	storeCount := p.store.Count()
	storeExport := p.store.Export()
	storeChecksum := p.store.Checksum()
	storeValid := p.store.Verify(storeChecksum)
	storeSnapshot := p.store.Snapshot()
	storeHas := p.store.Has("defaults/preheat_minimum")
	auditSummary := p.recorder.Summary()
	recent := p.recorder.Recent("start", 2)
	auditCount := p.recorder.Count()
	probeAlarm := ns.NewAlarm(ns.SeverityInfo, "integration probe")
	p.RaiseAlarm(probeAlarm.Severity, probeAlarm.Message)
	alarms := p.ListAlarms()
	p.AddEvent("integration", "integration report")
	events := p.ListEvents()
	outletOpen := p.cooler.OutletOpen()
	pressureStatus := p.asepticTank.PressureStatus()
	refillCapacity := p.asepticTank.RefillCapacity()
	tubeDivert := p.tube.DivertingNow()
	_ = tubeDivert
	history := p.History()
	return map[string]any{
		"gate_open":       gateOpen,
		"heater_on":       heaterOn,
		"ramp_profile":    profile,
		"within_limit":    withinLimit,
		"probe_delta":     probeDelta,
		"balance_level":   balanceLevel,
		"feeding":         feeding,
		"level_reading":   levelReading,
		"persist_error":   persistErr != nil,
		"durable":         durable,
		"restore_error":   restoreErr != nil,
		"confirmed":       confirmed,
		"cleaning_ok":     cleaningOK,
		"wash_cycles":     washCycles,
		"cycle_progress":  cycleProgress,
		"forward":         forward,
		"alarm_active":    alarmActive,
		"pressure_ok":     pressureOK,
		"dwell":           dwell,
		"dwell_error":     dwellErr != nil,
		"judged":          judged,
		"judge_error":     judgeErr != nil,
		"diverting":       diverting,
		"stopped":         stopped,
		"emergency":       emergency,
		"status":          status,
		"target":          target,
		"ready":           ready,
		"metric_get":      metricGet,
		"metric_gauge":    metricGauge,
		"metric_average":  metricAverage,
		"metric_snapshot": metricSnapshot,
		"severity_text":   severityText,
		"clone_entries":   cloneEntries,
		"cal_applied":     calApplied,
		"sensor_applied":  sensorApplied,
		"store_keys":      storeKeys,
		"store_count":     storeCount,
		"store_export":    len(storeExport),
		"store_valid":     storeValid,
		"store_snapshot":  len(storeSnapshot.Entries),
		"store_has":       storeHas,
		"audit_summary":   auditSummary,
		"recent":          recent,
		"audit_count":     auditCount,
		"alarms":          alarms,
		"events":          events,
		"outlet_open":     outletOpen,
		"pressure_status": pressureStatus,
		"refill_capacity": refillCapacity,
		"history":         history,
	}
}
