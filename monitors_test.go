//go:build windows && amd64

package wincoe

import (
	"errors"
	"sync"
	"testing"
)

func TestEnumerateMonitors(t *testing.T) {
	mons, err := EnumerateMonitors()
	if errors.Is(err, ErrNoMonitors) {
		t.Skipf("no monitor on this machine (headless runner?): %v", err)
	}
	if err != nil {
		t.Fatalf("EnumerateMonitors: %v", err)
	}
	primaries := 0
	for i, m := range mons {
		if m.Handle == 0 {
			t.Errorf("monitor #%d: zero handle", i)
		}
		if m.Rect.Right <= m.Rect.Left || m.Rect.Bottom <= m.Rect.Top {
			t.Errorf("monitor #%d: empty rect %+v", i, m.Rect)
		}
		if m.Work.Left < m.Rect.Left || m.Work.Top < m.Rect.Top || m.Work.Right > m.Rect.Right || m.Work.Bottom > m.Rect.Bottom {
			t.Errorf("monitor #%d: work area %+v not inside rect %+v", i, m.Work, m.Rect)
		}
		if (m.DPI == 0) == (m.DPIErr == nil) {
			t.Errorf("monitor #%d: DPI=%d DPIErr=%v: exactly one of them must be set", i, m.DPI, m.DPIErr)
		}
		if m.Primary {
			primaries++
		}
	}
	if primaries != 1 {
		t.Errorf("expected exactly one primary monitor, got %d of %d", primaries, len(mons))
	}
}

// The callback has to reach its collector through a package variable, so concurrent callers must be serialized
// and must never see each other's monitors (also run this with -race).
func TestEnumerateMonitorsConcurrent(t *testing.T) {
	base, err := EnumerateMonitors()
	if errors.Is(err, ErrNoMonitors) {
		t.Skipf("no monitor on this machine: %v", err)
	}
	if err != nil {
		t.Fatalf("EnumerateMonitors: %v", err)
	}

	const goroutines, iterations = 8, 20
	var wg sync.WaitGroup
	errCh := make(chan error, goroutines*iterations)
	for g := 0; g < goroutines; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < iterations; i++ {
				mons, enumErr := EnumerateMonitors()
				if enumErr != nil {
					errCh <- enumErr
					return
				}
				if len(mons) != len(base) {
					errCh <- errors.New("a concurrent EnumerateMonitors saw a different number of monitors")
					return
				}
			}
		}()
	}
	wg.Wait()
	close(errCh)
	for e := range errCh {
		t.Error(e)
	}
	if monitorEnumCur != nil {
		t.Error("monitorEnumCur must be nil again once no enumeration is running")
	}
}

func TestGetDpiForMonitorInvalidHandleFails(t *testing.T) {
	var x, y uint32
	if res := GetDpiForMonitor(0, MDT_EFFECTIVE_DPI, &x, &y); res.Succeeded() {
		t.Fatalf("a NULL monitor handle must fail, got dpi %d,%d", x, y)
	}
}