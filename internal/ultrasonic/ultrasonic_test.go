package ultrasonic

import (
	"math"
	"testing"
	"time"

	"github.com/warthog618/go-gpiocdev"
)

// fakeLine records the driven value and emits a simulated echo pulse when TRIG
// goes high→low, just like the real module.
type fakeLine struct {
	value  int
	emit   func()
	closed bool
}

func (f *fakeLine) SetValue(value int) error {
	prev := f.value
	f.value = value
	if prev == 1 && value == 0 && f.emit != nil {
		f.emit()
	}
	return nil
}

func (f *fakeLine) Close() error {
	f.closed = true
	return nil
}

// newFakeSensor returns a Sensor wired to a fake module that reports a distance
// of want cm, without touching any GPIO.
func newFakeSensor(want float64) *Sensor {
	events := make(chan gpiocdev.LineEvent, 4)
	trig := &fakeLine{}
	trig.emit = func() {
		// Echo width for want cm: round trip of 2*want cm at 34300 cm/s.
		width := time.Duration(2 * want / speedOfSound * float64(time.Second))
		events <- gpiocdev.LineEvent{Type: gpiocdev.LineEventRisingEdge, Timestamp: time.Second}
		events <- gpiocdev.LineEvent{Type: gpiocdev.LineEventFallingEdge, Timestamp: time.Second + width}
	}
	return &Sensor{trig: trig, echo: &fakeLine{}, events: events}
}

func TestMeasureReturnsDistance(t *testing.T) {
	for _, want := range []float64{5, 10, 25.5, 42, 100, 200} {
		s := newFakeSensor(want)
		m, err := s.Measure()
		if err != nil {
			t.Fatalf("%.1f cm: %v", want, err)
		}
		t.Logf("echo for %6.1f cm -> measured %.2f cm", want, m.DistanceCM)
		if math.Abs(m.DistanceCM-want) > 0.01 {
			t.Errorf("want %.2f cm, got %.2f cm", want, m.DistanceCM)
		}
	}
}

func TestMeasureWithoutEchoTimesOut(t *testing.T) {
	s := &Sensor{trig: &fakeLine{}, echo: &fakeLine{}, events: make(chan gpiocdev.LineEvent, 4)}
	if _, err := s.Measure(); err == nil {
		t.Error("expected a timeout error")
	}
}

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
