//go:build windows && amd64

package wincoe

import (
	"runtime"
	"testing"
	"unsafe"

	"golang.org/x/sys/windows"
)

func TestGUIThreadInfoSize(t *testing.T) {
	if got := unsafe.Sizeof(GUITHREADINFO{}); got != 72 {
		t.Fatalf("GUITHREADINFO is %d bytes, the 64-bit Win32 layout is 72", got)
	}
}

func TestGetGUIThreadInfoNilPointer(t *testing.T) {
	res := GetGUIThreadInfo(1, nil)
	if res.Succeeded() || !res.ErrIs(windows.ERROR_INVALID_PARAMETER) {
		t.Fatalf("a nil pointer must be refused with ERROR_INVALID_PARAMETER, got %+v", res)
	}
}

func TestGetGUIThreadInfoOwnThread(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	var gti GUITHREADINFO
	res := GetGUIThreadInfo(windows.GetCurrentThreadId(), &gti)
	if res.Failed() {
		t.Skipf("GetGUIThreadInfo isn't answered for a thread without a GUI state on this machine: %v", res.Err)
	}
	if gti.CbSize != uint32(unsafe.Sizeof(gti)) {
		t.Errorf("CbSize = %d, want %d", gti.CbSize, unsafe.Sizeof(gti))
	}
	if gti.Flags&GUI_INMOVESIZE != 0 {
		t.Errorf("a test thread can't be inside a move/size loop, flags 0x%X", gti.Flags)
	}
}