// Package ultrasonic reads distances with an HC-SR04 module wired to the
// Raspberry Pi header. TRIG is driven high for 10 µs; the module then pulls
// ECHO high for as long as the sound takes to travel to the surface and back.
package ultrasonic

import (
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/warthog618/go-gpiocdev"
)

const (
	// BCM pins used by the module on the Pi header.
	trigOffset = 23
	echoOffset = 24

	// speedOfSound is the speed of sound in air in cm/s at about 20 °C.
	speedOfSound = 34300.0

	// pingTimeout bounds how long we wait for the echo pulse. It is well
	// above the ~23 ms an HC-SR04 needs for its maximum range.
	pingTimeout = 60 * time.Millisecond

	// triggerPulse is the minimum high time the module expects on TRIG.
	triggerPulse = 10 * time.Microsecond
)

// Measurement is a single distance reading.
type Measurement struct {
	DistanceCM float64
	At         time.Time
}

// Sensor measures the distance to the nearest surface with an HC-SR04.
type Sensor struct {
	trig   *gpiocdev.Line
	echo   *gpiocdev.Line
	events chan gpiocdev.LineEvent

	mu     sync.Mutex
	closed bool
}

// New requests the TRIG and ECHO lines on the given GPIO chip.
func New(chip string) (*Sensor, error) {
	if chip == "" {
		return nil, errors.New("ultrasonic: GPIO chip is required")
	}

	s := &Sensor{events: make(chan gpiocdev.LineEvent, 4)}

	trig, err := gpiocdev.RequestLine(chip, trigOffset,
		gpiocdev.AsOutput(0),
		gpiocdev.WithConsumer("pakku-agent"))
	if err != nil {
		return nil, fmt.Errorf("ultrasonic: request TRIG on %s:%d: %w", chip, trigOffset, err)
	}
	s.trig = trig

	echo, err := gpiocdev.RequestLine(chip, echoOffset,
		gpiocdev.WithBothEdges,
		gpiocdev.WithEventHandler(func(evt gpiocdev.LineEvent) {
			select {
			case s.events <- evt:
			default:
			}
		}),
		gpiocdev.WithConsumer("pakku-agent"))
	if err != nil {
		trig.Close()
		return nil, fmt.Errorf("ultrasonic: request ECHO on %s:%d: %w", chip, echoOffset, err)
	}
	s.echo = echo

	return s, nil
}

// Measure sends one ping and returns the distance to the surface.
func (s *Sensor) Measure() (Measurement, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return Measurement{}, errors.New("ultrasonic: sensor is closed")
	}

	// Drop events left over from an earlier ping.
	for {
		select {
		case <-s.events:
			continue
		default:
		}
		break
	}

	// A short high pulse on TRIG starts a measurement.
	if err := s.trig.SetValue(1); err != nil {
		return Measurement{}, fmt.Errorf("ultrasonic: trigger pulse: %w", err)
	}
	time.Sleep(triggerPulse)
	if err := s.trig.SetValue(0); err != nil {
		return Measurement{}, fmt.Errorf("ultrasonic: trigger pulse: %w", err)
	}

	timeout := time.NewTimer(pingTimeout)
	defer timeout.Stop()

	var start time.Duration
	started := false
	for {
		select {
		case evt := <-s.events:
			switch {
			case !started && evt.Type == gpiocdev.LineEventRisingEdge:
				start = evt.Timestamp
				started = true
			case started && evt.Type == gpiocdev.LineEventFallingEdge:
				width := evt.Timestamp - start
				return Measurement{DistanceCM: distance(width), At: time.Now()}, nil
			}
		case <-timeout.C:
			return Measurement{}, errors.New("ultrasonic: no echo received")
		}
	}
}

// Close releases the GPIO lines.
func (s *Sensor) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return nil
	}
	s.closed = true
	return errors.Join(s.trig.Close(), s.echo.Close())
}

// distance converts an echo pulse width to centimetres. The sound travels to
// the surface and back, so the measured time covers twice the distance.
func distance(width time.Duration) float64 {
	return width.Seconds() * speedOfSound / 2
}
