package raster

import (
	"bytes"
	"fmt"
	"math/rand"
	"slices"
	"testing"

	"github.com/egoist/mygo/internal/scene"
)

func legacyGradientBlend(p []byte, c [4]float32, cov float32) {
	a := c[3] * cov
	if a <= 0 {
		return
	}
	inv := 1 - a
	p[0] = to8(c[2]*cov + float32(p[0])/255*inv)
	p[1] = to8(c[1]*cov + float32(p[1])/255*inv)
	p[2] = to8(c[0]*cov + float32(p[2])/255*inv)
	p[3] = to8(a + float32(p[3])/255*inv)
}

func TestOpaqueBlendExactLegacy(t *testing.T) {
	rng := rand.New(rand.NewSource(42))
	for i := 0; i < 20000; i++ {
		alpha := rng.Float32()
		cov := rng.Float32()
		if i%3 == 0 {
			alpha = 1
			cov = 1
		}
		if i%5 == 0 {
			cov = 1
		}
		c := [4]float32{rng.Float32() * alpha, rng.Float32() * alpha, rng.Float32() * alpha, alpha}
		got := []byte{byte(rng.Intn(256)), byte(rng.Intn(256)), byte(rng.Intn(256)), byte(rng.Intn(256))}
		want := append([]byte(nil), got...)
		blend(got, c, cov)
		legacyGradientBlend(want, c, cov)
		if !bytes.Equal(got, want) {
			t.Fatalf("case %d: %v != %v", i, got, want)
		}
	}
}

func TestThreeStopSpanMatchesLegacy(t *testing.T) {
	rng := rand.New(rand.NewSource(2026))
	for i := 0; i < 2200; i++ {
		paint := scene.PaintLinearStops
		if i%2 == 0 {
			paint = scene.PaintRadial
		}
		stops := []scene.Stop{
			{Color: scene.Color{R: byte(rng.Intn(256)), G: 233, B: 77, A: byte(rng.Intn(256))}, At: 0.1},
			{Color: scene.Color{R: 24, G: byte(rng.Intn(256)), B: 177, A: byte(rng.Intn(256))}, At: 0.55},
			{Color: scene.Color{R: 244, G: 99, B: byte(rng.Intn(256)), A: byte(rng.Intn(256))}, At: 0.8},
		}
		if i%3 == 0 {
			stops[2].Color.A = 0
		}
		if i%5 == 0 {
			for j := range stops {
				stops[j].Color.A = 255
			}
		}
		if i%7 == 0 {
			stops[1].At = stops[0].At
		}
		if i%11 == 0 {
			stops[1].At = stops[2].At
		}
		g := [4]float32{rng.Float32()*100 - 20, rng.Float32()*70 - 10, rng.Float32() * 150, rng.Float32() * 80}
		if i%13 == 0 {
			if paint == scene.PaintRadial {
				g[2] = 0
			} else {
				g[2] = g[0]
				g[3] = g[1]
			}
		}
		op := scene.Op{Paint: paint, Gradient: g, Stops: [2]int32{0, 3}}
		opacity := rng.Float32()
		if i%4 == 0 {
			opacity = 1
		}
		p := newPainter(&op, opacity, stops)
		got := make([]byte, 4*128)
		_, _ = rng.Read(got)
		want := append([]byte(nil), got...)
		x0, x1 := rng.Intn(16), 112+rng.Intn(16)
		py := rng.Float32()*150 - 30
		p.srgbThreeStopSpan(got, x0, x1, py)
		for x := x0; x < x1; x++ {
			legacyGradientBlend(want[x*4:x*4+4], p.at(float32(x)+.5, py), 1)
		}
		if !bytes.Equal(got, want) {
			for j := range got {
				if got[j] != want[j] {
					t.Fatalf("case %d (%v), byte %d: optimized %d != legacy %d", i, paint, j, got[j], want[j])
				}
			}
		}
	}
}

func TestThreeStopFillExactPixelsAndDamage(t *testing.T) {
	scene.FoldTranslations()
	for _, paint := range []scene.Paint{scene.PaintLinearStops, scene.PaintRadial} {
		for _, border := range []bool{false, true} {
			for _, opaque := range []bool{false, true} {
				t.Run(fmt.Sprintf("%v/border=%t/opaque=%t", paint, border, opaque), func(t *testing.T) {
					stops := []scene.Stop{{Color: scene.Color{R: 44, G: 80, B: 151, A: 188}, At: 0.10}, {Color: scene.Color{R: 170, G: 63, B: 75, A: 225}, At: .55}, {Color: scene.Color{R: 140, G: 105, B: 95, A: 0}, At: .90}}
					if opaque {
						for j := range stops {
							stops[j].Color.A = 255
						}
					}
					s := scene.Scene{Width: 221, Height: 131, Clear: scene.Color{R: 33, G: 61, B: 81, A: 200}, Stops: stops}
					slow := s
					slow.Stops = []scene.Stop{stops[0], stops[0], stops[1], stops[2]}
					var fastR, slowR Renderer
					defer fastR.Release()
					defer slowR.Release()
					for _, phase := range []float32{0, .125, .5, 1.875, 5, 0} {
						clip := scene.Rect{X: 3.75, Y: 8.125, W: 203.5, H: 111.25}
						fill := scene.Op{Kind: scene.OpFill, Rect: scene.Rect{X: 4.25 + phase, Y: 6.25 + phase/2, W: 205.5, H: 118.25}, Paint: paint, Gradient: [4]float32{26.25 + phase, 28.5 + phase/2, 150, 119.625}, Stops: [2]int32{0, 3}, Radii: [4]float32{9, 3, 7, 10}}
						if border {
							fill.Border = scene.Uniform(2.5)
							fill.BorderColor = scene.Color{R: 90, G: 100, B: 110, A: 200}
						}
						s.Ops = []scene.Op{{Kind: scene.OpPushClip, Rect: clip}, {Kind: scene.OpPushClip, Rect: clip, Radii: [4]float32{9, 3, 6, 2}, Transform: scene.Translation(0, phase/2)}, fill, {Kind: scene.OpPopClip}, {Kind: scene.OpPopClip}}
						slow.Ops = append(slow.Ops[:0], s.Ops...)
						slow.Ops[2].Stops[1] = 4
						fastDamage := fastR.Render(&s)
						slowDamage := slowR.Render(&slow)
						if !slices.Equal(fastDamage, slowDamage) {
							t.Fatalf("phase %g damage %v != %v", phase, fastDamage, slowDamage)
						}
						if !bytes.Equal(fastR.Image.Pix, slowR.Image.Pix) {
							for j := range fastR.Image.Pix {
								if fastR.Image.Pix[j] != slowR.Image.Pix[j] {
									t.Fatalf("phase %g byte %d: %d != %d", phase, j, fastR.Image.Pix[j], slowR.Image.Pix[j])
								}
							}
							t.Fatal("pixel lengths differ")
						}
					}
				})
			}
		}
	}
}

func benchmarkThreeStopSpan(b *testing.B, fast bool, paint scene.Paint, opaque bool) {
	stops := []scene.Stop{{Color: scene.Color{R: 44, G: 80, B: 151, A: 188}, At: 0}, {Color: scene.Color{R: 170, G: 63, B: 75, A: 225}, At: .55}, {Color: scene.Color{R: 140, G: 105, B: 95, A: 0}, At: 1}}
	if opaque {
		for j := range stops {
			stops[j].Color.A = 255
		}
	}
	gradient := [4]float32{350, 270, 1200, 460}
	if paint == scene.PaintRadial {
		gradient = [4]float32{400, 270, 330, 0}
	}
	op := scene.Op{Paint: paint, Gradient: gradient, Stops: [2]int32{0, 3}}
	p := newPainter(&op, 1, stops)
	const width = 1440
	row := make([]byte, width*4)
	for j := range row {
		row[j] = byte(j % 251)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		py := float32(i%800) + .5
		if fast {
			p.srgbThreeStopSpan(row, 0, width, py)
		} else {
			for x := 0; x < width; x++ {
				legacyGradientBlend(row[x*4:x*4+4], p.at(float32(x)+.5, py), 1)
			}
		}
	}
}

func BenchmarkThreeStopSpanLegacy(b *testing.B) {
	b.Run("opaque-linear", func(b *testing.B) { benchmarkThreeStopSpan(b, false, scene.PaintLinearStops, true) })
	b.Run("transparent-radial", func(b *testing.B) { benchmarkThreeStopSpan(b, false, scene.PaintRadial, false) })
}

func BenchmarkThreeStopSpanOptimized(b *testing.B) {
	b.Run("opaque-linear", func(b *testing.B) { benchmarkThreeStopSpan(b, true, scene.PaintLinearStops, true) })
	b.Run("transparent-radial", func(b *testing.B) { benchmarkThreeStopSpan(b, true, scene.PaintRadial, false) })
}
