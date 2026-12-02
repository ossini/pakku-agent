package tools

import (
	"context"
	"errors"
	"fmt"
	"math"
	"time"

	"pakku-agent/internal/ultrasonic"
)

type WaterLevelSensor interface {
	Measure() (ultrasonic.Measurement, error)
}

func init() {
	register(waterLevelTool(nil))
}

// ConfigureWaterLevel binds the initialized sensor to this manager's water level tool.
func (m *Manager) ConfigureWaterLevel(sensor WaterLevelSensor) {
	for i := range m.Tools {
		if m.Tools[i].Name == "get_water_level" {
			m.Tools[i] = waterLevelTool(sensor)
			return
		}
	}
}

func waterLevelTool(sensor WaterLevelSensor) Tool {
	return Tool{
		Name:        "get_water_level",
		Title:       "Wasserstand abrufen",
		Description: "Measures the water level with an HC-SR04 ultrasonic sensor mounted above the water surface. Returns the distance from the sensor to the water surface in centimetres.",
		Permission:  PermRead,
		Parameters: map[string]any{
			"type":       "object",
			"properties": map[string]any{},
		},
		Run: func(ctx context.Context, _ string) (Result, error) {
			if err := ctx.Err(); err != nil {
				return Result{}, err
			}
			if sensor == nil {
				return Result{}, errors.New("water level sensor is not configured")
			}
			m, err := sensor.Measure()
			if err != nil {
				return Result{}, err
			}
			cm := int(math.Round(m.DistanceCM))
			text := fmt.Sprintf("Water level: the water surface is %d cm below the sensor.", cm)
			if !m.At.IsZero() {
				text = fmt.Sprintf("Water level: the water surface is %d cm below the sensor (measured %s ago).", cm, time.Since(m.At).Round(time.Second))
			}
			return Result{Text: text}, nil
		},
	}
}
