package tools

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"pakku-agent/internal/moisture"
)

type fakeMoisture struct {
	measurement moisture.Measurement
	err         error
}

func (f fakeMoisture) Latest() (moisture.Measurement, error) {
	return f.measurement, f.err
}

func TestGetMoistureReturnsLatestReading(t *testing.T) {
	m := NewManager(PermRead)
	m.ConfigureMoisture(fakeMoisture{measurement: moisture.Measurement{Raw: 1234, Pct: 42, At: time.Now()}})

	res, err := m.Run(context.Background(), "get_moisture", "")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(res.Text, "42%") || !strings.Contains(res.Text, "1234") {
		t.Errorf("unexpected result: %q", res.Text)
	}
}

func TestGetMoistureWithoutReader(t *testing.T) {
	if _, err := NewManager(PermRead).Run(context.Background(), "get_moisture", ""); err == nil {
		t.Error("expected error without a configured reader")
	}
}

func TestGetMoistureReportsReaderError(t *testing.T) {
	m := NewManager(PermRead)
	m.ConfigureMoisture(fakeMoisture{err: errors.New("no data")})

	if _, err := m.Run(context.Background(), "get_moisture", ""); err == nil {
		t.Error("expected reader error")
	}
}
