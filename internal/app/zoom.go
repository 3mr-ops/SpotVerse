package app

import (
	"math"
	"runtime"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// Adapted from MySpotify's interface-zoom feature by margbug01:
// https://github.com/margbug01/MySpotify/commit/bd6298bc38722af82dc39bceaa3b79f3e1bc1a8b
// with thanks to yahinstudio's accessibility report #95.
var zoomSteps = []float64{0.8, 0.9, 1, 1.1, 1.25, 1.5, 1.75, 2}

// normalizeInterfaceZoom accepts the persisted manual choices, with zero
// following the host's accessibility text scale.
func normalizeInterfaceZoom(z float64) float64 {
	for _, step := range zoomSteps {
		if math.Abs(z-step) < 0.001 {
			return step
		}
	}
	return 0
}

func (a *app) wantedZoom(c *ui.Context) float32 {
	if z := normalizeInterfaceZoom(a.settings.Zoom); z > 0 {
		return float32(z)
	}
	return systemTextZoom(c.Preferences().TextScale)
}

func systemTextZoom(z float32) float32 {
	if z <= 0 || math.IsNaN(float64(z)) || math.IsInf(float64(z), 0) {
		return 1
	}
	return max(0.25, min(z, 5))
}

// Ordinary windows retain the layout minimum. The explicit narrow
// Now Playing portrait is the one exception: keep its narrow geometry.
func (a *app) zoomMinimum(windowWidth float32) (int, int) {
	if a.nowPlaying && a.portraitAvailable() && (windowWidth < mainWindowMinWidth || a.settings.LyricsVisualizer == artworkGlowMode) {
		return portraitMinWidth, mainWindowMinHeight
	}
	return mainWindowMinWidth, mainWindowMinHeight
}

// Round the available ratio down to hundredths so a size measurement
// after the zoom cannot produce a repeated relayout. The tiny tolerance
// corrects a floating-point representation error, not a layout shortfall.
func fitInterfaceZoom(want, windowWidth, windowHeight float32, minW, minH int) float32 {
	if want <= 1 {
		return want
	}
	room := math.Floor(float64(min(windowWidth/float32(minW), windowHeight/float32(minH)))*100+0.001) / 100
	if room <= 0 {
		return 1
	}
	return max(1, min(want, float32(room)))
}

func (a *app) zoom(c *ui.Context) float32 {
	w, h := c.Size()
	w *= c.Zoom()
	h *= c.Zoom()
	minW, minH := a.zoomMinimum(w)
	return fitInterfaceZoom(a.wantedZoom(c), w, h, minW, minH)
}

// Grow once per requested zoom change, rather than trying to re-expand
// every time the listener manually shrinks the window. A system text-size
// change also takes this route. Maximized/fullscreen windows never move.
func (a *app) syncInterfaceZoom(c *ui.Context) {
	want := a.wantedZoom(c)
	if a.zoomRequested != want {
		a.zoomRequested = want
		if want > 1 {
			w, _ := c.Size()
			minW, minH := a.zoomMinimum(w * c.Zoom())
			a.growForZoom(want, minW, minH)
		}
	}
	c.SetZoom(a.zoom(c))
}

func (a *app) setZoom(c *ui.Context, z float64) {
	a.settings.Zoom = normalizeInterfaceZoom(z)
	a.settings.save()
	a.redraw()
	// The following frame applies the zoom and grows the native window.
	// Avoid a native resize for headless tests or an unchanged preference.
}

func (a *app) growForZoom(want float32, minW, minH int) {
	if a.win == nil {
		return
	}
	a.post(func() {
		// Skip a stale request if a later shortcut already changed zoom.
		if a.zoomRequested != want || a.win.IsMaximized() || a.win.IsFullScreen() {
			return
		}
		w, h := a.win.ContentSize()
		if w <= 0 || h <= 0 {
			return
		}
		dw := max(0, int(math.Ceil(float64(minW)*float64(want)))-w)
		dh := max(0, int(math.Ceil(float64(minH)*float64(want)))-h)
		if dw == 0 && dh == 0 {
			return
		}
		b := a.win.Bounds()
		for _, d := range mygo.Screen.Displays() {
			if x, y := b.X+b.Width/2, b.Y+b.Height/2; x >= d.Bounds.X && x < d.Bounds.X+d.Bounds.Width && y >= d.Bounds.Y && y < d.Bounds.Y+d.Bounds.Height {
				grown := growInterfaceWindow(b, d.WorkArea, dw, dh)
				if grown != b {
					a.win.SetBounds(grown)
				}
				return
			}
		}
	})
}

// Limit a growth to the current display's work area and keep the grown
// window inside it where possible. Do not shrink an already oversized window.
func growInterfaceWindow(b, area mygo.Rectangle, dw, dh int) mygo.Rectangle {
	if dw > 0 {
		b.Width = max(b.Width, min(b.Width+dw, area.Width))
		b.X = max(area.X, min(b.X, area.X+area.Width-b.Width))
	}
	if dh > 0 {
		b.Height = max(b.Height, min(b.Height+dh, area.Height))
		b.Y = max(area.Y, min(b.Y, area.Y+area.Height-b.Height))
	}
	return b
}

func (a *app) zoomShortcuts(c *ui.Context) {
	in := func() {
		for _, z := range zoomSteps {
			if z > float64(a.wantedZoom(c))+0.005 {
				a.setZoom(c, z)
				return
			}
		}
	}
	c.OnShortcut(ui.Cmd, ui.KeyEqual, in)
	c.OnShortcut(ui.Cmd|ui.Shift, ui.KeyEqual, in)
	c.OnShortcut(ui.Cmd, ui.KeyMinus, func() {
		for i := len(zoomSteps) - 1; i >= 0; i-- {
			if zoomSteps[i] < float64(a.wantedZoom(c))-0.005 {
				a.setZoom(c, zoomSteps[i])
				return
			}
		}
	})
	reset := ui.Cmd
	if runtime.GOOS == "darwin" {
		reset |= ui.Alt
	}
	c.OnShortcut(reset, ui.Key0, func() { a.setZoom(c, 0) })
}

func zoomKeys() (in, out, reset string) {
	if runtime.GOOS == "darwin" {
		return "⌘+", "⌘−", "⌥⌘0"
	}
	return "Ctrl+Plus", "Ctrl+Minus", "Ctrl+0"
}
