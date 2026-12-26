//go:build windows

package app

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

// The placement slider uses the available space without moving past the taskbar region.
func TestTaskbarWidgetPlacement(t *testing.T) {
	for _, step := range []struct {
		percent float64
		want    int32
	}{{-5, 100}, {0, 100}, {50, 150}, {100, 200}, {120, 200}} {
		if got := taskbarWidgetLeft(100, 480, 280, step.percent); got != step.want {
			t.Errorf("placement at %.0f%% = %d, want %d", step.percent, got, step.want)
		}
	}
}

// The clear theme preserves the background and the frosted theme lets it influence the rendered color.
func TestTaskbarTranslucentSurfaces(t *testing.T) {
	pixel := func(theme string, background ui.Color) [4]uint8 {
		view := ui.NewTester(func(c *ui.Context) {
			ui.Box(c).Fill().Background(background).DrawOver(func(p *ui.Painter, r ui.Rect) {
				drawTaskbarSurface(p, r, theme, taskbarWidgetColors(theme, "ocean", "", ui.Hex("#AAAACC")))
			})
		}, 160, 38)
		view.Frame()
		rgba := view.Image().RGBAAt(80, 19)
		return [4]uint8{rgba.R, rgba.G, rgba.B, rgba.A}
	}
	light, dark := ui.Hex("#E1D8C8"), ui.Hex("#202838")
	clear := pixel("clear", light)
	if !taskbarUsesAlpha("clear") || clear != [4]uint8{light.R, light.G, light.B, 255} {
		t.Fatalf("clear surface covered its background: %v", clear)
	}
	frost := pixel("matte-frost", light)
	if !taskbarUsesAlpha("matte-frost") || frost == clear || frost == pixel("matte-frost", dark) {
		t.Fatalf("frosted surface did not blend with its background: %v", frost)
	}
}

// Timeline keeps a working scrubber ahead of the playback controls.
func TestTaskbarTimelineSeeks(t *testing.T) {
	testLanguage(t, "en")
	a := newTestApp()
	a.pl.Cue([]spotify.Track{{ID: "track", Name: "Song title", Duration: 180000}})
	view := ui.NewTester(a.taskbarView, 344, 40)
	view.Frame()
	artwork, _ := view.Find("Song title")
	prev, _ := view.Find("Previous")
	if artwork.X >= prev.X {
		t.Fatal("Artwork should lead with track information")
	}
	a.settings.TaskbarMode = "timeline"
	view.Frame()
	prev, _ = view.Find("Previous")
	slider, ok := view.AccessByRole(ui.RoleSlider, "Playback position")
	if !ok || slider.Bounds.X+slider.Bounds.W > prev.X {
		t.Fatal("Timeline scrubber should precede the playback controls")
	}
	var seek time.Duration
	a.pl.Control = func(action string, value any) bool {
		if action == "seek" {
			seek = value.(time.Duration)
			return true
		}
		return false
	}
	view.ClickAt(slider.Bounds.X+slider.Bounds.W*0.6, slider.Bounds.Y+slider.Bounds.H/2)
	if seek < 90*time.Second || seek > 125*time.Second {
		t.Fatalf("Timeline sought to %v", seek)
	}
	for _, theme := range taskbarThemes {
		a.settings.TaskbarTheme = theme.id
		view.Frame()
		saveTestFrame(t, view, "taskbar-mode-"+theme.id+".png")
	}
}

// Even at the minimum taskbar size, the three transport controls fit separately.
func TestTaskbarWidgetControlsFit(t *testing.T) {
	testLanguage(t, "en")
	a := newTestApp()
	a.pl.Cue([]spotify.Track{{ID: "track", Name: "raise my voice", Duration: 180000}})
	view := ui.NewTester(a.taskbarView, 164, 23)
	view.Frame()
	preview := ui.NewTester(a.taskbarView, 344, 38)
	preview.Frame()
	media, gotMedia := preview.AccessByRole(ui.RoleButton, "raise my voice")
	previous, gotPrevious := preview.Find("Previous")
	if !gotMedia || !gotPrevious || previous.X-(media.Bounds.X+media.Bounds.W) < 10 {
		t.Fatal("regular widget has no breathing room between the title and playback controls")
	}
	saveTestFrame(t, preview, "spotverse-taskbar-preview.png")
	var right float32
	for _, name := range []string{"Previous", "Play/Pause", "Next"} {
		r, ok := view.Find(name)
		if !ok || r.X < right || r.X+r.W > 164 || r.Y < 0 || r.Y+r.H > 23 {
			t.Fatalf("taskbar control %q is clipped or overlaps: %v", name, r)
		}
		right = r.X + r.W
	}
}

// The toolbar toggles the widget, and settings preview choices update its appearance.
func TestTaskbarToolbarTogglesWidget(t *testing.T) {
	testLanguage(t, "en")
	a := newTestApp()
	a.settings = defaultSettings()
	view := ui.NewTester(a.view, 1160, 850)
	view.Frame()
	if err := view.Click("Taskbar player"); err != nil {
		t.Fatal(err)
	}
	view.Frame()
	if !a.settings.MiniTaskbar || a.route.page == pageSettings {
		t.Fatal("the toolbar did not enable the widget in place")
	}
	a.settingsSection = settingsTaskbar
	a.open(route{page: pageSettings})
	view.Frame()
	if err := view.Click("Pearl"); err != nil {
		t.Fatal(err)
	}
	if err := view.Click("Cover art colors"); err != nil {
		t.Fatal(err)
	}
	view.Advance(300 * time.Millisecond)
	if err := view.Click("Ocean"); err != nil {
		t.Fatal(err)
	}
	if a.settings.TaskbarTheme != "pearl" || a.settings.TaskbarPalette != "ocean" {
		t.Fatal("choosing a palette changed the theme")
	}
	a.settings.TaskbarColor = "#6F42D8"
	view.Frame()
	if err := view.Click("Glacier"); err != nil {
		t.Fatal(err)
	}
	if a.settings.TaskbarColor != "#6F42D8" || a.settings.TaskbarPalette != "ocean" {
		t.Fatal("choosing a theme reset the palette or custom color")
	}
	if err := view.Click("Minimal"); err != nil {
		t.Fatal(err)
	}
	if a.settings.TaskbarTheme != "frost" || a.settings.TaskbarMode != "minimal" {
		t.Fatalf("theme and layout = %q, %q", a.settings.TaskbarTheme, a.settings.TaskbarMode)
	}
	saveTestFrame(t, view, "spotverse-taskbar-settings.png")
}

// A maximized window that leaves the taskbar visible must not hide the widget.
func TestTaskbarFullscreenBounds(t *testing.T) {
	screen := taskbarRect{left: -1920, right: 0, bottom: 1080}
	if !coversMonitor(screen, screen, 2) {
		t.Fatal("a fullscreen window on a negative-coordinate screen was missed")
	}
	work := screen
	work.bottom -= 48
	if coversMonitor(work, screen, 2) {
		t.Fatal("a maximized window was mistaken for fullscreen")
	}
}

// The pause timer starts hiding at the selected threshold and resets on playback.
func TestTaskbarPauseVisibility(t *testing.T) {
	s := settings{TaskbarPauseMinutes: 5}
	now := time.Date(2026, 12, 13, 9, 0, 0, 0, time.UTC)
	if s.taskbarHiddenForPlayback(true, now.Add(-4*time.Minute), now) {
		t.Fatal("widget hid before the pause timeout")
	}
	if !s.taskbarHiddenForPlayback(true, now.Add(-5*time.Minute), now) {
		t.Fatal("widget remained visible at the pause timeout")
	}
	if s.taskbarHiddenForPlayback(true, time.Time{}, now) {
		t.Fatal("widget stayed hidden after playback resumed")
	}
	s.TaskbarHideIdle = true
	if !s.taskbarHiddenForPlayback(false, time.Time{}, now) {
		t.Fatal("idle visibility setting was ignored")
	}
}

// Arabic labels and titles leave the timeline direction and seek input in sync.
func TestArabicTaskbarTimeline(t *testing.T) {
	testLanguage(t, "ar")
	a := newTestApp()
	a.settings.TaskbarMode = "timeline"
	a.pl.Cue([]spotify.Track{{ID: "night", Name: "ليل (Live)", Artists: []spotify.Artist{{Name: "فنان"}}, Duration: 180000}})
	view := ui.NewTester(a.taskbarView, 344, 40)
	view.SetDirection(ui.RightToLeft)
	view.Frame()
	saveTestFrame(t, view, "ar-taskbar-timeline.png")
	slider, ok := view.AccessByRole(ui.RoleSlider, "تقدّم التشغيل")
	if !ok {
		t.Fatal("Arabic timeline has no seek control")
	}
	var seek time.Duration
	a.pl.Control = func(action string, value any) bool {
		if action == "seek" {
			seek = value.(time.Duration)
		}
		return true
	}
	view.ClickAt(slider.Bounds.X+slider.Bounds.W*0.75, slider.Bounds.Y+slider.Bounds.H/2)
	if seek < 117*time.Second || seek > 153*time.Second {
		t.Fatalf("the RTL taskbar timeline sought to %v", seek)
	}
}

func TestTaskbarCoveringWindowOverlap(t *testing.T) {
	player := taskbarRect{-320, 1000, -20, 1040}
	for _, tc := range []struct {
		w    taskbarRect
		want bool
	}{
		{taskbarRect{-500, 300, 0, 1000}, false},
		{taskbarRect{-500, 300, 0, 1001}, true},
		{taskbarRect{0, 300, 900, 1040}, false},
		{taskbarRect{-350, 1030, -50, 1060}, true},
	} {
		if got := taskbarRectsOverlap(tc.w, player); got != tc.want {
			t.Errorf("overlap of %+v = %v, want %v", tc.w, got, tc.want)
		}
	}
}

// The slider reaches both physical monitor edges and the middle, even
// on a secondary monitor whose signed coordinate origin is negative.
func TestTaskbarWidgetFullRangeUsesOnlyWidth(t *testing.T) {
	for _, test := range []struct {
		left, right, width int32
		percent            float64
		want               int32
	}{
		{0, 1920, 398, 0, 0},
		{0, 1920, 398, 50, 761},
		{0, 1920, 398, 100, 1522},
		{-1920, 0, 398, 0, -1920},
		{-1920, 0, 398, 50, -1159},
		{-1920, 0, 398, 100, -398},
	} {
		if got := taskbarWidgetLeft(test.left, test.right, test.width, test.percent); got != test.want {
			t.Errorf("physical placement %v at %.2f = %d, want %d", test, test.percent, got, test.want)
		}
	}
}

// Import old relative positions without moving the widget's screen X.
func TestTaskbarWidgetFullRangePreservesOldSlot(t *testing.T) {
	for _, test := range []struct {
		start, end, width, barWidth int32
		old                         float64
		wantX                       int32
	}{
		{8, 720, 398, 1920, 0, 8},
		{8, 720, 398, 1920, 50, 165},
		{1056, 1477, 398, 1920, 100, 1079},
		{8, 540, 440, 1440, 100, 100},
	} {
		p := taskbarMigratePosition(test.start, test.end, test.width, test.barWidth, test.old)
		if got := taskbarWidgetLeft(0, test.barWidth, test.width, p); got != test.wantX {
			t.Fatalf("migrated percentage %.3f preserves x=%d, want %d", p, got, test.wantX)
		}
	}
}

// The user-facing slider uses physical left/right even in a mirrored
// locale, writes the new setting only, and reaches the real endpoints.
func TestTaskbarFullWidthSettingsSlider(t *testing.T) {
	testLanguage(t, "en")
	a := newTestApp()
	a.settings.TaskbarSide = "left"
	a.settings.TaskbarPosition = 15
	view := ui.NewTester(func(c *ui.Context) { a.taskbarPlacementSettings(c, paletteFor(c.Theme())) }, 600, 150)
	view.SetDirection(ui.RightToLeft)
	view.Frame()
	acc, ok := view.AccessByRole(ui.RoleSlider, "Taskbar position")
	if !ok {
		t.Fatal("missing full taskbar slider")
	}
	r := acc.Bounds
	view.ClickAt(r.X+r.W-2, r.Y+r.H/2)
	view.Frame()
	if p := a.settings.TaskbarFullPosition; p == nil || *p != 100 {
		t.Fatalf("physical right ended at full position %v (actual %.3f)", p, a.settings.taskbarPositionValue())
	}
	view.ClickAt(r.X+2, r.Y+r.H/2)
	view.Frame()
	if p := a.settings.TaskbarFullPosition; p == nil || *p != 0 || a.settings.TaskbarPosition != 15 || a.settings.TaskbarSide != "left" {
		t.Fatalf("physical left did not preserve legacy data: %v, actual %.3f, legacy %.2f/%s", p, a.settings.taskbarPositionValue(), a.settings.TaskbarPosition, a.settings.TaskbarSide)
	}
	if view.HasText("Left side") || view.HasText("Right side") {
		t.Fatal("obsolete half-taskbar selector remains")
	}
}

// The exact-center shortcut saves 50% on the selected monitor and does not
// affect the continuous slider's ability to leave that point afterward.
func TestTaskbarCenterPositionSavesExactMidpoint(t *testing.T) {
	testLanguage(t, "en")
	for _, rtl := range []bool{false, true} {
		a := newTestApp()
		a.settings.path = filepath.Join(t.TempDir(), "settings.json")
		a.settings.TaskbarDisplay = "secondary-monitor"
		pos := 17.3
		a.settings.TaskbarFullPosition = &pos
		view := ui.NewTester(func(c *ui.Context) { a.taskbarPlacementSettings(c, paletteFor(c.Theme())) }, 600, 150)
		if rtl {
			view.SetDirection(ui.RightToLeft)
		}
		view.Frame()
		click(t, view, "Center taskbar player")
		if a.settings.taskbarPositionValue() != 50 || a.settings.TaskbarDisplay != "secondary-monitor" {
			t.Fatalf("RTL=%t centered %.9f on %q", rtl, a.settings.taskbarPositionValue(), a.settings.TaskbarDisplay)
		}
		raw, err := os.ReadFile(a.settings.path)
		if err != nil {
			t.Fatal(err)
		}
		var persisted settings
		if err := json.Unmarshal(raw, &persisted); err != nil || persisted.taskbarPositionValue() != 50 || persisted.TaskbarDisplay != "secondary-monitor" {
			t.Fatalf("incorrect midpoint persistence: err %v, position %.9f, monitor %q", err, persisted.taskbarPositionValue(), persisted.TaskbarDisplay)
		}
		slider, ok := view.AccessByRole(ui.RoleSlider, "Taskbar position")
		if !ok {
			t.Fatal("center action removed the taskbar slider")
		}
		r := slider.Bounds
		view.ClickAt(r.X+r.W*.52, r.Y+r.H/2)
		view.Frame()
		if got := a.settings.taskbarPositionValue(); got <= 50 || got >= 55 {
			t.Fatalf("RTL=%t slider snapped or could not leave center: %.9f", rtl, got)
		}
	}
}

func TestArabicTaskbarCenterUsesLocalizedControl(t *testing.T) {
	testLanguage(t, "ar")
	a := newTestApp()
	a.settings.path = filepath.Join(t.TempDir(), "settings.json")
	a.settings.TaskbarDisplay = "secondary-monitor"
	view := ui.NewTester(func(c *ui.Context) { a.taskbarPlacementSettings(c, paletteFor(c.Theme())) }, 560, 140)
	view.SetDirection(ui.RightToLeft)
	view.Frame()
	click(t, view, l10n.T("Center taskbar player"))
	if a.settings.taskbarPositionValue() != 50 || a.settings.TaskbarDisplay != "secondary-monitor" {
		t.Fatal("Arabic Center did not use the exact midpoint of the selected display")
	}
}
