package verifycase

import (
	"testing"

	"uhtline/internal/balance"
	"uhtline/internal/uht"
)

func TestDuhStopOrder(t *testing.T) {
	s := uht.NewSterilizer()
	s.Running = true
	tank := balance.NewTank(500)
	feeder := &balance.Feeder{}
	feeder.Start(40)
	if err := s.Shutdown(tank, feeder); err != nil {
		t.Fatalf("shutdown failed: %v", err)
	}
	if feeder.Feeding() {
		t.Fatalf("balance feed must stop before the UHT stops")
	}
}
