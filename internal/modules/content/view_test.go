package content

import (
	"strings"
	"testing"
)

func TestEstimateMinutesFloor(t *testing.T) {
	if got := estimateMinutes("kata "); got != 4 {
		t.Fatalf("estimateMinutes = %d, want 4 (floor)", got)
	}
	long := strings.Repeat("kata ", 3600)
	if got := estimateMinutes(long); got != 20 {
		t.Fatalf("estimateMinutes = %d, want 20", got)
	}
}

func TestEstimateHours(t *testing.T) {
	if got := estimateHours(0); got != 0 {
		t.Fatalf("estimateHours(0) = %d", got)
	}
	if got := estimateHours(10); got != 10 {
		t.Fatalf("estimateHours(10) = %d, want 10", got)
	}
}
