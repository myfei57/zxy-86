package console

import (
	"uhtline/internal/ns"
	"uhtline/internal/preheat"
	"uhtline/internal/temp"
	"uhtline/internal/uht"
)

func (p *Plant) Start() error {
	p.gate.OpenGate()
	p.screen.Clean()
	p.intakePump.Start()
	p.feed.StartFeed()
	p.feed.SetFlow(120)
	p.feeder.Start(40)
	p.heater.TurnOn()
	p.heater.SetPower(80)
	p.probe.Measure(82)
	if err := preheat.PersistTemp(p.store, p.probe, p.probe.Current); err != nil {
		return err
	}
	if err := p.sterilizer.Ramp(p.probe, p.store, 142); err != nil {
		return err
	}
	if err := p.sterilizer.Confirm(); err != nil {
		return err
	}
	p.tube.UpdateTemp(142)
	p.tubeHistory.Record(142, uht.SterilizationTemp)
	p.history.Add("tube_temp", 142)
	p.store.Append("history/tube_temp", 142)
	if err := p.sterilizer.Flow(p.tube); err != nil {
		return err
	}
	p.cooler.Run()
	if err := p.asepticTank.Fill(p.sterilizer, 120); err != nil {
		return err
	}
	if err := p.sterilizer.ConfirmCleaningTemp(&preheat.Probe{SensorID: "cip-t", Current: 72}, uht.CleaningTempThreshold); err != nil {
		return err
	}
	if err := p.wash.StartPump(p.sterilizer); err != nil {
		return err
	}
	p.state = ns.StateSterilizing
	return p.recorder.Log("start", "production line started")
}

func (p *Plant) Produce() error {
	p.level.Update(p.balanceTank.LevelValue())
	p.balanceTank.Draw(20)
	if err := p.asepticTank.Refill(p.sterilizer, 30); err != nil {
		return err
	}
	if _, err := p.tube.Judge(p.sensor.ID, 142); err != nil {
		return err
	}
	if _, err := p.tube.Dwell(120, p.sterilizer.FlowGain); err != nil {
		return err
	}
	if _, err := p.sterilizer.Supervise(p.tube, 120); err != nil {
		return err
	}
	if _, err := p.sterilizer.Evaluate(p.tube, p.sensor.ID, 142); err != nil {
		return err
	}
	p.history.Add("ramp_temp", p.sterilizer.RampTemp)
	p.store.Append("history/ramp_temp", p.sterilizer.RampTemp)
	p.wash.Cycle()
	return p.recorder.Log("produce", "batch produced")
}

func (p *Plant) Shutdown() error {
	if err := p.sterilizer.Stop(); err != nil {
		return err
	}
	if err := p.cooler.Stop(p.sterilizer); err != nil {
		return err
	}
	if err := p.sterilizer.Shutdown(p.balanceTank, p.feeder); err != nil {
		return err
	}
	p.feed.StopFeed()
	p.intakePump.Stop()
	p.gate.CloseGate()
	p.heater.TurnOff()
	p.wash.StopPump()
	p.sterilizer.Idle()
	return p.recorder.Log("shutdown", "line stopped")
}

func (p *Plant) Maintain() error {
	p.screen.Block()
	p.screen.Clean()
	p.gate.OpenGate()
	p.gate.CloseGate()
	p.feed.Scale()
	p.intakePump.SetRate(100)
	p.heater.SetPower(90)
	p.feeder.Start(30)
	p.wash.Alarm.Raise("pump overtemp")
	p.wash.Latch.FollowAlarm(p.wash.Alarm)
	p.wash.Alarm.Clear()
	p.wash.Latch.FollowAlarm(p.wash.Alarm)
	if err := p.sterilizer.ResumeCycle(p.wash); err != nil {
		return err
	}
	p.asepticTank.RaisePressureAlarm()
	p.asepticTank.Latch.FollowPressure(p.asepticTank.AlarmActive)
	p.asepticTank.ClearPressureAlarm()
	p.asepticTank.Latch.FollowPressure(p.asepticTank.AlarmActive)
	if err := p.cooler.Inlet(p.asepticTank); err != nil {
		return err
	}
	swapSensor := temp.NewSensor("t-spare", "c3")
	if err := p.sterilizer.SensorSwap(p.tube, swapSensor, "c3"); err != nil {
		return err
	}
	p.sensor = swapSensor
	if err := p.sterilizer.Recalibrate(p.tube, temp.NewCalibration(1.2, 0)); err != nil {
		return err
	}
	p.calibration = temp.NewCalibration(1.2, 0)
	if err := p.sterilizer.ConfirmCleaningTemp(&preheat.Probe{SensorID: "cip-t", Current: 74}, uht.CleaningTempThreshold); err != nil {
		return err
	}
	if err := p.wash.StartPump(p.sterilizer); err != nil {
		return err
	}
	if err := p.wash.RewashPump(p.sterilizer); err != nil {
		return err
	}
	p.asepticTank.Refill(p.sterilizer, 20)
	return p.recorder.Log("maintain", "maintenance completed")
}

func (p *Plant) Status() map[string]any {
	snapshot := p.store.Snapshot()
	return map[string]any{
		"state":           p.state.String(),
		"sterilizer":      p.sterilizer.Status(),
		"feed_flowing":    p.feed.Flowing,
		"feed_scaled":     p.feed.Scaled,
		"feed_within":     p.feed.WithinLimit(),
		"screen_blocked":  p.screen.Blocked,
		"gate_open":       p.gate.IsOpen(),
		"intake_running":  p.intakePump.Running,
		"feeder_running":  p.feeder.Feeding(),
		"balance_level":   p.balanceTank.LevelValue(),
		"tank_available":  p.asepticTank.Available(),
		"tube_temp":       p.tube.TempReading,
		"tube_latched":    p.tube.LatchEngagedNow(),
		"tube_diverting":  p.tube.DivertingNow(),
		"tube_recovered":  p.tube.Recovered(),
		"tube_normal":     p.tube.TempNormal(),
		"cooler_stopped":  p.cooler.Stopped,
		"outlet_open":     p.cooler.OutletOpen(),
		"tank_level":      p.asepticTank.LevelReading(),
		"tank_pressure":   p.asepticTank.PressureStatus(),
		"tank_refill":     p.asepticTank.RefillCapacity(),
		"cip_running":     p.wash.Pump.Running,
		"cip_latch":       p.wash.Latch.EngagedState(),
		"cip_alarm":       p.wash.Alarm.ActiveNow(),
		"cip_cycles":      p.wash.CycleCount(),
		"cip_in_progress": p.wash.CycleInProgress(),
		"level_reading":   p.level.Reading(),
		"target":          p.sterilizer.TargetValue(),
		"ready":           p.sterilizer.Ready(),
		"entries":         len(snapshot.Entries),
	}
}
