//go:build windows

package app

import (
	"runtime"
	"testing"
	"unsafe"

	"golang.org/x/sys/windows"
)

func TestTaskbarShellFlyoutDoesNotCountAsFullscreen(t *testing.T) {
	for _, name := range []string{"StartMenuExperienceHost.exe", "SEARCHHOST.EXE", "ShellExperienceHost.exe", "TextInputHost.exe", "explorer.exe"} {
		if !isTaskbarShellFlyoutImage(name) {
			t.Errorf("%s would be eligible for fullscreen hiding", name)
		}
	}
	for _, name := range []string{"Codex.exe", "game.exe", "StartMenuExperienceHost.exe.bak"} {
		if isTaskbarShellFlyoutImage(name) {
			t.Errorf("%s was mistaken for a Windows shell flyout", name)
		}
	}
}

func TestTaskbarNativeStackRemainsAnchored(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	create := taskbarUser32.NewProc("CreateWindowExW")
	destroy := taskbarUser32.NewProc("DestroyWindow")
	class := windows.StringToUTF16Ptr("STATIC")
	newWindow := func() uintptr {
		hwnd, _, err := create.Call(0x08000080, uintptr(unsafe.Pointer(class)), 0, 0x80000000,
			32700, 32700, 160, 30, 0, 0, 0, 0)
		if hwnd == 0 {
			t.Fatalf("create disposable Windows test surface: %v", err)
		}
		return hwnd
	}
	bar := newWindow()
	defer destroy.Call(bar)
	player := newWindow()
	defer destroy.Call(player)
	cover := newWindow()
	defer destroy.Call(cover)
	foreground, _, _ := taskbarForeground.Call()
	place := func() {
		taskbarPlaceWindow(player, bar, 32700, 32700, 160, 30, taskbarShowWindow)
	}
	prev := func(hwnd uintptr) uintptr {
		v, _, _ := taskbarGetWindow.Call(hwnd, taskbarGWPrevious)
		return v
	}
	check := func(band bool) {
		t.Helper()
		if prev(bar) != player || taskbarIsTopmost(player) != band {
			t.Fatalf("player is not just above the taskbar in topmost=%v", band)
		}
		if visible, _, _ := taskbarIsVisible.Call(player); visible == 0 {
			t.Fatal("covered player should remain visible to Windows")
		}
	}
	for _, topmost := range []bool{false, true, false} {
		insert := ^uintptr(1) // HWND_NOTOPMOST
		if topmost {
			insert = ^uintptr(0)
		}
		const flags = taskbarNoMove | taskbarNoSize | taskbarNoActivate | taskbarNoOwnerOrder | taskbarShowWindow
		taskbarSetPos.Call(bar, insert, 0, 0, 0, 0, flags)
		taskbarSetPos.Call(cover, insert, 0, 0, 0, 0, flags)
		place()
		check(topmost)
		if prev(player) != cover {
			t.Fatal("a covering window was pushed below the player")
		}
		// Like a Start or desktop click raising the taskbar, the next
		// placement must repair the owner order, not hide or activate the widget.
		taskbarSetPos.Call(bar, cover, 0, 0, 0, 0, flags)
		taskbarPlaceWindow(player, bar, 0, 0, 0, 0, taskbarNoSize|taskbarNoMove)
		check(topmost)
		if prev(player) != cover {
			t.Fatal("restoring the stack disturbed the covering window")
		}
	}
	if current, _, _ := taskbarForeground.Call(); current != foreground {
		t.Fatal("placing the player unexpectedly changed foreground focus")
	}
}

// Start may leave a visible-to-Win32 but DWM-cloaked Explorer helper as
// the raw anchor. The player recovers above the bar without moving over
// the visible flyout or requiring a click to activate either window.
func TestTaskbarNativeStackSkipsCloakedStartHelper(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	create, destroy := taskbarUser32.NewProc("CreateWindowExW"), taskbarUser32.NewProc("DestroyWindow")
	class := windows.StringToUTF16Ptr("STATIC")
	var handles []uintptr
	defer func() {
		for _, v := range handles {
			destroy.Call(v)
		}
	}()
	window := func(w, h uintptr) uintptr {
		v, _, err := create.Call(0x08000080, uintptr(unsafe.Pointer(class)), 0, 0x80000000, 32700, 32700, w, h, 0, 0, 0, 0)
		if v == 0 {
			t.Fatalf("create fixture window: %v", err)
		}
		handles = append(handles, v)
		return v
	}
	bar, player, helper, flyout := window(160, 30), window(160, 30), window(1, 1), window(160, 30)
	fg, _, _ := taskbarForeground.Call()
	flags := uintptr(taskbarNoMove | taskbarNoSize | taskbarNoActivate | taskbarNoOwnerOrder | taskbarShowWindow)
	taskbarSetPos.Call(flyout, ^uintptr(0), 0, 0, 0, 0, flags)
	taskbarSetPos.Call(helper, flyout, 0, 0, 0, 0, flags)
	taskbarSetPos.Call(bar, helper, 0, 0, 0, 0, flags)
	taskbarSetPos.Call(player, bar, 0, 0, 0, 0, flags)
	cloak := uint32(1)
	if taskbarDWM.Find() != nil {
		t.Skip("DWM cloak unavailable")
	}
	if hr, _, _ := taskbarDWM.Call(helper, 13, uintptr(unsafe.Pointer(&cloak)), 4); hr != 0 {
		t.Skip("cannot cloak helper HWND")
	}
	if seen, _, _ := taskbarIsVisible.Call(helper); seen == 0 || taskbarAnchorDraws(helper) {
		t.Fatal("helper fixture is not logically visible and cloaked")
	}
	if before, _, _ := taskbarGetWindow.Call(bar, taskbarGWPrevious); before != helper {
		t.Fatal("helper fixture is not the raw anchor")
	}
	if !taskbarPlaceWindow(player, bar, 0, 0, 0, 0, taskbarNoMove|taskbarNoSize) || !taskbarAboveBar(player, bar) {
		t.Fatal("player did not recover above Explorer while the helper stayed")
	}
	if before, _, _ := taskbarGetWindow.Call(player, taskbarGWPrevious); before != flyout {
		t.Fatal("visible covering flyout did not stay above the recovered player")
	}
	if after, _, _ := taskbarForeground.Call(); after != fg {
		t.Fatal("player repair unexpectedly activated a window")
	}
}
