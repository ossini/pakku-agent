package ultrasonic

import (
	"testing"
	"time"
)

func TestDistance(t *testing.T) {
	// An echo that takes ~5.83 ms means the surface is about 1 m away.
	if got := distance(5831 * time.Microsecond); got < 99.9 || got > 100.1 {
		t.Errorf("distance = %v cm, want ~100 cm", got)
	}
}
