package verifycase

import (
	"testing"

	"uhtline/internal/cip"
	"uhtline/internal/preheat"
	"uhtline/internal/uht"
)

func TestDuhCipTempOrder(t *testing.T) {
	s := uht.NewSterilizer()
	wash := cip.NewWash()
	if err := wash.StartPump(s); err == nil {
		t.Fatalf("CIP pump must refuse before the cleaning temperature is confirmed")
	}
	probe := &preheat.Probe{SensorID: "cip-t", Current: 72}
	if err := s.ConfirmCleaningTemp(probe, 60); err != nil {
		t.Fatalf("cleaning temperature confirm failed: %v", err)
	}
	if err := wash.RewashPump(s); err != nil {
		t.Fatalf("re-wash pump must start after the cleaning temperature is confirmed: %v", err)
	}
}
