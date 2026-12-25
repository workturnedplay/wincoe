//go:build windows && amd64

package wincoe

import "testing"

func TestRegisterWindowMessage(t *testing.T) {
	first, err := RegisterWindowMessage("wincoe test message")
	if err != nil {
		t.Fatal(err)
	}
	if first < 0xC000 || first > 0xFFFF {
		t.Errorf("0x%X is outside the registered message range", first)
	}
	second, err := RegisterWindowMessage("wincoe test message")
	if err != nil || second != first {
		t.Errorf("the same name must give the same id: 0x%X vs 0x%X (err=%v)", first, second, err)
	}
}

func TestAllowWindowMessageInvalidWindow(t *testing.T) {
	if err := AllowWindowMessage(0xDEAD, WM_USER); err == nil {
		t.Error("an invalid window must be refused")
	}
}