//go:build windows && amd64

package wincoe

import "testing"

func TestGetDCReleaseDC(t *testing.T) {
	hdc, res := GetDC(0)
	if res.Failed() || hdc == 0 {
		t.Fatalf("GetDC(0) must give the screen DC: %v", res.Err)
	}
	if !ReleaseDC(0, hdc) {
		t.Error("the screen DC must be released")
	}
}

func TestGetDCInvalidWindowFails(t *testing.T) {
	if hdc, res := GetDC(0xDEAD); res.Succeeded() {
		t.Errorf("an invalid window must not give a DC, got 0x%X", hdc)
	}
}