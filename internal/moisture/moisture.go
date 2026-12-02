package moisture

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"

	"tinygo.org/x/bluetooth"
)

const (
	serviceID = "6e400001-b5a3-f393-e0a9-e50e24dcca9e"
	charID    = "6e400002-b5a3-f393-e0a9-e50e24dcca9e"

	readBufferSize = 64
	reconnectDelay = 5 * time.Second
	staleAfter     = 20 * time.Second
)

type Measurement struct {
	Raw int       `json:"raw"`
	Pct int       `json:"pct"`
	At  time.Time `json:"-"`
}

// Reader keeps a BLE connection to the sensor and caches the latest reading.
type Reader struct {
	deviceName string
	service    bluetooth.UUID
	char       bluetooth.UUID

	cancel context.CancelFunc
	done   chan struct{}

	mu     sync.RWMutex
	latest Measurement
	has    bool
	err    error
}

func New(deviceName string) (*Reader, error) {
	if deviceName == "" {
		return nil, errors.New("moisture: device name is required")
	}
	service, err := bluetooth.ParseUUID(serviceID)
	if err != nil {
		return nil, fmt.Errorf("moisture: service UUID: %w", err)
	}
	char, err := bluetooth.ParseUUID(charID)
	if err != nil {
		return nil, fmt.Errorf("moisture: characteristic UUID: %w", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	r := &Reader{
		deviceName: deviceName,
		service:    service,
		char:       char,
		cancel:     cancel,
		done:       make(chan struct{}),
	}
	go r.run(ctx)
	return r, nil
}

func (r *Reader) Latest() (Measurement, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if !r.has {
		if r.err != nil {
			return Measurement{}, r.err
		}
		return Measurement{}, errors.New("moisture: no reading received yet")
	}
	return r.latest, nil
}

func (r *Reader) Close() error {
	r.cancel()
	<-r.done
	return nil
}

func (r *Reader) run(ctx context.Context) {
	defer close(r.done)
	for {
		if err := r.connect(ctx); err != nil && ctx.Err() == nil {
			r.setError(err)
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(reconnectDelay):
		}
	}
}

func (r *Reader) connect(ctx context.Context) error {
	adapter := bluetooth.DefaultAdapter
	if err := adapter.Enable(); err != nil {
		return fmt.Errorf("enable bluetooth: %w", err)
	}

	result, err := scan(ctx, adapter, r.deviceName)
	if err != nil {
		return err
	}

	dev, err := adapter.Connect(result.Address, bluetooth.ConnectionParams{})
	if err != nil {
		return fmt.Errorf("connect to %s: %w", r.deviceName, err)
	}
	defer dev.Disconnect()

	svcs, err := dev.DiscoverServices([]bluetooth.UUID{r.service})
	if err != nil {
		return fmt.Errorf("discover service: %w", err)
	}
	if len(svcs) == 0 {
		return fmt.Errorf("service %s not found", r.service)
	}
	chars, err := svcs[0].DiscoverCharacteristics([]bluetooth.UUID{r.char})
	if err != nil {
		return fmt.Errorf("discover characteristic: %w", err)
	}
	if len(chars) == 0 {
		return fmt.Errorf("characteristic %s not found", r.char)
	}
	char := chars[0]
	defer char.EnableNotifications(nil)

	events := make(chan struct{}, 1)
	if err := char.EnableNotifications(func(data []byte) {
		if r.handle(data) {
			select {
			case events <- struct{}{}:
			default:
			}
		}
	}); err != nil {
		return fmt.Errorf("enable notifications: %w", err)
	}

	buf := make([]byte, readBufferSize)
	if n, err := char.Read(buf); err == nil {
		r.handle(buf[:n])
	}

	r.clearError()
	last := time.Now()
	ticker := time.NewTicker(staleAfter / 2)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-events:
			last = time.Now()
		case <-ticker.C:
			if time.Since(last) > staleAfter {
				return errors.New("no data from sensor")
			}
		}
	}
}

func scan(ctx context.Context, adapter *bluetooth.Adapter, name string) (bluetooth.ScanResult, error) {
	found := make(chan bluetooth.ScanResult, 1)
	stop := make(chan struct{}, 1)
	finished := make(chan struct{})
	go func() {
		select {
		case <-ctx.Done():
		case <-stop:
		case <-finished:
			return
		}
		adapter.StopScan()
	}()

	err := adapter.Scan(func(_ *bluetooth.Adapter, result bluetooth.ScanResult) {
		if result.LocalName() != name {
			return
		}
		select {
		case found <- result:
		default:
		}
		select {
		case stop <- struct{}{}:
		default:
		}
	})
	close(finished)
	if err != nil {
		return bluetooth.ScanResult{}, fmt.Errorf("scan: %w", err)
	}

	select {
	case result := <-found:
		return result, nil
	default:
		if err := ctx.Err(); err != nil {
			return bluetooth.ScanResult{}, err
		}
		return bluetooth.ScanResult{}, fmt.Errorf("scan: device %s not found", name)
	}
}

func (r *Reader) handle(data []byte) bool {
	var m Measurement
	if err := json.Unmarshal(data, &m); err != nil {
		return false
	}
	m.At = time.Now()
	r.mu.Lock()
	r.latest = m
	r.has = true
	r.err = nil
	r.mu.Unlock()
	return true
}

func (r *Reader) setError(err error) {
	r.mu.Lock()
	r.err = err
	r.mu.Unlock()
}

func (r *Reader) clearError() {
	r.mu.Lock()
	r.err = nil
	r.mu.Unlock()
}
