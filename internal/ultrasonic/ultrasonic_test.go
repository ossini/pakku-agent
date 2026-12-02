package ultrasonic

import (
	"testing"
	"time"

	"github.com/warthog618/go-gpiocdev"
)

func TestDistance(t *testing.T) {
	// An echo that takes ~5.83 ms means the surface is about 1 m away.
	if got := distance(5831 * time.Microsecond); got < 99.9 || got > 100.1 {
		t.Errorf("distance = %v cm, want ~100 cm", got)
	}
}

func TestWaitEchoMeasuresPulse(t *testing.T) {
	events := make(chan gpiocdev.LineEvent, 2)
	events <- gpiocdev.LineEvent{Type: gpiocdev.LineEventRisingEdge, Timestamp: 100 * time.Microsecond}
	events <- gpiocdev.LineEvent{Type: gpiocdev.LineEventFallingEdge, Timestamp: 5931 * time.Microsecond}

	width, err := waitEcho(events, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if width != 5831*time.Microsecond {
		t.Errorf("width = %v, want 5.831ms", width)
	}
}

func TestWaitEchoTimesOutWithoutPulse(t *testing.T) {
	if _, err := waitEcho(make(chan gpiocdev.LineEvent), 10*time.Millisecond); err == nil {
		t.Error("expected a timeout error")
	}
}
