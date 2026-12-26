package app

import (
	"syscall"
	"unsafe"
)

var (
	deskComCtl         = syscall.NewLazyDLL("comctl32.dll")
	deskSetSubclass    = deskComCtl.NewProc("SetWindowSubclass")
	deskRemoveSubclass = deskComCtl.NewProc("RemoveWindowSubclass")
	deskDefSubclass    = deskComCtl.NewProc("DefSubclassProc")
	deskUser32         = syscall.NewLazyDLL("user32.dll")
	deskCursor         = deskUser32.NewProc("GetCursorPos")
	deskMonitorAt      = deskUser32.NewProc("MonitorFromPoint")
	deskMonitorOfRect  = deskUser32.NewProc("MonitorFromRect")
	deskMonitorInfo    = deskUser32.NewProc("GetMonitorInfoW")
	deskMonitorDPI     = syscall.NewLazyDLL("shcore.dll").NewProc("GetDpiForMonitor")
	deskWindowDPI      = deskUser32.NewProc("GetDpiForWindow")
	deskSnapCallback   uintptr
	deskSnapWindows    = map[uintptr]*deskSnapWindow{}
)

func init() { deskSnapCallback = syscall.NewCallback(deskSnapWndProc) }

type deskSnapWindow struct {
	desk *desk
	drag deskSnapDrag
}

const deskSubclassID = 0x535644

// installDeskDragSnap listens to the native move loop used by DragWindow.
// WM_MOVING supplies a physical, signed rectangle even across DPI changes.
func installDeskDragSnap(d *desk) {
	installDeskDragSnapHandle(d, d.win.NativeHandle())
}

func installDeskDragSnapHandle(d *desk, hwnd uintptr) {
	if deskSetSubclass.Find() != nil || deskDefSubclass.Find() != nil || deskRemoveSubclass.Find() != nil {
		return
	}

	if hwnd == 0 {
		return
	}
	if ok, _, _ := deskSetSubclass.Call(hwnd, deskSnapCallback, deskSubclassID, 0); ok != 0 {
		deskSnapWindows[hwnd] = &deskSnapWindow{desk: d}
	}
}

func deskSnapWndProc(hwnd, msg, wparam, lparam, id, ref uintptr) uintptr {
	const (
		wmMoving        = 0x0216
		wmEnterSizeMove = 0x0231
		wmExitSizeMove  = 0x0232
		wmNCDestroy     = 0x0082
	)
	if w := deskSnapWindows[hwnd]; w != nil {
		switch msg {
		case wmEnterSizeMove:
			w.desk.nativeMove = true
			w.drag.reset()
			w.desk.guideForDrag(0)
		case wmExitSizeMove:
			w.desk.nativeMove = false
			w.drag.reset()
			w.desk.guideForDrag(0)
			w.desk.syncTopDock()
		case wmMoving:
			if lparam != 0 && !w.desk.a.settings.DeskLocked {
				// WM_MOVING's RECT is valid for this callback only.
				rect := (*deskSnapRect)(unsafe.Pointer(lparam))
				mon, work, dpi, ok := deskDragMonitor(hwnd, rect)
				if ok {
					*rect = w.drag.place(*rect, work, mon, dpi)
					w.desk.guideForDrag(w.drag.guide)
					w.desk.setTopDock(deskNearTop(rect.top-work.top, dpi, w.desk.topDock))
					return 1
				}
				w.desk.guideForDrag(0)
			}
		case wmNCDestroy:
			delete(deskSnapWindows, hwnd)
			deskRemoveSubclass.Call(hwnd, deskSnapCallback, id)
		}
	}
	result, _, _ := deskDefSubclass.Call(hwnd, msg, wparam, lparam)
	return result
}

// Prefer the display the pointer is dragging onto. RECT and work area
// stay in the same native coordinate space; DPI only scales the magnet.
func deskDragMonitor(hwnd uintptr, rect *deskSnapRect) (uintptr, deskSnapRect, uint32, bool) {
	const nearest = 2
	var point struct{ x, y int32 }
	var monitor uintptr
	if ok, _, _ := deskCursor.Call(uintptr(unsafe.Pointer(&point))); ok != 0 {
		packed := uint64(uint32(point.x)) | uint64(uint32(point.y))<<32
		monitor, _, _ = deskMonitorAt.Call(uintptr(packed), nearest)
	}
	if monitor == 0 {
		monitor, _, _ = deskMonitorOfRect.Call(uintptr(unsafe.Pointer(rect)), nearest)
	}
	info := struct {
		size         uint32
		screen, work deskSnapRect
		flags        uint32
	}{size: 40}
	if monitor == 0 {
		return 0, deskSnapRect{}, 96, false
	}
	if ok, _, _ := deskMonitorInfo.Call(monitor, uintptr(unsafe.Pointer(&info))); ok == 0 {
		return 0, deskSnapRect{}, 96, false
	}
	var x, y uint32
	if deskMonitorDPI.Find() == nil {
		if hr, _, _ := deskMonitorDPI.Call(monitor, 0, uintptr(unsafe.Pointer(&x)), uintptr(unsafe.Pointer(&y))); hr != 0 {
			x = 0
		}
	}
	if x == 0 && deskWindowDPI.Find() == nil {
		if dpi, _, _ := deskWindowDPI.Call(hwnd); dpi != 0 {
			x = uint32(dpi)
		}
	}
	if x == 0 {
		x = 96
	}
	return monitor, info.work, x, true
}
