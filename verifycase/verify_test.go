package verifycase

import (
	"testing"

	"uhtline/internal/cool"
	"uhtline/internal/uht"
)

func TestDuhCoolStopOrder(t *testing.T) {
	s := uht.NewSterilizer()
	if err := s.Start(); err != nil {
		t.Fatalf("start failed: %v", err)
	}
	cooler := cool.NewCooler()
	if err := cooler.Stop(s); err == nil {
		t.Fatalf("cooling must wait for the sterilization section to stop")
	}
	if err := s.Stop(); err != nil {
		t.Fatalf("stop failed: %v", err)
	}
	if err := cooler.EmergencyStop(s); err != nil {
		t.Fatalf("emergency cooling stop must succeed after the sterilization section stops: %v", err)
	}
}
