//go:build windows && amd64

// Copyright 2026 workturnedplay
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package wincoe

import (
	"fmt"
	"math"
	"unsafe"

	"golang.org/x/sys/windows"
)

// What's needed to use an EDIT control.
const (
	WS_BORDER = 0x00800000

	ES_AUTOHSCROLL = 0x0080
	ES_NUMBER      = 0x2000

	EM_SETLIMITTEXT = 0x00C5
	EN_CHANGE       = 0x0300

	WM_GETTEXT      = 0x000D
	WM_CTLCOLOREDIT = 0x0133
)

var procGdiSetBkColor = NewBoundProc2(Gdi32, "SetBkColor", CheckGDIError)

// GdiSetBkColor sets the color behind text drawn with an opaque background.
func GdiSetBkColor(hdc windows.Handle, color uint32) WinResult {
	return procGdiSetBkColor.Call(uintptr(hdc), uintptr(color))
}

// GetWindowText returns the text of a window or control of the calling process, cut to maxChars UTF-16 units.
func GetWindowText(hwnd windows.Handle, maxChars int) (string, error) {
	if maxChars < 1 || maxChars >= math.MaxInt32 {
		return "", fmt.Errorf("GetWindowText(HWND=0x%X): bad maxChars %d: %w", hwnd, maxChars, windows.ERROR_INVALID_PARAMETER)
	}
	// WM_GETTEXT answers 0 both for an empty text and for a failure, so rule out the likely failure up front.
	if !IsWindow(hwnd) {
		return "", fmt.Errorf("GetWindowText(HWND=0x%X): %w", hwnd, windows.ERROR_INVALID_WINDOW_HANDLE)
	}
	buf := make([]uint16, maxChars+1)
	n := SendMessage(hwnd, WM_GETTEXT, uintptr(len(buf)), uintptr(unsafe.Pointer(&buf[0])))
	return windows.UTF16ToString(buf[:min(n, uintptr(maxChars))]), nil // #nosec G115 -- maxChars was checked above
}