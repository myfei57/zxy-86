package verifycase

import (
	"testing"

	"uhtline/internal/hold"
	"uhtline/internal/temp"
	"uhtline/internal/uht"
)

func TestDuhTempMapFresh(t *testing.T) {
	s := uht.NewSterilizer()
	tube := hold.NewTube(135)
	oldSensor := temp.NewSensor("s1", "c1")
	tube.BindSensor(oldSensor, "c1")
	newSensor := temp.NewSensor("s2", "c2")
	if err := s.SensorSwap(tube, newSensor, "c2"); err != nil {
		t.Fatalf("sensor swap failed: %v", err)
	}
	if _, ok := tube.Map.Channel("s2"); !ok {
		t.Fatalf("sensor map must refresh after swap")
	}
	if _, err := tube.Judge("s2", 143); err != nil {
		t.Fatalf("judgement must follow the refreshed sensor map after swap: %v", err)
	}
}
