package app

import (
	"bytes"
	"fmt"
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// Model an accelerated drawing request in the software Tester. This exercises
// real shader submission, phase, cache and toolkit pacing with a deterministic
// clock; it intentionally does not claim GPU throughput or native presentation.
func TestArtworkGlowPaintPacing(t *testing.T) {
	for _, tc := range []struct{ hz, want int }{{60, 60}, {90, 90}, {120, 120}, {180, 90}} {
		t.Run(fmt.Sprintf("%dHz", tc.hz), func(t *testing.T) {
			var g portraitGlowCache
			move, builds, paints := false, 0, 0
			view := ui.NewTesterWith(func(c *ui.Context) {
				builds++
				ui.Box(c).Fill().Draw(func(p *ui.Painter, r ui.Rect) {
					paints++
					g.draw(p, r, ui.Hex("#3073b8"), ui.Hex("#209b95"), move, false, true)
				})
			}, 96, 96, ui.TesterOptions{Dark: true, RefreshHz: float32(tc.hz), Now: time.Unix(1_700_000_000, 0)})
			if view.FramePending() || g.canvas == nil {
				t.Fatal("paused glow must paint once and rest")
			}
			move = true
			view.Frame()
			canvas, b0, p0, phase0 := g.canvas, builds, paints, g.paintedPhase
			if phase0 != g.phase || !view.FramePending() {
				t.Fatal("active glow did not request movement")
			}
			first := bytes.Clone(view.Image().Pix)
			phase, distinct := phase0, 0
			previous, visibleChanges := bytes.Clone(first), 0
			for i := 1; i <= tc.hz; i++ {
				oldPaints := paints
				view.Advance(time.Second / time.Duration(tc.hz))
				if !bytes.Equal(previous, view.Image().Pix) {
					visibleChanges++
					copy(previous, view.Image().Pix)
				}
				if g.phase != g.paintedPhase {
					t.Fatal("canvas phase lagged behind its active paint")
				}
				if g.paintedPhase != phase {
					distinct++
					phase = g.paintedPhase
				} else if paints != oldPaints {
					t.Fatal("an active scheduled paint did not advance the phase")
				}
			}
			if n := paints - p0; n != distinct || n < tc.want-1 || n > tc.want+1 {
				t.Fatalf("%d paints, %d distinct shader phases; want ~%d", n, distinct, tc.want)
			}
			t.Logf("%d Hz simulated display: %d scheduled paints, %d distinct shader phases, %d successive changed ROI images", tc.hz, paints-p0, distinct, visibleChanges)
			if visibleChanges != distinct {
				t.Fatalf("changed ROI images %d, want %d advancing shader phases for this controlled fixture", visibleChanges, distinct)
			}
			if builds != b0 || g.canvas != canvas {
				t.Fatalf("continuous glow rebuilt the view or reallocated the canvas: builds=%d", builds-b0)
			}
			if math.Abs(float64(g.phase-phase0)-0.8) > 0.02 || bytes.Equal(first, view.Image().Pix) {
				t.Fatalf("glow phase/pixels did not advance at the original wall-clock speed: phase=%v", g.phase-phase0)
			}
		})
	}
}

func TestArtworkGlowPaintIdleLifecycle(t *testing.T) {
	var g portraitGlowCache
	gpu, move := true, true
	c1, c2 := ui.Hex("#3073b8"), ui.Hex("#209b95")
	paints := 0
	view := ui.NewTesterWith(func(c *ui.Context) {
		visible, reduce := !c.WindowHidden(), c.Preferences().ReduceMotion
		ui.Box(c).Fill().Draw(func(p *ui.Painter, r ui.Rect) {
			paints++
			g.draw(p, r, c1, c2, visible && move, reduce, gpu)
		})
	}, 96, 96, ui.TesterOptions{Dark: true, RefreshHz: 120, Now: time.Unix(1_700_000_000, 0)})
	still := bytes.Clone(view.Image().Pix)
	view.Advance(250 * time.Millisecond)
	if g.phase == 0 || bytes.Equal(still, view.Image().Pix) {
		t.Fatal("moving glow did not move")
	}
	assertRest := func(label string) {
		t.Helper()
		if view.FramePending() {
			t.Fatalf("%s left a frame request pending", label)
		}
		phase, count := g.phase, paints
		before := bytes.Clone(view.Image().Pix)
		view.Advance(time.Second)
		if g.phase != phase || paints != count || !bytes.Equal(before, view.Image().Pix) || view.FramePending() {
			t.Fatalf("%s glow still animated", label)
		}
	}
	move = false
	view.Frame()
	assertRest("pause")
	move = true
	view.Frame()
	view.Advance(250 * time.Millisecond)
	view.SetWindowHidden(true)
	assertRest("hidden")
	view.SetWindowHidden(false)
	if !view.FramePending() {
		t.Fatal("visible playing glow did not resume")
	}
	view.Advance(250 * time.Millisecond)
	view.SetPreferences(ui.Preferences{ReduceMotion: true})
	if g.phase != 0 || g.paintedPhase != 0 || !bytes.Equal(still, view.Image().Pix) {
		t.Fatal("reduced motion did not restore the shader's stable initial frame")
	}
	assertRest("reduced motion while playing")
	view.SetPreferences(ui.Preferences{})
	view.Advance(250 * time.Millisecond)
	gpu = false
	view.Frame()
	if g.paintedGPU {
		t.Fatal("software fallback retained the moving shader canvas")
	}
	soft := bytes.Clone(view.Image().Pix)
	assertRest("software fallback")
	if bytes.Equal(soft, still) {
		t.Fatal("software fallback did not replace the shader with its existing static gradient")
	}
	// Color change/resize update the resting fallback once, without increasing its rate.
	c1 = ui.Hex("#b83b2f")
	view.Frame()
	if bytes.Equal(soft, view.Image().Pix) {
		t.Fatal("static fallback did not update with the new palette")
	}
	view.SetSize(112, 96)
	if w, h := g.canvas.Size(); w != 28 || h != 24 {
		t.Fatalf("static fallback canvas size = %dx%d", w, h)
	}
	assertRest("resized software fallback")
	gpu = true
	view.Frame()
	if !g.paintedGPU || !view.FramePending() {
		t.Fatal("accelerated motion did not resume")
	}
}
