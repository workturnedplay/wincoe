//go:build windows && amd64

package wincoe

import (
	"testing"

	"golang.org/x/sys/windows"
)

func TestGetProcessWorkingSetSizeExOwnProcess(t *testing.T) {
	var minSize, maxSize uintptr
	var flags uint32
	if res := GetProcessWorkingSetSizeEx(GetCurrentProcess(), &minSize, &maxSize, &flags); res.Failed() {
		t.Fatalf("GetProcessWorkingSetSizeEx: %v", res.Err)
	}
	if minSize == 0 || maxSize < minSize {
		t.Errorf("implausible limits: min=%d max=%d flags=0x%X", minSize, maxSize, flags)
	}
}

func TestGetProcessWorkingSetSizeExNilPointer(t *testing.T) {
	var size uintptr
	var flags uint32
	for name, res := range map[string]WinResult{
		"min":   GetProcessWorkingSetSizeEx(GetCurrentProcess(), nil, &size, &flags),
		"max":   GetProcessWorkingSetSizeEx(GetCurrentProcess(), &size, nil, &flags),
		"flags": GetProcessWorkingSetSizeEx(GetCurrentProcess(), &size, &size, nil),
	} {
		if res.Succeeded() || !res.ErrIs(windows.ERROR_INVALID_PARAMETER) {
			t.Errorf("nil %s pointer must be refused with ERROR_INVALID_PARAMETER, got %v", name, res)
		}
	}
}