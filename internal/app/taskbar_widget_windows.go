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
	} else {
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
	}
	// Independent lyrics may be enabled with the player switched off.
	a.syncTaskbarLyricsStrip()
	if !a.settings.MiniTaskbar && !a.settings.TaskbarLyrics {
		if a.taskbarRefreshTimer != nil {
			a.taskbarRefreshTimer.Stop()
			a.taskbarRefreshTimer = nil
		}
		return
	}
	if a.taskbarRefreshTimer != nil {
		return
	}
	interval := 250 * time.Millisecond
	if a.settings.MiniTaskbar {
		interval = 100 * time.Millisecond
	}
	// Compare timer identities on the main thread: a queued callback from
	// a disabled strip must not interrupt a newly enabled strip's timer.
	var timer *time.Timer
	timer = time.AfterFunc(interval, func() {
		mygo.RunOnMain(func() {
			if a.taskbarRefreshTimer != timer {
				return
			}
			a.taskbarRefreshTimer = nil
			a.syncTaskbarWidget()
		})
	})
	a.taskbarRefreshTimer = timer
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

// A side taskbar reflows the original widget inside the bar. The size
// and position travel along the long axis.
func taskbarWidgetFrame(bounds taskbarRect, dpi int32, preferred, position float64) (frame taskbarRect, vertical, ok bool) {
	if dpi <= 0 {
		dpi = 96
	}
	px := func(dp int32) int32 { return dp * dpi / 96 }
	bw, bh := bounds.right-bounds.left, bounds.bottom-bounds.top
	length := px(int32(taskbarPreferredWidth(preferred)))
	if bh > bw {
		inset := min(px(12), max(0, bw-px(24)))
		width, height := min(px(40), bw-inset), min(length, bh)
		if width < px(23) || height < px(164) {
			return taskbarRect{}, true, false
		}
		x := bounds.left + (bw-width)/2
		y := taskbarWidgetLeft(bounds.top, bounds.bottom, height, position)
		return taskbarRect{x, y, x + width, y + height}, true, true
	}
	width, height := min(length, bw), min(px(46), bh-px(2))
	if width < px(164) || height < px(23) || bw <= bh {
		return taskbarRect{}, false, false
	}
	x := taskbarWidgetLeft(bounds.left, bounds.right, width, position)
	y := bounds.top + (bh-height+px(5)+1)/2
	return taskbarRect{x, y, x + width, y + height}, false, true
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
	barWidth := bounds.right - bounds.left
	foreground, _, _ := taskbarForeground.Call()
	if !a.settings.TaskbarShowFullscreen && (a.taskbarWidget == nil || foreground != a.taskbarWidget.NativeHandle()) &&
		taskbarFullscreen(foreground, bar, px(2)) {
		a.hideTaskbarWidget()
		return
	}
	position := a.settings.taskbarPositionValue()
	frame, vertical, ok := taskbarWidgetFrame(bounds, int32(dpi), a.settings.TaskbarWidth, position)
	if !ok {
		a.hideTaskbarWidget()
		return
	}
	if !vertical && a.settings.TaskbarFullPosition == nil {
		// Preserve the old horizontal slot. A side taskbar does not
		// migrate the old horizontal setting.
		start, end := legacyTaskbarRange(bar, bounds, int32(dpi), a.settings.TaskbarSide)
		position = taskbarMigratePosition(start, end, frame.right-frame.left, barWidth, position)
		a.settings.TaskbarFullPosition = &position
		a.settings.save()
		frame, _, _ = taskbarWidgetFrame(bounds, int32(dpi), a.settings.TaskbarWidth, position)
	}
	left, top := frame.left, frame.top
	width, height := frame.right-frame.left, frame.bottom-frame.top
	if a.taskbarWidget != nil {
		hwnd := a.taskbarWidget.NativeHandle()
		if alive, _, _ := taskbarIsWindow.Call(hwnd); alive == 0 {
			a.taskbarWidget = nil
		} else if old, exists := taskbarBounds(hwnd); exists &&
			(old.bottom-old.top > old.right-old.left) != vertical {
			w := a.taskbarWidget
			a.taskbarWidget = nil
			w.Close()
		}
	}
	if a.taskbarWidget == nil {
		content := ui.View(a.taskbarView)
		if vertical {
			content = ui.View(a.sideTaskbarView)
		}
		w := mygo.NewWindow(mygo.WindowOptions{
			Title: appName + " \u00b7 " + l10n.T("Taskbar player"),
			Width: int(width * 96 / int32(dpi)), Height: int(height * 96 / int32(dpi)),
			Hidden: true, Frameless: true, DisableShadow: true, Transparent: !vertical,
			DisableResize: vertical, UseContentSize: vertical,
			SkipTaskbar: true, Content: content,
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
	corner := uintptr(min(width, height, int32(taskbarAppearanceRadius(a.settings.TaskbarTheme, a.settings.TaskbarRadius)*2*float32(dpi)/96+0.5)))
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
	useEffectiveIconPack(c, &a.settings)
	// Let the taskbar show through the overlay.
	c.Root().Background(ui.Transparent)
	width, height := c.Size()
	a.drawTaskbar(c, width, height, false)
}

// The side widget reflows the existing skin and controls into a column.
// Its size and position controls follow the long axis of the taskbar.
func (a *app) sideTaskbarView(c *ui.Context) {
	useEffectiveIconPack(c, &a.settings)
	c.Root().Background(ui.Transparent)
	width, height := c.Size()
	if width < 18 || height < 128 {
		return
	}
	t := a.pl.Current()
	p := paletteFor(c.Theme())
	theme, mode := a.settings.TaskbarTheme, a.settings.TaskbarMode
	style := taskbarWidgetColors(theme, a.settings.TaskbarPalette, a.settings.TaskbarColor, a.trackAccent(t, p.accent))
	ink, muted := style.ink, style.ink.Alpha(0.68)
	radius := min(width/2, taskbarAppearanceRadius(theme, a.settings.TaskbarRadius))
	button := min(width-8, float32(27), height/6)
	controlWidth := min(width-6, float32(31))
	title, artist := l10n.T("Not playing"), ""
	if t != nil {
		title, artist = t.Name, t.ArtistNames()
	}
	ui.Column(c).Direction(ui.LeftToRight).Absolute().Top(0).Bottom(0).Left(0).Right(0).
		Padding(7, 3).Gap(6).AlignItems(ui.Center).Radius(radius).Clip().Background(ui.Transparent).
		Draw(func(p *ui.Painter, r ui.Rect) { drawTaskbarSurface(p, r, theme, style, radius) }).DrawOver(func(p *ui.Painter, r ui.Rect) { drawConceptTaskbarOverlay(p, r, theme, radius) }).
		Children(func() {
			if mode == "timeline" {
				a.sideTaskbarTimeline(c, style, title)
			} else {
				info := ui.ButtonBase(c.Key("media")).Column().FillWidth().Grow(1).MinHeight(0).
					Gap(4).AlignItems(ui.Center).Justify(ui.Center).Radius(7).FocusRing(false).Label(title)
				if info.Hovered() {
					info.Material(glass.Glass{Style: glass.Clear, Tint: ink.Alpha(0.10)})
				}
				info.Children(func() {
					if mode != "minimal" && t != nil && a.art != nil {
						art := a.art.get(spotify.Sized(t.Album.PicURL, 96), false)
						sz := min(width-8, float32(34))
						ui.Box(c).Size(sz, sz).Radius(taskbarArtRadius(theme)).Clip().Shrink(0).Background(ink.Alpha(0.12)).
							Children(func() { artImage(c, bitmap(art), taskbarArtRadius(theme), 1) })
					}
					titleText := metadataText(c, title).FillWidth().FontSize(13).FontWeight(650).TextColor(ink).MaxLines(2)
					if _, ok := taskbarConcept(theme); ok {
						titleText.TextAlign(ui.Center)
					}
					if mode != "minimal" && artist != "" && height >= 220 {
						artistText := metadataText(c, artist).FillWidth().FontSize(10.5).TextColor(muted).SingleLine()
						if _, ok := taskbarConcept(theme); ok {
							artistText.TextAlign(ui.Center)
						}
					}
				})
				if info.Clicked() {
					a.showMain()
				}
			}
			control := func(key string, icon *ui.SVG, size float32, label string) ui.Element {
				b := iconButton(c.Key(key), icon, size, muted, label).Size(controlWidth, button).Shrink(0)
				if key == "prev" || key == "next" {
					b = taskbarConceptKey(b, theme, style, false)
				}
				if b.Hovered() {
					b.Material(glass.Glass{Style: glass.Clear, Tint: ink.Alpha(0.15)})
				}
				return b
			}
			transport := ui.Column(c.Key("transport")).AlignItems(ui.Center).Shrink(0).Gap(2).Padding(3, 1).Radius(999)
			if _, ok := taskbarConcept(theme); ok {
				transport = taskbarConceptTransport(transport, theme, style)
			} else if theme != "clear" || transport.Hovered() {
				transport.Material(glass.Glass{Style: glass.Clear, Tint: ink.Alpha(0.12)})
			}
			transport.Children(func() {
				if control("prev", iconPrev, 11, l10n.T("Previous")).Disabled(t == nil).Clicked() {
					a.pl.Prev()
				}
				play := ui.ButtonBase(c.Key("play")).Size(controlWidth, button).Shrink(0).Radius(999).
					Center().FocusRing(false).Cursor(ui.CursorPointer).Label(l10n.T("Play/Pause")).Disabled(t == nil)
				fill := style.button
				if play.Hovered() {
					fill = fill.Mix(style.accent, 0.30)
					play.Material(glass.Glass{Style: glass.Clear, Tint: fill})
				}
				play.Background(play.AnimateColor("fill", fill, ui.Snappy)).TextColor(style.buttonInk)
				play = taskbarConceptKey(play, theme, style, true)
				play.Children(func() { playPause(c, play, a.pl.Playing(), 12) })
				if play.Clicked() {
					a.pl.TogglePlay()
				}
				if control("next", iconNext, 11, l10n.T("Next")).Disabled(t == nil).Clicked() {
					a.pl.Next()
				}
			})
			if height >= 310 {
				hint := fmt.Sprintf("%d%% · %s", int(a.volume*100+0.5), l10n.T("Scroll to change"))
				volume := ui.ButtonBase(c.Key("volume")).Size(controlWidth, button).Shrink(0).Radius(999).
					Center().Label(l10n.T("Volume")).Description(hint).TextColor(muted)
				volume.Children(func() {
					if volume.Hovered() {
						ui.Textf(c, "%d%%", int(a.volume*100+0.5)).FontSize(10).FontWeight(700).SingleLine()
					} else {
						identityIconAt(c, volumeIcon(a.volume), 14)
					}
				})
				volume.HandleInput(a.scrollVolume)
				if volume.Clicked() {
					a.openTaskbarSettings()
				}
			}
			if control("settings", iconSettings, 13, l10n.T("Settings")).Clicked() {
				a.openTaskbarSettings()
			}
			grip := ui.Box(c.Key("taskbar-resize")).Absolute().Left(4).Right(4).Height(5).
				Cursor(ui.CursorResizeNS).Label(l10n.T("Taskbar player width"))
			onTop := a.settings.taskbarPositionValue() >= 50
			if onTop {
				grip.Top(0)
			} else {
				grip.Bottom(0)
			}
			if grip.Hovered() || a.taskbarSizing {
				taskbarResizeMark(c, grip, ink.Alpha(0.55), false)
			}
			if _, dy, dragging := grip.Dragged(); dragging {
				if onTop {
					dy = -dy
				}
				if !a.taskbarSizing {
					a.settings.TaskbarWidth = taskbarPreferredWidth(float64(height))
				}
				a.settings.TaskbarWidth = taskbarPreferredWidth(a.settings.TaskbarWidth + float64(dy))
				a.taskbarSizing = true
			} else if a.taskbarSizing {
				a.taskbarSizing = false
				a.changed()
			}
		})
}

func (a *app) sideTaskbarTimeline(c *ui.Context, style taskbarStyle, title string) {
	dur := a.pl.Duration().Seconds()
	st := &a.taskbarScrub
	if !st.active && !st.held {
		st.v = a.pl.Position().Seconds()
	}
	ui.Column(c.Key("timeline")).FillWidth().Grow(1).MinHeight(0).Gap(5).AlignItems(ui.Center).Children(func() {
		metadataText(c, title).FillWidth().FontSize(11).FontWeight(700).TextColor(style.ink).MaxLines(2)
		bar := ui.SliderBase(c.Key("taskbar-seek"), &st.v, 0, max(1, dur)).Vertical().FillWidth().
			Grow(1).MinHeight(0).PaddingY(4).FocusRing(false).Label(l10n.T("Playback position")).
			Disabled(a.pl.Current() == nil || dur <= 0).Cursor(ui.CursorPointer)
		bar.HandleInput(func(ev ui.InputEvent) bool {
			switch ev.Kind {
			case ui.InputPointerDown:
				st.held = ev.Button == 0
			case ui.InputPointerUp:
				st.held = false
			}
			return false
		})
		switch {
		case st.held:
			st.active = true
		case st.active || bar.Changed():
			st.active = false
			if dur > 0 {
				a.pl.Seek(secs(min(st.v, max(0, dur-1))))
			}
		}
		hot := bar.Hovered() || st.held
		bar.Draw(func(p *ui.Painter, r ui.Rect) {
			x, y, h := r.X+r.W/2, r.Y+4, max(0, r.H-8)
			thick := float32(4)
			if hot {
				thick = 6
			}
			bottom := y + h
			head := bottom - h*float32(min(1, max(0, st.v/max(1, dur))))
			p.Fill(ui.Rect{X: x - thick/2, Y: y, W: thick, H: h}, style.ink.Alpha(0.18), thick/2)
			p.Fill(ui.Rect{X: x - thick/2, Y: head, W: thick, H: bottom - head}, style.accent, thick/2)
			if hot {
				p.Fill(ui.Rect{X: x - 4, Y: head - 4, W: 8, H: 8}, style.ink, 4)
			}
		})
		ui.Text(c, clock(a.pl.Position())).FontSize(9).FontFeatures("tnum").TextColor(style.ink.Alpha(0.76)).SingleLine()
	})
	a.tickTimes(c)
}

func (a *app) drawTaskbar(c *ui.Context, width, height float32, preview bool) {
	track := a.pl.Current()
	p := paletteFor(c.Theme())
	tint := a.trackAccent(track, p.accent)
	theme := a.settings.TaskbarTheme
	style := taskbarWidgetColors(theme, a.settings.TaskbarPalette, a.settings.TaskbarColor, tint)
	clearSurface := theme == "clear"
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
	radius := min(height/2, taskbarAppearanceRadius(theme, a.settings.TaskbarRadius))
	widget := ui.Row(c).Direction(ui.LeftToRight).Padding(3, padding).Gap(gap).AlignItems(ui.Center).Radius(radius).Clip()
	if preview {
		widget.Width(width).Height(height).AlignSelf(ui.Center).Shadow(0, 8, 24, -6, style.edge.Alpha(0.7))
	} else {
		widget.Absolute().Top(0).Bottom(0).Left(0).Right(0).Background(ui.Transparent)
	}
	widget.Draw(func(p *ui.Painter, r ui.Rect) {
		drawTaskbarSurface(p, r, a.settings.TaskbarTheme, style, radius)
	}).DrawOver(func(p *ui.Painter, r ui.Rect) { drawConceptTaskbarOverlay(p, r, theme, radius) }).Children(func() {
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
					ui.Box(c).Size(artSize, artSize).Radius(taskbarArtRadius(theme)).Clip().Shrink(0).Background(foreground.Alpha(0.12)).
						Children(func() {
							if preview && bitmap(art) == nil {
								ui.Box(c).Fill().Center().Children(func() { identityIconAt(c, iconNote, 13).TextColor(tint) })
							} else {
								artImage(c, bitmap(art), taskbarArtRadius(theme), 1)
							}
						})
				}
				ui.Column(c).Grow(1).MinWidth(0).Gap(0).Justify(ui.Center).Children(func() {
					metadataText(c, title).FontSize(13).FontWeight(650).TextColor(foreground).SingleLine()
					if mode != "minimal" && artist != "" && height >= 32 {
						metadataText(c, artist).FontSize(10.5).TextColor(muted).SingleLine()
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
		if _, ok := taskbarConcept(theme); ok {
			transport = taskbarConceptTransport(transport, theme, style)
		} else if !clearSurface || transport.Hovered() {
			transport.Material(glass.Glass{Style: glass.Clear, Tint: foreground.Alpha(0.12)})
		}
		control := func(key string, icon *ui.SVG, size, w float32, label string) ui.Element {
			button := iconButton(c.Key(key), icon, size, muted, label).Size(w, controlHeight).Shrink(0)
			if key == "prev" || key == "next" {
				button = taskbarConceptKey(button, theme, style, false)
			}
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
			play.Background(play.AnimateColor("fill", fill, ui.Snappy)).TextColor(style.buttonInk)
			play = taskbarConceptKey(play, theme, style, true)
			play.Children(func() { playPause(c, play, a.pl.Playing(), 12) })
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
						identityIconAt(c, volumeIcon(a.volume), 14)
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
			taskbarResizeMark(c, grip, foreground.Alpha(0.55), true)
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

// Different skins reuse the same 5/6-DIP drag lane and report the same axis.
func taskbarResizeMark(c *ui.Context, grip ui.Element, ink ui.Color, vertical bool) {
	if hasIdentityIcon(c, iconIDResizeGrip) {
		grip.Center().Children(func() {
			mark := identityIconAt(c.Key("resize-mark"), iconResizeGrip, 14).Shrink(0).TextColor(ink).PassThrough().AccessHidden(true)
			if vertical {
				mark.Rotate(90)
			}
		})
		return
	}
	grip.Draw(func(p *ui.Painter, r ui.Rect) {
		if vertical {
			p.Fill(ui.Rect{X: r.X + 2, Y: r.Y + r.H*0.25, W: 2, H: r.H * 0.5}, ink, 1)
		} else {
			p.Fill(ui.Rect{X: r.X + r.W*0.25, Y: r.Y + 2, W: r.W * 0.5, H: 2}, ink, 1)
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
