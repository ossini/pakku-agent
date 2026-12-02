package moisture

import "testing"

func TestLatestWithoutReading(t *testing.T) {
	if _, err := (&Reader{}).Latest(); err == nil {
		t.Error("expected error before the first reading")
	}
}

func TestHandleStoresMeasurement(t *testing.T) {
	r := &Reader{}
	if !r.handle([]byte(`{"raw":512,"pct":37}`)) {
		t.Fatal("expected valid sensor data")
	}
	m, err := r.Latest()
	if err != nil {
		t.Fatal(err)
	}
	if m.Raw != 512 || m.Pct != 37 {
		t.Errorf("got raw %d, pct %d", m.Raw, m.Pct)
	}
	if m.At.IsZero() {
		t.Error("expected a timestamp")
	}
}

func TestHandleRejectsInvalidData(t *testing.T) {
	if (&Reader{}).handle([]byte("not json")) {
		t.Error("expected invalid data to be rejected")
	}
}
