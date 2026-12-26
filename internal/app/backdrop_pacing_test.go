package app

import (
	"bytes"
	"fmt"
	"image/color"
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/player"
)

// A deterministic accelerated-demand model, rendered with the software
// Tester. This asserts cadence and distinct pixels, not native presentation.
func TestFogPaintPacing(t *testing.T) {
	for _, tc := range []struct{ hz, want int }{{60, 60}, {90, 90}, {120, 120}, {180, 90}} {
		t.Run(fmt.Sprintf("%dHz", tc.hz), func(t *testing.T) {
			now := time.Unix(1_700_000_000, 0)
			bd := backdropCache{last: now, speed: 1, drift: 2}
			builds, paints := 0, 0
			view := ui.NewTesterWith(func(c *ui.Context) {
				builds++
				ui.Box(c).Fill().Draw(func(p *ui.Painter, r ui.Rect) {
					paints++
					bd.draw(p, r, nil, ui.Hex("#795381"), true, true, true, true, true, [player.Bands]float32{}, false, 1)
				})
			}, 72, 48, ui.TesterOptions{Dark: true, RefreshHz: float32(tc.hz), Now: now})
			canvas, b0, p0, d0 := bd.canvas, builds, paints, bd.drift
			prev := bytes.Clone(view.Image().Pix)
			distinct, changed := 0, 0
			phase := bd.paintedDrift
			for range tc.hz {
				view.Advance(time.Second / time.Duration(tc.hz))
				if bd.paintedDrift != phase {
					distinct++
					phase = bd.paintedDrift
				}
				if !bytes.Equal(prev, view.Image().Pix) {
					changed++
					copy(prev, view.Image().Pix)
				}
			}
			t.Logf("%d Hz simulated display: scheduled=%d, advancing phases=%d, changed ROI=%d", tc.hz, paints-p0, distinct, changed)
			if paints-p0 != distinct || distinct != changed || distinct < tc.want-1 || distinct > tc.want+1 {
				t.Fatalf("want ~%d exact cadence/ROI changes", tc.want)
			}
			if math.Abs(bd.drift-d0-1) > .02 || builds != b0 || bd.canvas != canvas {
				t.Fatalf("clock or cache regression: drift=%v rebuilds=%d", bd.drift-d0, builds-b0)
			}
		})
	}
}

func TestFogPaintIdleLifecycle(t *testing.T) {
	var bd backdropCache
	gpu, fog, playing := true, true, true
	motion := 1.0
	tint := ui.Hex("#795381")
	var lv [player.Bands]float32
	for i := range lv {
		lv[i] = .6
	}
	paints := 0
	view := ui.NewTesterWith(func(c *ui.Context) {
		visible := !c.WindowHidden() && !c.Preferences().ReduceMotion
		ui.Box(c).Fill().Draw(func(p *ui.Painter, r ui.Rect) {
			paints++
			bd.draw(p, r, nil, tint, fog, gpu, visible && fog && gpu && motion > 0, visible, playing, lv, true, motion)
		})
	}, 72, 48, ui.TesterOptions{Dark: true, RefreshHz: 90, Now: time.Unix(1_700_000_000, 0)})
	advance := func() {
		for range 6 {
			view.Advance(50 * time.Millisecond)
		}
	}
	assertMotion := func(label string) {
		t.Helper()
		advance()
		if !view.FramePending() || bd.speed <= 0 || bd.paintedBass == 0 {
			t.Fatalf("%s did not move", label)
		}
	}
	assertRest := func(label string) {
		t.Helper()
		if view.FramePending() || bd.speed != 0 || bd.level.group(0, 16) != 0 {
			t.Fatalf("%s left animation or audio residual pending", label)
		}
		drift, count, img := bd.drift, paints, bytes.Clone(view.Image().Pix)
		view.Advance(time.Second)
		if bd.drift != drift || paints != count || !bytes.Equal(img, view.Image().Pix) || view.FramePending() {
			t.Fatalf("%s animated while resting", label)
		}
	}
	assertMotion("initial play")
	playing = false
	view.Frame()
	if !view.FramePending() || bd.speed <= 0 {
		t.Fatal("pause did not preserve the intended coast")
	}
	for range 40 {
		view.Advance(100 * time.Millisecond)
	}
	assertRest("paused glide completed")
	playing = true
	view.Frame()
	assertMotion("resume")
	view.SetWindowHidden(true)
	assertRest("playing hidden")
	view.SetWindowHidden(false)
	assertMotion("visible again")
	view.SetPreferences(ui.Preferences{ReduceMotion: true})
	assertRest("reduced motion")
	view.SetPreferences(ui.Preferences{})
	assertMotion("motion restored")
	motion = 0
	view.Frame()
	assertRest("speed zero")
	motion = 1
	view.Frame()
	assertMotion("speed restored")
	gpu = false
	view.Frame()
	assertRest("active GPU demoted to static software/WARP model")
	if w, h := bd.canvas.Size(); w != 10 || h != 7 {
		t.Fatalf("software canvas %dx%d", w, h)
	}
	tint = ui.Hex("#286d84")
	view.Frame()
	for range 10 {
		view.Advance(100 * time.Millisecond)
	}
	assertRest("static software after art transition")
	gpu = true
	view.Frame()
	assertMotion("accelerated backend restored")
	fog = false
	view.Frame()
	assertRest("Fog switched off")
}

// Reference the exact established map-uniform route. Palette, colors,
// fixed phase, bass, still mode, repeat cache and rounded edges must match
// byte-for-byte, including a palette changed then restored in one cache.
func TestFogCachedUniformPixels(t *testing.T) {
	var cache fogUniformCache
	cases := []struct {
		pal         coverPalette
		drift, bass float32
		still       bool
		radius      float32
	}{
		{tintPalette(ui.Hex("#795381")), 2, .55, false, 0},
		{tintPalette(ui.Hex("#795381")), 4, .76, false, 0},
		{tintPalette(ui.Hex("#216d84")), .9, .05, false, 8},
		{tintPalette(ui.Hex("#dedede")), 0, 0, true, 0},
		{tintPalette(ui.Hex("#795381")), 2, .55, false, 0},
		{paletteOf(paintCover(func(x, y int) color.RGBA { return color.RGBA{R: uint8(x * 2), G: uint8(y * 2), B: 130, A: 255} })), 1, .4, false, 0},
	}
	for i, tc := range cases {
		render := func(cached bool) []byte {
			v := ui.NewTester(func(c *ui.Context) {
				ui.Box(c).Fill().Draw(func(p *ui.Painter, r ui.Rect) {
					if cached {
						cache.draw(p, r, tc.pal, tc.drift, tc.bass, tc.still, tc.radius)
					} else {
						drawFogWithRadius(p, r, tc.pal, tc.drift, tc.bass, tc.still, tc.radius)
					}
				})
			}, 36, 28)
			return bytes.Clone(v.Image().Pix)
		}
		if !bytes.Equal(render(true), render(false)) {
			t.Fatalf("fixed phase palette %d differs from original pixels", i)
		}
	}
}

// Exercise the actual app backdrop wrapper, not just the cache's booleans. A
// paused track change may fade normally, but reduced motion goes directly to
// the exact target and the software Fog fallback never drifts while playing.
func TestBackdropCrossfadeRespectsMotionPreferences(t *testing.T) {
	for _, fog := range []bool{false, true} {
		t.Run(fmt.Sprintf("software-fog=%t", fog), func(t *testing.T) {
			a := newTestApp()
			a.settings = defaultSettings()
			a.settings.Fog = fog
			a.settings.FogSpeed = 1
			first, second := &artwork{tint: ui.RGB(200, 40, 40)}, &artwork{tint: ui.RGB(40, 40, 200)}
			art := first
			paints := 0
			v := ui.NewTesterWith(func(c *ui.Context) {
				// Count builds separately; the image equality checks also
				// catch repaint-only work changing the visible pixels.
				paints++
				a.backdrop(c, art, art.tint)
			}, 72, 48, ui.TesterOptions{Dark: true, RefreshHz: 180, Now: time.Unix(700, 0)})
			initial := bytes.Clone(v.Image().Pix)
			old := a.backdropCache.canvas
			if old == nil || v.FramePending() || a.pl.Playing() {
				t.Fatal("paused initial software backdrop did not rest")
			}
			art = second
			v.Frame()
			if a.backdropCache.before != old || a.backdropCache.canvas == nil || !v.FramePending() {
				t.Fatal("ordinary song switch did not retain previous canvas and ask for motion")
			}
			onset := bytes.Clone(v.Image().Pix)
			v.Advance(backdropFade / 4)
			middle := bytes.Clone(v.Image().Pix)
			if bytes.Equal(middle, onset) || a.backdropCache.before != old || !v.FramePending() {
				t.Fatal("fade did not visibly interpolate while retaining source")
			}
			v.Advance(backdropFade)
			final := bytes.Clone(v.Image().Pix)
			if bytes.Equal(final, middle) || bytes.Equal(final, initial) || a.backdropCache.before != nil || v.FramePending() {
				t.Fatal("fade failed to reach a different stable target and release source")
			}
			t.Logf("normal-motion software fog=%t: source, interpolated and destination pixels differ", fog)
			assertStill := func(label string) {
				t.Helper()
				before := paints
				pixels := bytes.Clone(v.Image().Pix)
				drift := a.backdropCache.drift
				v.Advance(time.Second)
				if paints != before || !bytes.Equal(pixels, v.Image().Pix) || a.backdropCache.drift != drift || v.FramePending() || a.backdropCache.before != nil {
					t.Fatalf("%s did not rest", label)
				}
			}
			assertStill("completed fade")
			// Explicit OS reduced motion: no retained old canvas, no frame
			// request and exact same endpoints as the animated path.
			v.SetPreferences(ui.Preferences{ReduceMotion: true})
			art = first
			v.Frame()
			if !bytes.Equal(v.Image().Pix, initial) || a.backdropCache.before != nil || v.FramePending() {
				t.Fatal("reduced-motion switch did not go straight to source endpoint")
			}
			art = second
			v.Frame()
			if !bytes.Equal(v.Image().Pix, final) || a.backdropCache.before != nil || v.FramePending() {
				t.Fatal("reduced-motion switch did not go straight to target endpoint")
			}
			assertStill("reduced-motion target")
			// Hiding an in-flight transition must stop work; after the full
			// wall duration the restored view is at the final target.
			v.SetPreferences(ui.Preferences{})
			art = first
			v.Frame()
			if a.backdropCache.before == nil {
				t.Fatal("restored normal-motion switch did not begin fading")
			}
			v.SetWindowHidden(true)
			v.Advance(backdropFade + 100*time.Millisecond)
			v.SetWindowHidden(false)
			v.Frame()
			if !bytes.Equal(v.Image().Pix, initial) || a.backdropCache.before != nil || v.FramePending() {
				t.Fatal("restored window retained stale transition")
			}
			assertStill("restored completed switch")
			// Software renderer must remain stationary even if playback is
			// active and Fog speed nonzero. GPU motion is covered separately.
			a.pl.Hold(time.Second)
			v.Frame()
			assertStill("software fallback during play")
		})
	}
}
