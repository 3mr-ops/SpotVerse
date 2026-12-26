//go:build windows

package device

import (
	"errors"
	"reflect"
	"syscall"
	"testing"
	"unsafe"
)

// IID_IDXGIDevice
var iidIDXGIDevice = [16]byte{0xfa, 0x77, 0xec, 0x54, 0x77, 0x13, 0xe6, 0x44, 0x8c, 0x32, 0x88, 0xfd, 0x5f, 0x44, 0xc8, 0x4c}

// call calls method i of the COM interface obj.
func call(obj uintptr, i int, args ...uintptr) uintptr {
	vtbl := *(*uintptr)(*(*unsafe.Pointer)(unsafe.Pointer(&obj)))
	fn := *(*uintptr)(unsafe.Add(*(*unsafe.Pointer)(unsafe.Pointer(&vtbl)), i*int(unsafe.Sizeof(uintptr(0)))))
	r, _, _ := syscall.SyscallN(fn, append([]uintptr{obj}, args...)...)
	return r
}

// TestNew checks that New gives a device and a context, and that the device
// is a DXGI device, which DirectComposition needs.
func TestNew(t *testing.T) {
	device, context, software, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer call(device, 2)
	defer call(context, 2)
	if device == 0 || context == 0 {
		t.Fatalf("device %#x, context %#x", device, context)
	}
	var dxgi uintptr
	if hr := call(device, 0, uintptr(unsafe.Pointer(&iidIDXGIDevice)), uintptr(unsafe.Pointer(&dxgi))); int32(uint32(hr)) < 0 {
		t.Fatalf("the device is no DXGI device: %#x", uint32(hr))
	}
	call(dxgi, 2)
	t.Logf("software (WARP): %v", software)
}

// TestNewOnGPUDriverThreadPolicy checks that an unsupported threading hint
// never loses the ordinary hardware fallback, nor substitutes WARP.
func TestNewOnGPUDriverThreadPolicy(t *testing.T) {
	for _, tc := range []struct {
		name                               string
		optOut, rejectHint, rejectHardware bool
		wantFlags                          []uintptr
		wantErr                            bool
	}{
		{"hint accepted", false, false, false, []uintptr{8}, false},
		{"hint rejected", false, true, false, []uintptr{8, 0}, false},
		{"normal device rejected", false, true, true, []uintptr{8, 0}, true},
		{"process compatibility override", true, false, false, []uintptr{0}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var flags []uintptr
			failure := errors.New("test device unavailable")
			makeDevice := func(flag uintptr, drivers ...uintptr) (uintptr, uintptr, bool, error) {
				flags = append(flags, flag)
				if !reflect.DeepEqual(drivers, []uintptr{hardware}) {
					t.Fatalf("driver selection %v", drivers)
				}
				if flag == 8 && tc.rejectHint || flag == 0 && tc.rejectHardware {
					return 0, 0, false, failure
				}
				return 4, 5, false, nil
			}
			d, c, err := newOnGPU(makeDevice, tc.optOut)
			if !reflect.DeepEqual(flags, tc.wantFlags) || (err != nil) != tc.wantErr {
				t.Fatalf("flags %v, err %v", flags, err)
			}
			if !tc.wantErr && (d != 4 || c != 5) {
				t.Fatalf("device %v, context %v", d, c)
			}
		})
	}
}
