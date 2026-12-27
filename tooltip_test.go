//go:build windows && amd64

package wincoe

import (
	"errors"
	"testing"
	"unsafe"

	"golang.org/x/sys/windows"
)

func TestToolInfoSizes(t *testing.T) {
	if got := unsafe.Sizeof(TOOLINFO{}); got != 72 {
		t.Errorf("TOOLINFO is %d bytes, the 64-bit Win32 layout is 72", got)
	}
	if got := toolInfoSize(); got != 64 {
		t.Errorf("toolInfoSize() = %d, want 64", got)
	}
}

func TestInitCommonControlsBarClasses(t *testing.T) {
	if err := InitCommonControls(ICC_BAR_CLASSES); err != nil {
		t.Fatalf("InitCommonControls: %v", err)
	}
}

func TestTooltipRefusals(t *testing.T) {
	if err := AddTooltipTool(0, nil); !errors.Is(err, windows.ERROR_INVALID_PARAMETER) {
		t.Errorf("nil TOOLINFO: %v", err)
	}
	if err := AddTooltipTool(0, &TOOLINFO{}); !errors.Is(err, windows.ERROR_INVALID_WINDOW_HANDLE) {
		t.Errorf("AddTooltipTool on HWND 0: %v", err)
	}
	if err := SetTooltipToolRect(0, 0, 1, RECT{}); !errors.Is(err, windows.ERROR_INVALID_WINDOW_HANDLE) {
		t.Errorf("SetTooltipToolRect on HWND 0: %v", err)
	}
}