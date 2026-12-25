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
	"unsafe"

	"golang.org/x/sys/windows"
)

// MSGFLT_ALLOW is ChangeWindowMessageFilterEx's action that lets a message through UIPI.
const MSGFLT_ALLOW = 1

var (
	procRegisterWindowMessage       = NewBoundProc1(User32, "RegisterWindowMessageW", CheckZero)
	procChangeWindowMessageFilterEx = NewBoundProc4(User32, "ChangeWindowMessageFilterEx", CheckBool)
)

// RegisterWindowMessage returns the system-wide message id of name, the same for every caller of that name.
func RegisterWindowMessage(name string) (uint32, error) {
	namePtr, err := windows.UTF16PtrFromString(name)
	if err != nil {
		return 0, fmt.Errorf("RegisterWindowMessage: converting %q to UTF-16: %w", name, err)
	}
	res := procRegisterWindowMessage.Call(uintptr(unsafe.Pointer(namePtr)))
	if res.Failed() {
		return 0, fmt.Errorf("RegisterWindowMessage(%q) failed: %w", name, res.Err)
	}
	return lowDWORD(res.R1), nil
}

// AllowWindowMessage lets hwnd receive msg from processes of a lower integrity level (which UIPI would otherwise drop).
func AllowWindowMessage(hwnd windows.Handle, msg uint32) error {
	res := procChangeWindowMessageFilterEx.Call(uintptr(hwnd), uintptr(msg), MSGFLT_ALLOW, 0)
	if res.Failed() {
		return fmt.Errorf("AllowWindowMessage(HWND=0x%X, msg=0x%X) failed: %w", hwnd, msg, res.Err)
	}
	return nil
}