package verifycase

import (
	"testing"

	"uhtline/internal/aseptic"
	"uhtline/internal/cool"
)

func TestDuhAsepticLatchRelease(t *testing.T) {
	tank := aseptic.NewTank(1000)
	tank.RaisePressureAlarm()
	tank.Latch.FollowPressure(tank.AlarmActive)
	tank.ClearPressureAlarm()
	tank.Latch.FollowPressure(tank.AlarmActive)
	cooler := cool.NewCooler()
	if err := cooler.Inlet(tank); err != nil {
		t.Fatalf("inlet must return to control after the pressure alarm clears: %v", err)
	}
}
