package raster

import (
	"bytes"
	"testing"

	"github.com/egoist/mygo/internal/scene"
)

func TestOpaqueVerticalSpanEligibility(t *testing.T) {
	from := scene.Color{R: 44, G: 49, B: 61, A: 255}
	to := scene.Color{R: 27, G: 31, B: 36, A: 255}
	for _, tc := range []struct {
		name       string
		paint      scene.Paint
		opacity    float32
		x1, y1     float32
		alpha      byte
		extra, yes bool
	}{
		{"opaque-vertical", scene.PaintLinearStops, 1, 21, 136, 255, false, true},
		{"slight-diagonal", scene.PaintLinearStops, 1, 21.0001, 136, 255, false, false},
		{"degenerate", scene.PaintLinearStops, 1, 21, 3, 255, false, false},
		{"translucent-stop", scene.PaintLinearStops, 1, 21, 136, 254, false, false},
		{"translucent-group", scene.PaintLinearStops, .9999, 21, 136, 255, false, false},
		{"more-stops", scene.PaintLinearStops, 1, 21, 136, 255, true, false},
		{"oklab", scene.PaintLinearStopsOklab, 1, 21, 136, 255, false, false},
		{"solid-high-contrast", scene.PaintSolid, 1, 21, 136, 255, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			stops := []scene.Stop{{Color: from, At: 0}, {Color: to, At: 1}}
			stops[1].Color.A = tc.alpha
			if tc.extra {
				stops = append(stops, stops[1])
			}
			op := scene.Op{Paint: tc.paint, Gradient: [4]float32{21, 3, tc.x1, tc.y1}, Stops: [2]int32{0, int32(len(stops))}}
			p := newPainter(&op, tc.opacity, stops)
			if got := p.opaqueVerticalStops(); got != tc.yes {
				t.Fatalf("opaque vertical span eligible = %t, want %t", got, tc.yes)
			}
		})
	}
}

func TestOpaqueVerticalSpansMatchPerPixelPaint(t *testing.T) {
	scene.FoldTranslations()
	from := scene.Stop{Color: scene.Color{R: 45, G: 50, B: 65, A: 255}, At: 0}
	to := scene.Stop{Color: scene.Color{R: 26, G: 30, B: 35, A: 255}, At: 1}
	for _, tc := range []struct {
		name          string
		width, height int
		shapeWidth    float32
		clear         scene.Color
	}{
		{"long-span-on-white", 1280, 172, 1272.5, scene.Color{R: 255, G: 255, B: 255, A: 255}},
		{"short-span-on-color", 27, 73, 2.125, scene.Color{R: 39, G: 173, B: 220, A: 255}},
		{"clipped-span-on-color", 37, 69, 31.25, scene.Color{R: 170, G: 63, B: 75, A: 255}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// Duplicate only the first stop to force the original per-pixel
			// path. At/before that stop both versions return the same color;
			// strictly after it, the old lookup skips the coincident stop and
			// interpolates the exact same start/end interval.
			s := scene.Scene{Width: tc.width, Height: tc.height, Clear: tc.clear, Stops: []scene.Stop{from, to}}
			slow := scene.Scene{Width: tc.width, Height: tc.height, Clear: tc.clear, Stops: []scene.Stop{from, from, to}}
			var fastR, slowR Renderer
			defer fastR.Release()
			defer slowR.Release()
			for _, phase := range []float32{0, .125, .5, .875, 5, 2.25, 0} {
				rect := scene.Rect{X: 4.25, Y: 7.25, W: tc.shapeWidth, H: float32(tc.height) - 13.5}
				dx := rect.X + rect.W/2
				fill := scene.Op{
					Kind: scene.OpFill, Paint: scene.PaintLinearStops, Rect: rect,
					Gradient: [4]float32{dx, rect.Y, dx, rect.Y + rect.H}, Stops: [2]int32{0, 2},
					Transform: scene.Translation(0, phase),
				}
				// Nested square/rounded clips meet both the interior and
				// fractional edge paths in the same scene.
				clip := scene.Rect{X: 3.75, Y: 8.125, W: float32(tc.width) - 8.25, H: float32(tc.height) - 15.625}
				s.Ops = []scene.Op{
					{Kind: scene.OpPushClip, Rect: clip},
					{Kind: scene.OpPushClip, Rect: clip, Radii: [4]float32{3, 2, 4, 3}, Transform: scene.Translation(0, phase/2)},
					fill, {Kind: scene.OpPopClip}, {Kind: scene.OpPopClip},
				}
				slow.Ops = append(slow.Ops[:0], s.Ops...)
				slow.Ops[2].Stops[1] = 3
				fastR.Render(&s)
				slowR.Render(&slow)
				if !bytes.Equal(fastR.Image.Pix, slowR.Image.Pix) {
					for i, got := range fastR.Image.Pix {
						if want := slowR.Image.Pix[i]; got != want {
							t.Fatalf("phase %g, byte %d: optimized %d != per-pixel %d", phase, i, got, want)
						}
					}
					t.Fatalf("phase %g: rendered sizes differ", phase)
				}
				// Make sure even the narrow case visibly paints a span.
				x, y := 5, tc.height/2
				if got := at(&fastR.Image, x, y); got == [4]byte{tc.clear.R, tc.clear.G, tc.clear.B, 255} {
					t.Fatalf("phase %g: gradient did not paint the clipped interior", phase)
				}
			}
		})
	}
}
