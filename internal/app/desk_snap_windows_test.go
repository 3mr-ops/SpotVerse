package app

import (
	"runtime"
	"syscall"
	"testing"
	"unsafe"
)

// Exercise the actual Windows subclass with a hidden test window: the
// moving rectangle changes, and releasing clears the visible guide.
func TestDeskSnapWindowsMoveHook(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	class, _ := syscall.UTF16PtrFromString("STATIC")
	create, destroy, send := deskUser32.NewProc("CreateWindowExW"), deskUser32.NewProc("DestroyWindow"), deskUser32.NewProc("SendMessageW")
	hwnd, _, err := create.Call(0, uintptr(unsafe.Pointer(class)), 0, 0x80000000, 0, 0, 200, 100, 0, 0, 0, 0)
	if hwnd == 0 {
		t.Skip("no native test window:", err)
	}
	defer destroy.Call(hwnd)
	d := &desk{a: &app{}}
	installDeskDragSnapHandle(d, hwnd)
	if deskSnapWindows[hwnd] == nil {
		t.Fatal("Windows drag subclass did not attach")
	}
	var candidate deskSnapRect
	_, work, _, ok := deskDragMonitor(hwnd, &candidate)
	if !ok {
		t.Skip("no desktop monitor work area")
	}
	x, y := work.left+(work.right-work.left-200)/2, work.top+(work.bottom-work.top-100)/2
	candidate = deskSnapRect{x + 4, y - 4, x + 204, y + 96}
	send.Call(hwnd, 0x0231, 0, 0)
	if result, _, _ := send.Call(hwnd, 0x0216, 0, uintptr(unsafe.Pointer(&candidate))); result != 1 {
		t.Fatal("Windows did not handle the proposed drag")
	}
	if candidate.left != x || candidate.top != y || d.dragGuide != deskGuideX|deskGuideY {
		t.Fatalf("native drag produced %+v and guide %v, want center (%v,%v)", candidate, d.dragGuide, x, y)
	}
	for _, edge := range []struct {
		x     int32
		guide deskGuide
	}{
		{work.left, deskGuideLeft}, {work.right - 200, deskGuideRight},
	} {
		candidate = deskSnapRect{edge.x + 4, y - 4, edge.x + 204, y + 96}
		if result, _, _ := send.Call(hwnd, 0x0216, 0, uintptr(unsafe.Pointer(&candidate))); result != 1 {
			t.Fatal("Windows did not handle edge drag")
		}
		if candidate.left != edge.x || candidate.top != y || d.dragGuide != edge.guide|deskGuideY {
			t.Fatalf("native drag produced %+v and guide %v, want edge %d with guide %v", candidate, d.dragGuide, edge.x, edge.guide)
		}
	}
	candidate = deskSnapRect{x + 4, work.top + 4, x + 204, work.top + 104}
	if shift, _, _ := send.Call(hwnd, 0x0216, 0, uintptr(unsafe.Pointer(&candidate))); shift != 1 {
		t.Fatal("Windows did not handle the top edge drag")
	}
	if candidate.left != x || candidate.top != work.top || d.dragGuide != deskGuideX|deskGuideTop || !d.topDock {
		t.Fatalf("native top edge produced %+v and guide %v, dock %t; want top %d", candidate, d.dragGuide, d.topDock, work.top)
	}
	set, get := deskUser32.NewProc("SetWindowPos"), deskUser32.NewProc("GetWindowRect")
	const showNoActivate = 0x0014 // SWP_NOZORDER | SWP_NOACTIVATE
	if ok, _, _ := set.Call(hwnd, 0, uintptr(candidate.left), uintptr(candidate.top), 200, 100, showNoActivate); ok == 0 {
		t.Fatal("Windows rejected the snapped top position")
	}
	var actual deskSnapRect
	if ok, _, _ := get.Call(hwnd, uintptr(unsafe.Pointer(&actual))); ok == 0 || actual.top != work.top {
		t.Fatalf("window did not reach actual work-area top: %+v, want %d", actual, work.top)
	}
	send.Call(hwnd, 0x0232, 0, 0)
	if d.dragGuide != 0 || !d.topDock {
		t.Fatal("release lost the docked content alignment or left the native guide")
	}
	send.Call(hwnd, 0x0232, 0, 0)
	if d.dragGuide != 0 {
		t.Fatal("native drag release left the guide active")
	}
}
