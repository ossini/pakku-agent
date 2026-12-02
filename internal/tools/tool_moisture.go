package tools

import (
	"context"
	"errors"
	"fmt"
	"time"

	"pakku-agent/internal/moisture"
)

type MoistureReader interface {
	Latest() (moisture.Measurement, error)
}

func init() {
	register(moistureTool(nil))
}

// ConfigureMoisture binds the initialized reader to this manager's moisture tool.
func (m *Manager) ConfigureMoisture(reader MoistureReader) {
	for i := range m.Tools {
		if m.Tools[i].Name == "get_moisture" {
			m.Tools[i] = moistureTool(reader)
			return
		}
	}
}

func moistureTool(reader MoistureReader) Tool {
	return Tool{
		Name:        "get_moisture",
		Title:       "Bodenfeuchte abrufen",
		Description: "Returns the latest soil moisture reading: a percentage and the raw sensor value. The sensor is an ESP32 reachable over Bluetooth.",
		Permission:  PermRead,
		Parameters: map[string]any{
			"type":       "object",
			"properties": map[string]any{},
		},
		Run: func(ctx context.Context, _ string) (Result, error) {
			if err := ctx.Err(); err != nil {
				return Result{}, err
			}
			if reader == nil {
				return Result{}, errors.New("moisture sensor is not configured")
			}
			m, err := reader.Latest()
			if err != nil {
				return Result{}, err
			}
			text := fmt.Sprintf("Soil moisture is %d%% (raw %d).", m.Pct, m.Raw)
			if !m.At.IsZero() {
				text = fmt.Sprintf("Soil moisture is %d%% (raw %d, measured %s ago).", m.Pct, m.Raw, time.Since(m.At).Round(time.Second))
			}
			return Result{Text: text}, nil
		},
	}
}
