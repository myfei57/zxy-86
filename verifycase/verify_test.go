package verifycase

import (
	"testing"

	"uhtline/internal/aseptic"
	"uhtline/internal/uht"
)

func TestDuhFillAfterAseptic(t *testing.T) {
	s := uht.NewSterilizer()
	tank := aseptic.NewTank(1000)
	if err := tank.Fill(s, 50); err == nil {
		t.Fatalf("aseptic tank must refuse product before sterilization is confirmed")
	}
	s.RampTemp = 137
	if err := s.Confirm(); err != nil {
		t.Fatalf("confirm failed: %v", err)
	}
	if err := tank.Refill(s, 30); err != nil {
		t.Fatalf("refill must succeed after sterilization is confirmed: %v", err)
	}
}
