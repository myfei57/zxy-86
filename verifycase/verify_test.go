package verifycase

import (
	"testing"

	"uhtline/internal/cip"
	"uhtline/internal/uht"
)

func TestDuhCipLatchRelease(t *testing.T) {
	wash := cip.NewWash()
	wash.Alarm.Raise("pump overtemp")
	wash.Latch.FollowAlarm(wash.Alarm)
	wash.Alarm.Clear()
	wash.Latch.FollowAlarm(wash.Alarm)
	s := uht.NewSterilizer()
	if err := s.ResumeCycle(wash); err != nil {
		t.Fatalf("cycle must resume after the CIP alarm clears: %v", err)
	}
}
