package verifycase

import (
	"testing"

	"uhtline/internal/hold"
	"uhtline/internal/uht"
)

func TestDuhHoldLatchReset(t *testing.T) {
	tube := hold.NewTube(135)
	tube.UpdateTemp(120)
	tube.UpdateTemp(142)
	s := uht.NewSterilizer()
	if err := s.Flow(tube); err != nil {
		t.Fatalf("flow must return after the hold temperature recovers: %v", err)
	}
}
