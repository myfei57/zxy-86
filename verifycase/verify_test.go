package verifycase

import (
	"testing"

	"uhtline/internal/hold"
	"uhtline/internal/temp"
	"uhtline/internal/uht"
)

func TestDuhFlowBaselineFresh(t *testing.T) {
	s := uht.NewSterilizer()
	tube := hold.NewTube(135)
	if err := s.Recalibrate(tube, temp.NewCalibration(2.0, 0)); err != nil {
		t.Fatalf("recalibration failed: %v", err)
	}
	dwell, err := tube.Dwell(12, 2.0)
	if err != nil {
		t.Fatalf("dwell must use the fresh gain after recalibration: %v", err)
	}
	if dwell != 34 {
		t.Fatalf("dwell must follow the recalibrated gain, got %v", dwell)
	}
}
