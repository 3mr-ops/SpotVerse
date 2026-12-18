//go:build windows

package app

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"
	"unsafe"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/glass"
	"github.com/egoist/mygo/ui"
	"golang.org/x/sys/windows"
	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

var (
	taskbarUser32      = windows.NewLazySystemDLL("user32.dll")
	taskbarForeground  = taskbarUser32.NewProc("GetForegroundWindow")
	taskbarShellWindow = taskbarUser32.NewProc("GetShellWindow")
	taskbarClassName   = taskbarUser32.NewProc("GetClassNameW")
	taskbarMonitor     = taskbarUser32.NewProc("MonitorFromWindow")
	taskbarMonitorInfo = taskbarUser32.NewProc("GetMonitorInfoW")
	taskbarFrameBounds = windows.NewLazySystemDLL("dwmapi.dll").NewProc("DwmGetWindowAttribute")
	taskbarDWM         = windows.NewLazySystemDLL("dwmapi.dll").NewProc("DwmSetWindowAttribute")
	findTaskbarWindow  = taskbarUser32.NewProc("FindWindowW")
	findTaskbarChild   = taskbarUser32.NewProc("FindWindowExW")
	taskbarGetRect     = taskbarUser32.NewProc("GetWindowRect")
	taskbarDPI         = taskbarUser32.NewProc("GetDpiForWindow")
	taskbarGetWindow   = taskbarUser32.NewProc("GetWindow")
	taskbarWindowPID   = taskbarUser32.NewProc("GetWindowThreadProcessId")
	taskbarGetStyle    = taskbarUser32.NewProc("GetWindowLongW")
	taskbarSetPos      = taskbarUser32.NewProc("SetWindowPos")
	taskbarShow        = taskbarUser32.NewProc("ShowWindow")
	taskbarIsWindow    = taskbarUser32.NewProc("IsWindow")
	taskbarIsVisible   = taskbarUser32.NewProc("IsWindowVisible")
	taskbarSetRegion   = taskbarUser32.NewProc("SetWindowRgn")
	taskbarGDI         = windows.NewLazySystemDLL("gdi32.dll")
	taskbarRoundRect   = taskbarGDI.NewProc("CreateRoundRectRgn")
	taskbarDeleteGDI   = taskbarGDI.NewProc("DeleteObject")
)

type taskbarRect struct{ left, top, right, bottom int32 }

func taskbarBounds(hwnd uintptr) (taskbarRect, bool) {
	var r taskbarRect
	ok, _, _ := taskbarGetRect.Call(hwnd, uintptr(unsafe.Pointer(&r)))
	return r, ok != 0
}

func isTaskbarShellWindow(hwnd uintptr) bool {
	if hwnd == 0 {
		return true
	}
	shell, _, _ := taskbarShellWindow.Call()
	if hwnd == shell {
		return true
	}
	var class [64]uint16
	if n, _, _ := taskbarClassName.Call(hwnd, uintptr(unsafe.Pointer(&class[0])), uintptr(len(class))); n != 0 {
		switch windows.UTF16ToString(class[:]) {
		case "Progman", "WorkerW", "Shell_TrayWnd", "Shell_SecondaryTrayWnd", "#32768", "DV2ControlHost", "MultitaskingViewFrame":
			return true
		}
	}
	return false
}

func taskbarFullscreen(hwnd, bar uintptr, tolerance int32) bool {
	if hwnd == bar || isTaskbarShellWindow(hwnd) {
		return false
	}
	monitor, _, _ := taskbarMonitor.Call(bar, 2)
	otherMonitor, _, _ := taskbarMonitor.Call(hwnd, 2)
	if monitor == 0 || monitor != otherMonitor {
		return false
	}
	info := struct {
		size         uint32
		screen, work taskbarRect
		flags        uint32
	}{size: 40}
	if ok, _, _ := taskbarMonitorInfo.Call(monitor, uintptr(unsafe.Pointer(&info))); ok == 0 {
		return false
	}
	bounds, ok := taskbarForegroundBounds(hwnd)
	return ok && coversMonitor(bounds, info.screen, tolerance) && !taskbarShellFlyoutProcess(hwnd)
}

// Start, Search and other Explorer flyouts can have a monitor-sized host
// even when their visible content doesn't cover the monitor. They should
// participate in normal stacking, not trigger the fullscreen hide setting.
func taskbarShellFlyoutProcess(hwnd uintptr) bool {
	var pid uint32
	taskbarWindowPID.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
	if pid == 0 {
		return false
	}
	process, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return false
	}
	defer windows.CloseHandle(process)
	var path [1024]uint16
	size := uint32(len(path))
	if windows.QueryFullProcessImageName(process, 0, &path[0], &size) != nil {
		return false
	}
	return isTaskbarShellFlyoutImage(filepath.Base(windows.UTF16ToString(path[:size])))
}

func isTaskbarShellFlyoutImage(name string) bool {
	switch strings.ToLower(name) {
	case "explorer.exe", "startmenuexperiencehost.exe", "searchhost.exe", "searchapp.exe",
		"shellexperiencehost.exe", "shellhost.exe", "textinputhost.exe", "widgets.exe":
		return true
	}
	return false
}

const (
	taskbarGWPrevious   = 3
	taskbarExStyle      = ^uintptr(19) // GWL_EXSTYLE (-20)
	taskbarTopmostStyle = 0x00000008
	taskbarNoSize       = 0x0001
	taskbarNoMove       = 0x0002
	taskbarNoZOrder     = 0x0004
	taskbarNoActivate   = 0x0010
	taskbarShowWindow   = 0x0040
	taskbarNoOwnerOrder = 0x0200
)

func taskbarIsTopmost(hwnd uintptr) bool {
	style, _, _ := taskbarGetStyle.Call(hwnd, taskbarExStyle)
	return style&taskbarTopmostStyle != 0
}

// Non-drawing shell helpers are unreliable insertion anchors. Start can
// insert a cloaked 1x1 Explorer helper directly above the visible taskbar.
func taskbarAnchorDraws(hwnd uintptr) bool {
	visible, _, _ := taskbarIsVisible.Call(hwnd)
	if visible == 0 {
		return false
	}
	var cloak uint32
	if taskbarFrameBounds.Find() == nil {
		if hr, _, _ := taskbarFrameBounds.Call(hwnd, 14, uintptr(unsafe.Pointer(&cloak)), unsafe.Sizeof(cloak)); hr == 0 && cloak != 0 {
			return false
		}
	}
	r, ok := taskbarBounds(hwnd)
	return ok && r.left < r.right && r.top < r.bottom
}

func taskbarPreviousDrawable(hwnd, bar uintptr, topmost bool) uintptr {
	for current, i := bar, 0; i < 128; i++ {
		current, _, _ = taskbarGetWindow.Call(current, taskbarGWPrevious)
		if current == 0 || taskbarIsTopmost(current) != topmost {
			return 0
		}
		if current == hwnd || taskbarAnchorDraws(current) {
			return current
		}
	}
	return 0
}

func taskbarAboveBar(hwnd, bar uintptr) bool {
	for current, i := bar, 0; i < 128; i++ {
		current, _, _ = taskbarGetWindow.Call(current, taskbarGWPrevious)
		if current == 0 {
			return false
		}
		if current == hwnd {
			return true
		}
	}
	return false
}

// Only use top-of-band recovery if there is no real covering window above
// the taskbar. Opening Start should not promote the widget over a flyout
// which actually covers some of the player's screen rectangle.
func taskbarCoveredInBand(hwnd, bar uintptr, topmost bool, area taskbarRect) bool {
	for current, i := bar, 0; i < 128; i++ {
		current, _, _ = taskbarGetWindow.Call(current, taskbarGWPrevious)
		if current == 0 || taskbarIsTopmost(current) != topmost {
			return false
		}
		if current == hwnd || !taskbarAnchorDraws(current) {
			continue
		}
		if bounds, ok := taskbarForegroundBounds(current); ok && taskbarRectsOverlap(bounds, area) {
			return true
		}
	}
	return true // stay conservative for an unusually deep window stack
}

// Place the player above the selected taskbar in the same band, below
// real covering windows. Report an actual reorder so the compositor is
// asked to paint after it comes back without waiting for a click.
func taskbarPlaceWindow(hwnd, bar uintptr, x, y, width, height int32, flags uintptr) bool {
	flags |= taskbarNoActivate | taskbarNoOwnerOrder
	barTopmost := taskbarIsTopmost(bar)
	previous := taskbarPreviousDrawable(hwnd, bar, barTopmost)
	if previous == hwnd && taskbarIsTopmost(hwnd) == barTopmost {
		if flags&taskbarShowWindow == 0 && flags&(taskbarNoMove|taskbarNoSize) == taskbarNoMove|taskbarNoSize {
			return false
		}
		taskbarSetPos.Call(hwnd, 0, uintptr(x), uintptr(y), uintptr(width), uintptr(height), flags|taskbarNoZOrder)
		return false
	}
	top := uintptr(0)
	if barTopmost {
		top = ^uintptr(0)
	} // HWND_TOPMOST; otherwise HWND_TOP in the existing band
	if taskbarIsTopmost(hwnd) != barTopmost {
		band := ^uintptr(1) // HWND_NOTOPMOST
		if barTopmost {
			band = top
		}
		taskbarSetPos.Call(hwnd, band, 0, 0, 0, 0, taskbarNoMove|taskbarNoSize|taskbarNoActivate|taskbarNoOwnerOrder)
		previous = taskbarPreviousDrawable(hwnd, bar, barTopmost)
	}
	switch previous {
	case hwnd:
		flags |= taskbarNoZOrder
	case 0:
		previous = top
	}
	if ok, _, _ := taskbarSetPos.Call(hwnd, previous, uintptr(x), uintptr(y), uintptr(width), uintptr(height), flags); ok != 0 && taskbarAboveBar(hwnd, bar) {
		return true
	}

	// Explorer can insert a cross-band shell surface between our query
	// and SetWindowPos. Verify the actual order, not the API return only.
	area := taskbarRect{x, y, x + width, y + height}
	if flags&(taskbarNoMove|taskbarNoSize) != 0 {
		area, _ = taskbarBounds(hwnd)
	}
	if !taskbarCoveredInBand(hwnd, bar, barTopmost, area) {
		ok, _, _ := taskbarSetPos.Call(hwnd, top, uintptr(x), uintptr(y), uintptr(width), uintptr(height), flags&^taskbarNoZOrder)
		return ok != 0 && taskbarAboveBar(hwnd, bar)
	}
	return false
}
func taskbarForegroundBounds(hwnd uintptr) (taskbarRect, bool) {
	var frame taskbarRect
	if taskbarFrameBounds.Find() == nil {
		if hr, _, _ := taskbarFrameBounds.Call(hwnd, 9, uintptr(unsafe.Pointer(&frame)), unsafe.Sizeof(frame)); hr == 0 {
			return frame, frame.left < frame.right && frame.top < frame.bottom
		}
	}
	return taskbarBounds(hwnd)
}

func taskbarRectsOverlap(a, b taskbarRect) bool {
	return max(a.left, b.left) < min(a.right, b.right) && max(a.top, b.top) < min(a.bottom, b.bottom)
}

func coversMonitor(window, screen taskbarRect, tolerance int32) bool {
	return window.left <= screen.left+tolerance && window.top <= screen.top+tolerance &&
		window.right >= screen.right-tolerance && window.bottom >= screen.bottom-tolerance
}

func (a *app) syncTaskbarWidget() {
	if a.win == nil || a.quitting {
		return
	}
	if !a.settings.MiniTaskbar {
		a.taskbarPausedAt = time.Time{}
		if a.taskbarWidget != nil {
			w := a.taskbarWidget
			a.taskbarWidget = nil
			w.Close()
		}
		return
	}
	hasTrack := a.pl.Current() != nil
	now := time.Now()
	if !hasTrack || a.pl.Playing() {
		a.taskbarPausedAt = time.Time{}
	} else if a.taskbarPausedAt.IsZero() {
		a.taskbarPausedAt = now
	}
	if a.settings.taskbarHiddenForPlayback(hasTrack, a.taskbarPausedAt, now) {
		a.hideTaskbarWidget()
	} else {
		a.placeTaskbarWidget()
	}
	if a.taskbarRefresh {
		return
	}
	a.taskbarRefresh = true
	time.AfterFunc(100*time.Millisecond, func() {
		mygo.RunOnMain(func() {
			a.taskbarRefresh = false
			a.syncTaskbarWidget()
		})
	})
}

func (a *app) hideTaskbarWidget() {
	if a.taskbarWidget != nil {
		taskbarShow.Call(a.taskbarWidget.NativeHandle(), 0)
	}
}

func (s settings) taskbarHiddenForPlayback(hasTrack bool, pausedAt, now time.Time) bool {
	if !hasTrack {
		return s.TaskbarHideIdle
	}
	return s.TaskbarPauseMinutes > 0 && !pausedAt.IsZero() &&
		now.Sub(pausedAt) >= time.Duration(s.TaskbarPauseMinutes)*time.Minute
}

type taskbarDisplay struct {
	id  string
	bar uintptr
}

func taskbarDisplayID(bar uintptr) string {
	monitor, _, _ := taskbarMonitor.Call(bar, 2)
	if monitor == 0 {
		return ""
	}
	var info struct {
		size         uint32
		screen, work taskbarRect
		flags        uint32
		device       [32]uint16
	}
	info.size = uint32(unsafe.Sizeof(info))
	if ok, _, _ := taskbarMonitorInfo.Call(monitor, uintptr(unsafe.Pointer(&info))); ok == 0 {
		return ""
	}
	return windows.UTF16ToString(info.device[:])
}

func secondaryTaskbarDisplays() []taskbarDisplay {
	class := windows.StringToUTF16Ptr("Shell_SecondaryTrayWnd")
	var result []taskbarDisplay
	for previous := uintptr(0); ; {
		bar, _, _ := findTaskbarChild.Call(0, previous, uintptr(unsafe.Pointer(class)), 0)
		if bar == 0 {
			break
		}
		if id := taskbarDisplayID(bar); id != "" {
			result = append(result, taskbarDisplay{id: id, bar: bar})
		}
		previous = bar
	}
	return result
}

func taskbarHandleForDisplay(want string) uintptr {
	if want != "" {
		for _, display := range secondaryTaskbarDisplays() {
			if display.id == want {
				return display.bar
			}
		}
	}
	class := windows.StringToUTF16Ptr("Shell_TrayWnd")
	bar, _, _ := findTaskbarWindow.Call(uintptr(unsafe.Pointer(class)), 0)
	return bar
}

func taskbarRightEdge(bar uintptr, bounds taskbarRect, fallbackInset int32) int32 {
	width := bounds.right - bounds.left
	end := width
	found := false
	// Secondary taskbars may expose the clock directly, with no notification
	// container. Use visible shell controls before assuming a fixed inset.
	for _, name := range []string{"TrayNotifyWnd", "ClockButton", "TrayClockWClass", "TrayShowDesktopButtonWClass", "WirelessBatteryWidget"} {
		class := windows.StringToUTF16Ptr(name)
		child, _, _ := findTaskbarChild.Call(bar, 0, uintptr(unsafe.Pointer(class)), 0)
		shown, _, _ := taskbarIsVisible.Call(child)
		r, ok := taskbarBounds(child)
		if shown != 0 && ok && r.left >= bounds.left+width/2 && r.left < bounds.right && taskbarRectsOverlap(r, bounds) {
			end = min(end, r.left-bounds.left)
			found = true
		}
	}
	if !found {
		return max(0, width-fallbackInset)
	}
	return end
}

// Keep the former asymmetric layout only for importing existing presets.
func legacyTaskbarRange(bar uintptr, bounds taskbarRect, dpi int32, side string) (int32, int32) {
	px := func(dp int32) int32 { return dp * dpi / 96 }
	barWidth := bounds.right - bounds.left
	end := taskbarRightEdge(bar, bounds, px(180))
	start := barWidth * 11 / 20
	if side == "left" {
		start, end = px(8), min(barWidth*3/8, end-px(14))
		class := windows.StringToUTF16Ptr("Start")
		button, _, _ := findTaskbarChild.Call(bar, 0, uintptr(unsafe.Pointer(class)), 0)
		if r, found := taskbarBounds(button); found && r.left-bounds.left < px(80) {
			start = max(start, r.right-bounds.left+px(6))
		}
	}
	return start, end
}

func taskbarMigratePosition(legacyStart, legacyEnd, width, barWidth int32, position float64) float64 {
	available := barWidth - width
	if available <= 0 {
		return 0
	}
	if legacyEnd <= legacyStart {
		return min(100, max(0, position))
	}
	oldLeft := taskbarWidgetLeft(legacyStart, legacyEnd, min(width, legacyEnd-legacyStart), position)
	return 100 * float64(min(available, max(0, oldLeft))) / float64(available)
}
func (a *app) placeTaskbarWidget() {
	bar := taskbarHandleForDisplay(a.settings.TaskbarDisplay)
	bounds, ok := taskbarBounds(bar)
	if !ok {
		return
	}
	dpi, _, _ := taskbarDPI.Call(bar)
	if dpi == 0 {
		dpi = 96
	}
	px := func(dp int32) int32 { return dp * int32(dpi) / 96 }
	barWidth, barHeight := bounds.right-bounds.left, bounds.bottom-bounds.top
	foreground, _, _ := taskbarForeground.Call()
	if !a.settings.TaskbarShowFullscreen && (a.taskbarWidget == nil || foreground != a.taskbarWidget.NativeHandle()) &&
		taskbarFullscreen(foreground, bar, px(2)) {
		a.hideTaskbarWidget()
		return
	}
	width := min(px(int32(taskbarPreferredWidth(a.settings.TaskbarWidth))), barWidth)
	height := min(px(46), barHeight-px(2))
	if width < px(164) || height < px(23) || barWidth <= barHeight {
		a.hideTaskbarWidget()
		return
	}
	position := a.settings.taskbarPositionValue()
	if a.settings.TaskbarFullPosition == nil {
		// The old fraction was relative to one narrow side. Migrate once
		// in the selected taskbar's pixel space, preserving the old slot.
		start, end := legacyTaskbarRange(bar, bounds, int32(dpi), a.settings.TaskbarSide)
		position = taskbarMigratePosition(start, end, width, barWidth, position)
		a.settings.TaskbarFullPosition = &position
		a.settings.save()
	}
	left := taskbarWidgetLeft(bounds.left, bounds.right, width, position)
	// Center beneath the visible upper edge of the taskbar.
	top := bounds.top + (barHeight-height+px(5)+1)/2
	// Normal windows never hide the taskbar player merely by intersecting the taskbar.
	if a.taskbarWidget != nil {
		if alive, _, _ := taskbarIsWindow.Call(a.taskbarWidget.NativeHandle()); alive == 0 {
			a.taskbarWidget = nil
		}
	}
	// All themes use the same screen coordinates and compositor surface.
	alpha := true
	if a.taskbarWidget == nil {
		w := mygo.NewWindow(mygo.WindowOptions{
			Title: appName + " · " + l10n.T("Taskbar player"),
			Width: int(width * 96 / int32(dpi)), Height: int(height * 96 / int32(dpi)),
			Hidden: true, Frameless: true, DisableShadow: true, Transparent: alpha,
			SkipTaskbar: true, Content: ui.View(a.taskbarView),
		})
		a.taskbarWidget = w
		a.taskbarRegionRadius = ^uintptr(0)
		hwnd := w.NativeHandle()
		if taskbarDWM.Find() == nil {
			// Suppress the native outline. Themes draw their own surfaces.
			noBorder := uint32(0xfffffffe)
			taskbarDWM.Call(hwnd, 34, uintptr(unsafe.Pointer(&noBorder)), 4)
			disableFrame := uint32(1)
			taskbarDWM.Call(hwnd, 2, uintptr(unsafe.Pointer(&disableFrame)), 4)
		}
		w.OnClosed(func() {
			if a.taskbarWidget == w {
				a.taskbarWidget = nil
			}
		})
	}
	hwnd := a.taskbarWidget.NativeHandle()

	visible, _, _ := taskbarIsVisible.Call(hwnd)
	corner := uintptr(min(height, int32(taskbarRadius(a.settings.TaskbarRadius)*2*float32(dpi)/96+0.5)))
	if r, ok := taskbarBounds(hwnd); ok && visible != 0 &&
		r.left == left && r.top == top && r.right-r.left == width && r.bottom-r.top == height && a.taskbarRegionRadius == corner {
		if taskbarPlaceWindow(hwnd, bar, 0, 0, 0, 0, taskbarNoMove|taskbarNoSize) {
			a.taskbarWidget.Invalidate()
		}
		return
	}
	// Use a single screen-space placement for every theme. Show without
	// activation in the same call so a second show cannot move the popup.
	taskbarPlaceWindow(hwnd, bar, left, top, width, height, taskbarShowWindow)
	// Clip any native fringe to the same rounded bounds as the content.
	if region, _, _ := taskbarRoundRect.Call(0, 0, uintptr(width), uintptr(height), corner, corner); region != 0 {
		if ok, _, _ := taskbarSetRegion.Call(hwnd, region, 1); ok == 0 {
			taskbarDeleteGDI.Call(region)
		} else {
			a.taskbarRegionRadius = corner
		}
	}
	a.taskbarWidget.Invalidate()
}

func taskbarRadius(value *float64) float32 {
	if value == nil {
		return 10
	}
	return float32(min(24, max(0, *value)))
}

func taskbarPreferredWidth(width float64) float64 {
	if width == 0 {
		return 368
	}
	return min(480, max(220, width))
}

func taskbarWidgetLeft(start, end, width int32, percent float64) int32 {
	return start + int32(float64(max(0, end-start-width))*min(100, max(0, percent))/100+0.5)
}

func (a *app) taskbarView(c *ui.Context) {
	// Let the taskbar show through the overlay.
	c.Root().Background(ui.Transparent)
	width, height := c.Size()
	a.drawTaskbar(c, width, height, false)
}

func (a *app) drawTaskbar(c *ui.Context, width, height float32, preview bool) {
	track := a.pl.Current()
	p := paletteFor(c.Theme())
	tint := a.trackAccent(track, p.accent)
	style := taskbarWidgetColors(a.settings.TaskbarTheme, a.settings.TaskbarPalette, a.settings.TaskbarColor, tint)
	clearSurface := a.settings.TaskbarTheme == "clear"
	tint = style.accent
	foreground := style.ink
	muted := foreground.Alpha(0.68)
	mode := a.settings.TaskbarMode
	compact := width < 310
	padding, gap, thumbGap, buttonWidth := float32(11), float32(12), float32(10), float32(27)
	if compact {
		padding, gap, thumbGap, buttonWidth = 6, 5, 6, 21
	}
	controlHeight := max(float32(17), min(float32(27), height-8))
	radius := min(height/2, taskbarRadius(a.settings.TaskbarRadius))
	widget := ui.Row(c).Direction(ui.LeftToRight).Padding(3, padding).Gap(gap).AlignItems(ui.Center).Radius(radius).Clip()
	if preview {
		widget.Width(width).Height(height).AlignSelf(ui.Center).Shadow(0, 8, 24, -6, style.edge.Alpha(0.7))
	} else {
		widget.Absolute().Top(0).Bottom(0).Left(0).Right(0).Background(ui.Transparent)
	}
	widget.Draw(func(p *ui.Painter, r ui.Rect) {
		drawTaskbarSurface(p, r, a.settings.TaskbarTheme, style, radius)
	}).Children(func() {
		title, artist := l10n.T("Not playing"), ""
		if preview && track == nil {
			title, artist = appName, l10n.T("Taskbar preview")
		}
		if track != nil {
			title, artist = track.Name, track.ArtistNames()
		}
		trackInfo := func() {
			info := ui.ButtonBase(c.Key("media")).Grow(1).MinWidth(0).Gap(thumbGap).FocusRing(false).
				AlignItems(ui.Center).Justify(ui.Start).Radius(7).Label(title)
			if info.Hovered() {
				info.Material(glass.Glass{Style: glass.Clear, Tint: foreground.Alpha(0.10)})
			}
			info.Children(func() {
				if mode != "minimal" && (track != nil && a.art != nil || preview) {
					var art *artwork
					if track != nil && a.art != nil {
						art = a.art.get(spotify.Sized(track.Album.PicURL, 96), false)
					}
					artSize := min(float32(34), height-8)
					ui.Box(c).Size(artSize, artSize).Radius(6).Clip().Shrink(0).Background(foreground.Alpha(0.12)).
						Children(func() {
							if preview && bitmap(art) == nil {
								ui.Box(c).Fill().Center().Children(func() { ui.Icon(c, iconNote).Size(13, 13).TextColor(tint) })
							} else {
								artImage(c, bitmap(art), 6, 1)
							}
						})
				}
				ui.Column(c).Grow(1).MinWidth(0).Gap(0).Justify(ui.Center).Children(func() {
					ui.Text(c, title).Direction(lyricDirection(title)).FillWidth().TextAlign(ui.Start).FontSize(13).FontWeight(650).TextColor(foreground).SingleLine()
					if mode != "minimal" && artist != "" && height >= 32 {
						ui.Text(c, artist).Direction(lyricDirection(artist)).FillWidth().TextAlign(ui.Start).FontSize(10.5).TextColor(muted).SingleLine()
					}
				})
			})
			if info.Clicked() && !preview {
				a.showMain()
			}
		}
		if mode == "timeline" {
			a.taskbarTimeline(c, style, title, width, height, preview)
		} else {
			trackInfo()
		}
		transport := ui.Row(c.Key("transport")).AlignItems(ui.Center).Shrink(0).Gap(2)
		transport.Padding(1, 3).Radius(999)
		if !clearSurface || transport.Hovered() {
			transport.Material(glass.Glass{Style: glass.Clear, Tint: foreground.Alpha(0.12)})
		}
		control := func(key string, icon *ui.SVG, size, w float32, label string) ui.Element {
			button := iconButton(c.Key(key), icon, size, muted, label).Size(w, controlHeight).Shrink(0)
			if button.Hovered() {
				button.Material(glass.Glass{Style: glass.Clear, Tint: foreground.Alpha(0.15)})
			}
			return button
		}
		transport.Children(func() {
			if control("prev", iconPrev, 11, buttonWidth, l10n.T("Previous")).Disabled(track == nil && !preview).Clicked() && !preview {
				a.pl.Prev()
			}
			play := ui.ButtonBase(c.Key("play")).Size(buttonWidth+3, controlHeight).Shrink(0).Radius(999).Center().FocusRing(false).
				Cursor(ui.CursorPointer).Label(l10n.T("Play/Pause")).Disabled(track == nil && !preview)
			fill := style.button
			if play.Hovered() {
				fill = fill.Mix(tint, 0.30)
				play.Material(glass.Glass{Style: glass.Clear, Tint: fill})
			}
			play.Background(play.AnimateColor("fill", fill, ui.Snappy)).TextColor(style.buttonInk).
				Children(func() { playPause(c, play, a.pl.Playing(), 12) })
			if play.Clicked() && !preview {
				a.pl.TogglePlay()
			}
			if control("next", iconNext, 11, buttonWidth, l10n.T("Next")).Disabled(track == nil && !preview).Clicked() && !preview {
				a.pl.Next()
			}
		})
		utility := ui.Row(c.Key("utility")).AlignItems(ui.Center).Gap(3).Shrink(0)
		utility.Children(func() {
			if !compact {
				hint := fmt.Sprintf("%d%% · %s", int(a.volume*100+0.5), l10n.T("Scroll to change"))
				volume := ui.ButtonBase(c.Key("volume")).Size(31, controlHeight).Shrink(0).Radius(999).
					Center().Label(l10n.T("Volume")).Description(hint).TextColor(muted)
				volume.Children(func() {
					if !preview && volume.Hovered() {
						ui.Textf(c, "%d%%", int(a.volume*100+0.5)).FontSize(10).FontWeight(700).SingleLine()
					} else {
						ui.Icon(c, volumeIcon(a.volume)).Size(14, 14)
					}
				})
				if !preview {
					volume.HandleInput(a.scrollVolume)
				}
				if volume.Clicked() && !preview {
					a.openTaskbarSettings()
				}
			}
			gear := control("settings", iconSettings, 13, 23, l10n.T("Settings"))
			if gear.Clicked() && !preview {
				a.openTaskbarSettings()
			}
		})
		if preview {
			return
		}
		grip := ui.Box(c.Key("taskbar-resize")).Absolute().Top(4).Bottom(4).Width(6).
			Cursor(ui.CursorResizeEW).Label(l10n.T("Taskbar player width"))
		onLeft := a.settings.taskbarPositionValue() >= 50
		if onLeft {
			grip.Left(0)
		} else {
			grip.Right(0)
		}
		if grip.Hovered() || a.taskbarSizing {
			grip.Draw(func(p *ui.Painter, r ui.Rect) {
				p.Fill(ui.Rect{X: r.X + 2, Y: r.Y + r.H*0.25, W: 2, H: r.H * 0.5}, foreground.Alpha(0.55), 1)
			})
		}
		if dx, _, dragging := grip.Dragged(); dragging {
			if onLeft {
				dx = -dx
			}
			if !a.taskbarSizing {
				a.settings.TaskbarWidth = taskbarPreferredWidth(float64(width))
			}
			a.settings.TaskbarWidth = taskbarPreferredWidth(a.settings.TaskbarWidth + float64(dx))
			a.taskbarSizing = true
		} else if a.taskbarSizing {
			a.taskbarSizing = false
			a.changed()
		}
	})
}

func (a *app) taskbarTimeline(c *ui.Context, style taskbarStyle, title string, width, height float32, preview bool) {
	timeline := ui.Column(c.Key("timeline")).Grow(1).MinWidth(0).PaddingX(4).Gap(0).Justify(ui.Center)
	timeline.Children(func() {
		if height >= 32 {
			ui.Text(c, title).Direction(lyricDirection(title)).FillWidth().TextAlign(ui.Start).FontSize(11).FontWeight(700).TextColor(style.ink).SingleLine()
		}
		ui.Row(c).Gap(5).AlignItems(ui.Center).Children(func() {
			at := clock(a.pl.Position())
			if preview && a.pl.Current() == nil {
				at = "1:36"
			}
			if width >= 300 {
				ui.Text(c, at).FontSize(9).FontFeatures("tnum").TextColor(style.ink.Alpha(0.76)).SingleLine().Shrink(0)
			}
			if preview {
				ui.Box(c).Grow(1).MinWidth(0).Height(12).Draw(func(p *ui.Painter, r ui.Rect) {
					rail := ui.Rect{X: r.X, Y: r.Y + r.H/2 - 2, W: r.W, H: 4}
					p.Fill(rail, style.ink.Alpha(0.18), 2)
					rail.W *= 0.62
					p.Fill(rail, style.accent, 2)
					p.Fill(ui.Rect{X: rail.X + rail.W - 3, Y: rail.Y - 1, W: 6, H: 6}, style.ink, 3)
				})
				return
			}
			a.scrubber(c.Key("taskbar-seek"), &a.taskbarScrub, style.ink.Alpha(0.18), style.accent, 12, ui.Transparent).
				Grow(1).MinWidth(0).Disabled(a.pl.Current() == nil)
			a.tickTimes(c)
		})
	})
}
