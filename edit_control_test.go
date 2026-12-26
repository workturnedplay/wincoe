//go:build windows && amd64

package wincoe

import (
	"errors"
	"testing"

	"golang.org/x/sys/windows"
)

func TestGetWindowTextRefusals(t *testing.T) {
	if _, err := GetWindowText(0, 10); !errors.Is(err, windows.ERROR_INVALID_WINDOW_HANDLE) {
		t.Errorf("HWND 0: %v", err)
	}
	if _, err := GetWindowText(0, 0); !errors.Is(err, windows.ERROR_INVALID_PARAMETER) {
		t.Errorf("maxChars 0: %v", err)
	}
}