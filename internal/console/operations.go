package console

import (
	"uhtline/internal/preheat"
	"uhtline/internal/temp"
	"uhtline/internal/uht"
)

func (p *Plant) RunRampProfile() error {
	if err := p.sterilizer.Start(); err != nil {
		return err
	}
	p.sterilizer.SetTarget(142)
	return p.recorder.Log("ramp", "ramp profile run")
}

func (p *Plant) RunConfirm() error {
	p.sterilizer.RampTemp = uht.SterilizationTemp
	if err := p.sterilizer.Confirm(); err != nil {
		return err
	}
	return p.recorder.Log("confirm", "sterilization confirmed")
}

func (p *Plant) RunFillCheck() error {
	p.sterilizer.RampTemp = uht.SterilizationTemp
	if err := p.sterilizer.Confirm(); err != nil {
		return err
	}
	if err := p.asepticTank.Fill(p.sterilizer, 40); err != nil {
		return err
	}
	return p.recorder.Log("fill", "aseptic fill checked")
}

func (p *Plant) RunWashCycle() error {
	if err := p.sterilizer.ConfirmCleaningTemp(&preheat.Probe{SensorID: "cip-t", Current: 72}, uht.CleaningTempThreshold); err != nil {
		return err
	}
	if err := p.wash.StartPump(p.sterilizer); err != nil {
		return err
	}
	if err := p.wash.RewashPump(p.sterilizer); err != nil {
		return err
	}
	p.wash.Cycle()
	p.wash.Cycle()
	return p.recorder.Log("cip", "wash cycle run")
}

func (p *Plant) RunHoldRecovery() error {
	p.tube.UpdateTemp(uht.SterilizationTemp + 4)
	if err := p.sterilizer.Flow(p.tube); err != nil {
		return err
	}
	p.tube.ResetLatch()
	return p.recorder.Log("hold", "hold tube recovered")
}

func (p *Plant) RunStopSequence() error {
	if err := p.sterilizer.Stop(); err != nil {
		return err
	}
	if err := p.cooler.Stop(p.sterilizer); err != nil {
		return err
	}
	return p.recorder.Log("stop", "line stop sequence complete")
}

func (p *Plant) RunEmergencyStop() error {
	if err := p.sterilizer.EmergencyStop(); err != nil {
		return err
	}
	if err := p.cooler.EmergencyStop(p.sterilizer); err != nil {
		return err
	}
	return p.recorder.Log("emergency", "emergency stop complete")
}

func (p *Plant) RunShutdown() error {
	return p.Shutdown()
}

func (p *Plant) RunSensorSwap() error {
	swapSensor := temp.NewSensor("t-spare", "c3")
	if err := p.sterilizer.SensorSwap(p.tube, swapSensor, "c3"); err != nil {
		return err
	}
	p.sensor = swapSensor
	return p.recorder.Log("swap", "sensor map refreshed")
}

func (p *Plant) RunRecalibration() error {
	cal := temp.NewCalibration(1.4, 0)
	if err := p.sterilizer.Recalibrate(p.tube, cal); err != nil {
		return err
	}
	p.calibration = cal
	if _, err := p.tube.Dwell(100, p.sterilizer.FlowGain); err != nil {
		return err
	}
	return p.recorder.Log("recal", "flow gain recalibrated")
}

func (p *Plant) RunAlarmRecovery() error {
	p.wash.Alarm.Raise("pump overtemp")
	p.wash.Latch.FollowAlarm(p.wash.Alarm)
	p.wash.Alarm.Clear()
	p.wash.Latch.FollowAlarm(p.wash.Alarm)
	if err := p.sterilizer.ResumeCycle(p.wash); err != nil {
		return err
	}
	return p.recorder.Log("recover", "CIP cycle resumed")
}

func (p *Plant) RunPressureRecovery() error {
	p.asepticTank.RaisePressureAlarm()
	p.asepticTank.Latch.FollowPressure(p.asepticTank.AlarmActive)
	p.asepticTank.ClearPressureAlarm()
	p.asepticTank.Latch.FollowPressure(p.asepticTank.AlarmActive)
	if err := p.cooler.Inlet(p.asepticTank); err != nil {
		return err
	}
	if err := p.asepticTank.Refill(p.sterilizer, 30); err != nil {
		return err
	}
	return p.recorder.Log("inlet", "aseptic inlet restored")
}
