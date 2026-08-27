package console

import (
	"uhtline/internal/aseptic"
	"uhtline/internal/audit"
	"uhtline/internal/balance"
	"uhtline/internal/cip"
	"uhtline/internal/cool"
	"uhtline/internal/hold"
	"uhtline/internal/intake"
	"uhtline/internal/ns"
	"uhtline/internal/preheat"
	"uhtline/internal/store"
	"uhtline/internal/temp"
	"uhtline/internal/uht"
)

type Plant struct {
	state       ns.PlantState
	store       *store.Store
	recorder    *audit.Recorder
	feed        *intake.Feed
	intakePump  *intake.Pump
	gate        *intake.Gate
	screen      *intake.Screen
	balanceTank *balance.Tank
	feeder      *balance.Feeder
	level       *balance.Level
	heater      *preheat.Heater
	probe       *preheat.Probe
	sterilizer  *uht.Sterilizer
	tube        *hold.Tube
	cooler      *cool.Cooler
	asepticTank *aseptic.Tank
	wash        *cip.Wash
	sensor      *temp.Sensor
	calibration *temp.Calibration
	alarms      []ns.Alarm
	events      []ns.Event
	history     *ns.History
	tubeHistory *hold.TubeHistory
}

func NewPlantWithStore(s *store.Store) *Plant {
	rec := audit.NewRecorder(s)
	tube := hold.NewTube(uht.SterilizationTemp)
	sensor := temp.NewSensor("t-main", "c1")
	tube.BindSensor(sensor, "c1")
	return &Plant{
		state:       ns.StateIdle,
		store:       s,
		recorder:    rec,
		feed:        &intake.Feed{},
		intakePump:  &intake.Pump{},
		gate:        &intake.Gate{},
		screen:      &intake.Screen{},
		balanceTank: balance.NewTank(800),
		feeder:      &balance.Feeder{},
		level:       &balance.Level{},
		heater:      &preheat.Heater{},
		probe:       &preheat.Probe{SensorID: "t-main"},
		sterilizer:  uht.NewSterilizer(),
		tube:        tube,
		cooler:      cool.NewCooler(),
		asepticTank: aseptic.NewTank(1000),
		wash:        cip.NewWash(),
		sensor:      sensor,
		calibration: temp.NewCalibration(1, 0),
		history:     ns.NewHistory(64),
		tubeHistory: hold.NewTubeHistory(),
	}
}
