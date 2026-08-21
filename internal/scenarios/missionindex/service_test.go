package missionindex_test

import (
	"testing"
	"transitmesh/internal/scenarios/missionindex"
)

func TestDroneMissionIndexPublicBehavior(t *testing.T) {
	c := missionindex.NewCoordinator()
	defer func() {
		if v := recover(); v != nil {
			t.Fatalf("empty referral index panicked: %v", v)
		}
	}()
	if value, ok := c.RestoreFirst("mission-1", "inspection-1"); !ok || value != "inspection-1" {
		t.Fatalf("unexpected referral %q %v", value, ok)
	}
}
