//go:build windows && amd64

package wincoe

import (
	"errors"
	"testing"
)

func TestFindPresentDevices_NilMatch(t *testing.T) {
	if _, err := FindPresentDevices(nil); err == nil {
		t.Fatal("expected an error for a nil match func")
	}
}

func TestFindPresentDevices_EnumeratesSomething(t *testing.T) {
	devices, err := FindPresentDevices(func(string) bool { return true })
	if err != nil {
		t.Fatalf("FindPresentDevices failed: %v", err)
	}
	if len(devices) == 0 {
		t.Fatal("expected at least one present device on a running Windows machine")
	}
	for _, d := range devices {
		if d.InstanceID == "" {
			t.Fatalf("got a device with an empty instance ID: %+v", d)
		}
	}
}

func TestRestartDevice_EmptyID(t *testing.T) {
	if err := RestartDevice("  "); err == nil {
		t.Fatal("expected an error for an empty instance ID")
	}
}

func TestRestartDevice_NotFound(t *testing.T) {
	err := RestartDevice(`ROOT\WINCOE_TEST\THIS_DOES_NOT_EXIST`)
	if !errors.Is(err, ErrDeviceNotFound) {
		t.Fatalf("expected ErrDeviceNotFound, got: %v", err)
	}
}