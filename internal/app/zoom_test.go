package app

import (
	"math"
	"runtime"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func TestInterfaceZoomSystemAndManual(t *testing.T) {
	a := searchApp()
	var zoom float32
	tt := ui.NewTester(func(c *ui.Context) { a.view(c); zoom = c.Zoom() }, 1800, 1200)
	tt.SetPreferences(ui.Preferences{TextScale: 1.2})
	tt.Frame()
	if zoom != 1.2 || a.settings.Zoom != 0 {
		t.Fatalf("default wanted system zoom 1.2, got %v / %v", zoom, a.settings.Zoom)
	}
	reset := ui.Cmd
	if runtime.GOOS == "darwin" {
		reset |= ui.Alt
	}
	presses := []struct {
		mods ui.Modifiers
		key  ui.Key
		want float32
	}{
		{ui.Cmd, ui.KeyEqual, 1.25},
		{ui.Cmd | ui.Shift, ui.KeyEqual, 1.5},
		{ui.Cmd, ui.KeyMinus, 1.25},
		{ui.Cmd, ui.KeyMinus, 1.1},
		{reset, ui.Key0, 1.2},
	}
	for i, press := range presses {
		tt.Key(press.mods, press.key)
		tt.Frame()
		if zoom != press.want {
			t.Fatalf("step %d: zoom %v, want %v", i, zoom, press.want)
		}
	}
	if a.settings.Zoom != 0 {
		t.Fatal("Reset did not restore system-following preference")
	}
	tt.SetPreferences(ui.Preferences{TextScale: 1.5})
	tt.Frame()
	if zoom != 1.5 {
		t.Fatalf("system change did not update zoom, got %v", zoom)
	}
	a.settings.Zoom = 0.8
	tt.Frame()
	if zoom != 0.8 {
		t.Fatalf("manual zoom not applied, got %v", zoom)
	}
}

func TestInterfaceZoomClampsRoom(t *testing.T) {
	cases := []struct {
		want, w, h float32
		minW, minH int
		expected   float32
	}{
		{2, 880, 580, 880, 580, 1},
		{2, 1100, 780, 880, 580, 1.25},
		{2, 1760, 1160, 880, 580, 2},
		{.8, 880, 580, 880, 580, .8},
		{2, 350, 580, 350, 580, 1},
		{2, 700, 1100, 350, 580, 1.89},
		{2, 800, 550, 880, 580, 1},
	}
	for _, tc := range cases {
		got := fitInterfaceZoom(tc.want, tc.w, tc.h, tc.minW, tc.minH)
		if math.Abs(float64(got-tc.expected)) > .001 {
			t.Errorf("fit %v = %v, want %v", tc, got, tc.expected)
		}
		if tc.w >= float32(tc.minW) && tc.h >= float32(tc.minH) && (tc.w/got < float32(tc.minW)-0.1 || tc.h/got < float32(tc.minH)-0.1) {
			t.Errorf("clipped layout for %v", tc)
		}
	}
	a := searchApp()
	a.settings.Zoom = 2
	var w, h float32
	seen := map[float32]bool{}
	tt := ui.NewTester(func(c *ui.Context) { a.view(c); w, h = c.Size(); seen[c.Zoom()] = true }, 1180, 780)
	for _, width := range []int{880, 914, 1100, 1180, 1500} {
		tt.SetSize(width, 780)
		tt.Frame()
		if w < mainWindowMinWidth-.1 || h < mainWindowMinHeight-.1 {
			t.Fatalf("too-small layout after resize: %vx%v", w, h)
		}
		clear(seen)
		tt.Frame()
		if len(seen) != 1 {
			t.Fatalf("unstable zoom at %d: %v", width, seen)
		}
	}
}

func TestInterfaceZoomGrowthStaysInWorkArea(t *testing.T) {
	area := mygo.Rectangle{X: -1536, Y: 25, Width: 1536, Height: 900}
	for _, tc := range []struct {
		b      mygo.Rectangle
		dw, dh int
		want   mygo.Rectangle
	}{
		{mygo.Rectangle{X: -1436, Y: 100, Width: 900, Height: 600}, 200, 0, mygo.Rectangle{X: -1436, Y: 100, Width: 1100, Height: 600}},
		{mygo.Rectangle{X: -936, Y: 300, Width: 900, Height: 600}, 420, 270, mygo.Rectangle{X: -1320, Y: 55, Width: 1320, Height: 870}},
		{mygo.Rectangle{X: -1436, Y: 100, Width: 900, Height: 600}, 860, 560, area},
	} {
		if got := growInterfaceWindow(tc.b, area, tc.dw, tc.dh); got != tc.want {
			t.Errorf("%v grown by %dx%d = %v, want %v", tc.b, tc.dw, tc.dh, got, tc.want)
		}
	}
}

func TestInterfaceZoomNormalizesSettings(t *testing.T) {
	if defaultSettings().Zoom != 0 {
		t.Fatal("default should follow system text size")
	}
	for _, z := range zoomSteps {
		if got := normalizeInterfaceZoom(z); got != z {
			t.Fatalf("step %v became %v", z, got)
		}
	}
	for _, z := range []float64{0, -1, .1, 1.99, 10, math.NaN(), math.Inf(1)} {
		if got := normalizeInterfaceZoom(z); got != 0 {
			t.Fatalf("invalid value %v became %v", z, got)
		}
	}
}

// Explicitly sized track rows and the search input must grow together;
// the toolkit's default-font-only scaling would leave the rows unchanged.
func TestInterfaceZoomScalesExplicitGeometry(t *testing.T) {
	a := searchApp()
	tt := ui.NewTester(a.view, 1800, 1200)
	tt.SetPreferences(ui.Preferences{TextScale: 1})
	tt.Frame()
	label := a.results[0].Name
	was, ok := tt.Find(label)
	if !ok || was.H <= 0 {
		t.Fatalf("fixture row invisible: %v", was)
	}
	tt.SetPreferences(ui.Preferences{TextScale: 1.5})
	tt.Frame()
	now, ok := tt.Find(label)
	if !ok || math.Abs(float64(now.H/was.H)-1.5) > .05 {
		t.Errorf("track row height did not follow system zoom: %v -> %v", was, now)
	}
}

func TestInterfaceZoomAppearanceSelection(t *testing.T) {
	testLanguage(t, "en")
	a := searchApp()
	a.route = route{page: pageSettings}
	a.settings.AppTheme = "material-dark"
	// The row is available regardless of the app theme selection.
	tt := ui.NewTester(a.view, 1800, 1200)
	tt.SetPreferences(ui.Preferences{TextScale: 1})
	tt.Frame()
	b, ok := tt.AccessByRole(ui.RolePopUpButton, "Interface zoom")
	if !ok {
		t.Fatal("appearance zoom select unavailable")
	}
	tt.ClickAt(b.Bounds.X+b.Bounds.W/2, b.Bounds.Y+b.Bounds.H/2)
	tt.Frame()
	if err := tt.Click("125%"); err != nil {
		t.Fatalf("manual zoom unavailable: %v", err)
	}
	tt.Frame()
	if a.settings.Zoom != 1.25 {
		t.Fatalf("settings selection did not persist value: %v", a.settings.Zoom)
	}
}

func TestInterfaceZoomShortcutsAdvanceWhenClamped(t *testing.T) {
	a := searchApp()
	var applied float32
	tt := ui.NewTester(func(c *ui.Context) { a.view(c); applied = c.Zoom() }, 900, 600)
	tt.SetPreferences(ui.Preferences{TextScale: 1})
	tt.Frame()
	for _, want := range []float64{1.1, 1.25, 1.5, 1.75, 2} {
		tt.Key(ui.Cmd, ui.KeyEqual)
		tt.Frame()
		if a.settings.Zoom != want || applied > 1.03 {
			t.Fatalf("clamped zoom-in requested %v applied %v, want %v", a.settings.Zoom, applied, want)
		}
	}
	for _, want := range []float64{1.75, 1.5, 1.25, 1.1, 1, .9, .8} {
		tt.Key(ui.Cmd, ui.KeyMinus)
		tt.Frame()
		if a.settings.Zoom != want {
			t.Fatalf("zoom-out requested %v, want %v", a.settings.Zoom, want)
		}
	}
	if applied != .8 {
		t.Fatalf("zoom-out did not show 80%%: %v", applied)
	}
}
