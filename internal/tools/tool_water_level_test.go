package tools

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"pakku-agent/internal/ultrasonic"
)

type fakeWaterLevel struct {
	measurement ultrasonic.Measurement
	err         error
}

func (f fakeWaterLevel) Measure() (ultrasonic.Measurement, error) {
	return f.measurement, f.err
}

func TestGetWaterLevelReturnsMeasurement(t *testing.T) {
	m := NewManager(PermRead)
	m.ConfigureWaterLevel(fakeWaterLevel{measurement: ultrasonic.Measurement{DistanceCM: 42, At: time.Now()}})

	res, err := m.Run(context.Background(), "get_water_level", "")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(res.Text, "42") {
		t.Errorf("unexpected result: %q", res.Text)
	}
}

func TestGetWaterLevelWithoutSensor(t *testing.T) {
	if _, err := NewManager(PermRead).Run(context.Background(), "get_water_level", ""); err == nil {
		t.Error("expected error without a configured sensor")
	}
}

func TestGetWaterLevelReportsSensorError(t *testing.T) {
	m := NewManager(PermRead)
	m.ConfigureWaterLevel(fakeWaterLevel{err: errors.New("no echo")})

	if _, err := m.Run(context.Background(), "get_water_level", ""); err == nil {
		t.Error("expected sensor error")
	}
}
