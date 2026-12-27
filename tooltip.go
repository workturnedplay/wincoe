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
	"errors"
	"fmt"
	"unsafe"

	"golang.org/x/sys/windows"
)

// What's needed to give controls tooltips.

const (
	// TOOLTIPS_CLASS is the window class of the tooltip common control, registered by InitCommonControls(ICC_BAR_CLASSES).
	TOOLTIPS_CLASS = "tooltips_class32"

	ICC_BAR_CLASSES = 0x00000004

	TTS_ALWAYSTIP = 0x01
	TTS_NOPREFIX  = 0x02

	TTF_IDISHWND = 0x0001
	TTF_SUBCLASS = 0x0010

	TTM_SETDELAYTIME   = WM_USER + 3
	TTM_SETMAXTIPWIDTH = WM_USER + 24
	TTM_ADDTOOL        = WM_USER + 50 // the W version
	TTM_NEWTOOLRECT    = WM_USER + 52 // the W version

	TTDT_AUTOPOP = 2
)

// Comctl32 is loaded lazily, only programs that use a common control pay for it.
var Comctl32 = windows.NewLazySystemDLL("comctl32.dll")

var procInitCommonControlsEx = NewLazyBoundProc1(Comctl32, "InitCommonControlsEx", CheckBool)

// ErrTooltipRefused is wrapped by AddTooltipTool when the tooltip control didn't take the tool.
var ErrTooltipRefused = errors.New("the tooltip control didn't accept the tool")

// INITCOMMONCONTROLSEX is InitCommonControlsEx's argument.
type INITCOMMONCONTROLSEX struct {
	DwSize uint32
	DwICC  uint32
}

// TOOLINFO is TTTOOLINFOW (72 bytes on 64-bit Windows).
type TOOLINFO struct {
	CbSize     uint32
	UFlags     uint32
	Hwnd       windows.Handle
	UId        uintptr
	Rect       RECT
	Hinst      windows.Handle
	LpszText   *uint16
	LParam     uintptr
	LpReserved uintptr
}

// toolInfoSize is TTTOOLINFOW_V2_SIZE, ie. without the trailing LpReserved: comctl32 5.82 (no manifest) and 6 both
// accept it, the full size only the latter.
func toolInfoSize() uint32 { return uint32(unsafe.Offsetof(TOOLINFO{}.LpReserved)) }

// InitCommonControls registers the common control window classes selected by the ICC_* flags.
func InitCommonControls(classes uint32) error {
	if err := procInitCommonControlsEx.Find(); err != nil {
		return fmt.Errorf("InitCommonControls: %w", err)
	}
	icc := INITCOMMONCONTROLSEX{DwICC: classes}
	icc.DwSize = uint32(unsafe.Sizeof(icc))
	if res := procInitCommonControlsEx.Call(uintptr(unsafe.Pointer(&icc))); res.Failed() {
		return fmt.Errorf("InitCommonControlsEx(0x%X) failed: %w", classes, res.Err)
	}
	return nil
}

// AddTooltipTool registers a tool with a tooltip control (ti.CbSize is set here). The control copies the text.
func AddTooltipTool(tooltip windows.Handle, ti *TOOLINFO) error {
	if ti == nil {
		return fmt.Errorf("AddTooltipTool: nil TOOLINFO pointer: %w", windows.ERROR_INVALID_PARAMETER)
	}
	if !IsWindow(tooltip) {
		return fmt.Errorf("AddTooltipTool(HWND=0x%X): %w", tooltip, windows.ERROR_INVALID_WINDOW_HANDLE)
	}
	ti.CbSize = toolInfoSize()
	if SendMessage(tooltip, TTM_ADDTOOL, 0, uintptr(unsafe.Pointer(ti))) == 0 {
		return fmt.Errorf("AddTooltipTool(HWND=0x%X, id=0x%X): %w", tooltip, ti.UId, ErrTooltipRefused)
	}
	return nil
}

// SetTooltipToolRect moves the area of the rectangle tool id of owner. The message itself reports no result.
func SetTooltipToolRect(tooltip, owner windows.Handle, id uintptr, rect RECT) error {
	if !IsWindow(tooltip) {
		return fmt.Errorf("SetTooltipToolRect(HWND=0x%X): %w", tooltip, windows.ERROR_INVALID_WINDOW_HANDLE)
	}
	ti := TOOLINFO{CbSize: toolInfoSize(), Hwnd: owner, UId: id, Rect: rect}
	_ = SendMessage(tooltip, TTM_NEWTOOLRECT, 0, uintptr(unsafe.Pointer(&ti)))
	return nil
}