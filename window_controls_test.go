//go:build windows && amd64

package wincoe

import (
	"testing"
	"unsafe"
)

func TestWindowControlStructSizes(t *testing.T) {
	tests := []struct {
		name      string
		got, want uintptr
	}{
		{"LOGFONT", unsafe.Sizeof(LOGFONT{}), 92},
		{"NONCLIENTMETRICS", unsafe.Sizeof(NONCLIENTMETRICS{}), 504},
		{"SCROLLINFO", unsafe.Sizeof(SCROLLINFO{}), 28},
		{"MINMAXINFO", unsafe.Sizeof(MINMAXINFO{}), 40},
		{"SIZE", unsafe.Sizeof(SIZE{}), 8},
		{"NMHDR", unsafe.Sizeof(NMHDR{}), 24},
		{"NMCUSTOMDRAW", unsafe.Sizeof(NMCUSTOMDRAW{}), 80},
		{"HIGHCONTRAST", unsafe.Sizeof(HIGHCONTRAST{}), 16},
	}
	for _, tt := range tests {
		if tt.got != tt.want {
			t.Errorf("%s is %d bytes, the 64-bit Win32 layout is %d", tt.name, tt.got, tt.want)
		}
	}
}

func TestNonClientMetricsForDpi(t *testing.T) {
	ncm, res := GetNonClientMetricsForDpi(96)
	if res.Failed() {
		t.Fatalf("GetNonClientMetricsForDpi: %v", res.Err)
	}
	font, fontRes := CreateFontIndirect(&ncm.LfMessageFont)
	if fontRes.Failed() {
		t.Fatalf("CreateFontIndirect: %v", fontRes.Err)
	}
	if delRes := GdiDeleteObject(font); delRes.Failed() {
		t.Errorf("GdiDeleteObject: %v", delRes.Err)
	}
}
