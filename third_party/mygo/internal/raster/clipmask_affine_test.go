package raster

import (
	"bytes"
	"image"
	"math"
	"math/rand/v2"
	"testing"

	"github.com/egoist/mygo/internal/scene"
)

func TestAffineClipMaskInteriorMatchesReference(t *testing.T) {
	rng := rand.New(rand.NewPCG(775, 848))
	f := func(lo, hi float32) float32 { return lo + rng.Float32()*(hi-lo) }
	area := image.Rect(-40, -20, 300, 220)
	var out *scene.Image
	for i := range 160 {
		outer := scene.ClipShape{Rect: scene.Rect{X: -50, Y: -60, W: 380, H: 340}, Radii: scene.Uniform(22)}
		inner := scene.ClipShape{Rect: scene.Rect{X: -20, Y: -10, W: 270, H: 220}, Radii: scene.Uniform(f(0, 40)), Continuous: i%2 == 0}
		m := scene.Translation(f(0, 34), f(0, 40)).Mul(scene.Rotation(f(-55, 55))).Mul(scene.Scaling(f(.8, 1.3), f(.8, 1.3)))
		if i%4 == 0 {
			m = scene.Translation(260, 5).Mul(scene.Scaling(-1, 1))
		}
		if i%4 == 1 {
			m = scene.Matrix(1, -.12, .18, 1, 1, 4)
		}
		if i%9 == 0 {
			m.G = .001
			m.H = -.001
		} // deliberately uses exact fallback
		if i%11 == 0 {
			m = scene.Scaling(0, 1)
		}
		inner.Transform = m
		clips := []scene.ClipShape{outer, inner}
		if i%3 == 0 {
			clips = clips[1:]
		}
		if i%5 == 0 {
			clips = append(clips, scene.ClipShape{Rect: scene.Rect{X: 12, Y: 20, W: 210, H: 180}, Transform: scene.Translation(.33, 2).Mul(scene.Rotation(-7))})
		}
		want := referenceClipMask(clips, area)
		out = ClipMask(out, clips, area)
		if !bytes.Equal(out.Pix, want) {
			t.Fatalf("case %d: changed pixel under transform %+v", i, m)
		}
	}
}

func BenchmarkClipMaskAffineInteriors(b *testing.B) {
	area := image.Rect(0, 0, 1440, 840)
	card := scene.ClipShape{Rect: scene.Rect{X: 40, Y: 30, W: 1300, H: 750}, Radii: scene.Uniform(28)}
	for _, mode := range []string{"scale", "rotate", "nested", "perspective", "plain"} {
		b.Run(mode, func(b *testing.B) {
			clips := make([]scene.ClipShape, 1, 2)
			clips[0] = card
			dst := ClipMask(nil, clips, area)
			b.ReportAllocs()
			for i := 0; b.Loop(); i++ {
				c := card
				p := float32(i%17) / 17
				switch mode {
				case "scale":
					c.Transform = scene.Translation(5+p, 4).Mul(scene.Scaling(.93+p*.04, .93+p*.04))
				case "rotate":
					c.Transform = scene.Translation(22, 4).Mul(scene.Rotation(-4 + p*8))
				case "nested":
					c.Transform = scene.Translation(22, 4).Mul(scene.Rotation(-4 + p*8))
				case "perspective":
					c.Transform = scene.Projective(1, 0, 0, 1, 0, 0, .0001+p*.00004, 0)
				}
				clips[0] = c
				if mode == "nested" {
					clips = append(clips[:1], card)
				}
				dst = ClipMask(dst, clips, area)
			}
		})
	}
}

// Compare the exact discrete row, not just ordinary screen-space examples.
// Thresholds are set at and one ULP around actual inverse-mapped endpoints.
func TestAffineInteriorSpanStrictFinitePointPredicate(t *testing.T) {
	rng := rand.New(rand.NewPCG(9743, 4677))
	f := func(lo, hi float32) float32 { return lo + rng.Float32()*(hi-lo) }
	for i := range 3200 {
		scale := []float32{.75, 1, 1.25, 1.5, 2, 2.25, 3, 4}[i%8]
		sx, sy := scale, scale
		if i%2 == 0 {
			sx = -sx
		}
		if i%3 == 0 {
			sy = -sy
		}
		inv := scene.Translation(f(-37, 37), f(-31, 31)).Mul(scene.Rotation(f(-180, 180))).Mul(scene.Scaling(sx, sy))
		if i%11 == 0 {
			inv = scene.Matrix(sx, 0, 0, sy, 1.25, -2.5)
		}
		if i%13 == 0 {
			inv = scene.Matrix(0, sx, sy, 0, .25, -.75)
		}
		m, ok := inv.Inverse()
		if !ok {
			t.Fatal("generated singular affine")
		}
		lo := rng.IntN(400) - 200
		if i%7 == 0 {
			lo += 700000
		}
		if i%17 == 0 {
			lo -= 800000
		}
		hi := lo + 1 + rng.IntN(320)
		y := float32(rng.IntN(200)-100) + .5
		if i%19 == 0 {
			y += 900000
		}
		pivot0, pivot1 := lo+rng.IntN(hi-lo), lo+rng.IntN(hi-lo)
		x0, y0 := inv.Point(float32(pivot0)+.5, y)
		x1, y1 := inv.Point(float32(pivot1)+.5, y)
		a, z := min(x0, x1), max(x0, x1)
		b, w := min(y0, y1), max(y0, y1)
		if i%2 == 0 {
			a = math.Nextafter32(a, float32(math.Inf(-1)))
		}
		if i%3 == 0 {
			b = math.Nextafter32(b, float32(math.Inf(-1)))
		}
		if i%5 == 0 {
			z = math.Nextafter32(z, float32(math.Inf(1)))
		}
		if i%7 == 0 {
			w = math.Nextafter32(w, float32(math.Inf(1)))
		}
		c := maskClip{transform: m, inverse: inv, valid: true, coverInner: scene.Rect{X: a, Y: b, W: z - a, H: w - b}}
		if !c.affineInterior() {
			continue
		}
		gotlo, gothi := c.interiorSpan(lo, hi, y)
		for x := lo; x < hi; x++ {
			lx, ly := inv.Point(float32(x)+.5, y)
			rc := c.coverInner
			want := lx > rc.X && lx < rc.X+rc.W && ly > rc.Y && ly < rc.Y+rc.H
			got := x >= gotlo && x < gothi
			if got != want {
				t.Fatalf("case %d pixel x=%d, range=[%d,%d), map=%+v, inner=%+v: got %t want %t", i, x, gotlo, gothi, inv, rc, got, want)
			}
		}
	}
}

func TestAffineInteriorRejectsUnprovenCases(t *testing.T) {
	rc := scene.Rect{X: 1, Y: 1, W: 10, H: 10}
	valid := maskClip{valid: true, transform: scene.Scaling(1.25, 1.25), inverse: scene.Scaling(.8, .8), coverInner: rc}
	if !valid.affineInterior() {
		t.Fatal("valid ordinary affine declined")
	}
	cases := []maskClip{valid, valid, valid, valid, valid, valid, valid}
	cases[0].inverse = scene.Projective(1, 0, 0, 1, 0, 0, .001, 0)
	cases[1].valid = false
	cases[2].coverInner.W = 0
	cases[3].coverInner.X = float32(math.NaN())
	cases[4].inverse.X = float32(math.Inf(1))
	cases[5].inverse.A = 1e6
	cases[6].coverProjective = true
	for i, c := range cases {
		if c.affineInterior() {
			t.Fatalf("unproven case %d admitted", i)
		}
	}
}

func TestAffineClipMaskSmallAndLargeOffsetFallback(t *testing.T) {
	for _, area := range []image.Rectangle{image.Rect(-4, -5, 90, 90), image.Rect((1<<20)+128, -3, (1<<20)+280, 50)} {
		x, y := float32(area.Min.X), float32(area.Min.Y)
		clips := []scene.ClipShape{{Rect: scene.Rect{X: x, Y: y, W: float32(area.Dx()), H: float32(area.Dy())}, Radii: scene.Uniform(4), Transform: scene.Translation(x, y).Mul(scene.Scaling(.98, 1.02)).Mul(scene.Translation(-x, -y))}}
		if actual, want := ClipMask(nil, clips, area).Pix, referenceClipMask(clips, area); !bytes.Equal(actual, want) {
			t.Fatalf("fallback pixel mismatch for %v", area)
		}
	}
}
