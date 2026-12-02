// Command ultrasonic-probe takes a few distance readings from the HC-SR04
// module so the wiring and pin assignment can be checked on real hardware.
//
//	go run ./cmd/ultrasonic-probe [gpiochip]
package main

import (
	"fmt"
	"os"
	"time"

	"pakku-agent/internal/ultrasonic"
)

func main() {
	chip := "gpiochip0"
	if len(os.Args) > 1 {
		chip = os.Args[1]
	}

	sensor, err := ultrasonic.New(chip)
	if err != nil {
		fmt.Fprintf(os.Stderr, "open %s: %v\n", chip, err)
		os.Exit(1)
	}
	defer sensor.Close()

	fmt.Printf("HC-SR04 on %s (TRIG=BCM23, ECHO=BCM24), 5 readings\n", chip)
	for i := 1; i <= 5; i++ {
		m, err := sensor.Measure()
		if err != nil {
			fmt.Printf("  %d: %v\n", i, err)
		} else {
			fmt.Printf("  %d: %6.1f cm\n", i, m.DistanceCM)
		}
		time.Sleep(100 * time.Millisecond)
	}
}
