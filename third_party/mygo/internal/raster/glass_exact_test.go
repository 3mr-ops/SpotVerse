package raster

import (
	"image"
	"math/rand"
	"testing"

	"github.com/egoist/mygo/internal/scene"
)

func TestBackdropUnitAverageMatchesLegacy(t *testing.T) {
	// Every source byte and all four channels, with a nonzero-area offset.
	dst := NewImage(272, 8)
	for y := 0; y < dst.H; y++ {
		for x := 0; x < dst.W; x++ {
			p := dst.Pix[y*dst.Stride+4*x:][:4]
			for i := range p {
				p[i] = byte(x + y + i*17)
			}
		}
	}
	area := image.Rect(7, 3, 263, 7)
	b := scene.Backdrop{Area: area, Down: 1}
	var bd backdrop
	bd.read(dst, b)
	for y := 0; y < bd.img.H; y++ {
		for x := 0; x < bd.img.W; x++ {
			p := dst.Pix[(area.Min.Y+y)*dst.Stride+4*(area.Min.X+x):][:4]
			got := bd.img.Pix[4*(y*bd.img.W+x):][:4]
			want := [4]float32{texel(float32(p[2]) / 255), texel(float32(p[1]) / 255), texel(float32(p[0]) / 255), texel(float32(p[3]) / 255)}
			for i := range want {
				if got[i] != want[i] {
					t.Fatalf("(%d,%d) channel %d: %g != %g", x, y, i, got[i], want[i])
				}
			}
		}
	}
}

func TestSquareEffectSolidSpanCoversExactly(t *testing.T) {
	rng := rand.New(rand.NewSource(667))
	for i := 0; i < 1000; i++ {
		rect := scene.Rect{X: rng.Float32()*50 - 10, Y: rng.Float32()*50 - 10, W: .1 + rng.Float32()*100, H: .1 + rng.Float32()*100}
		shape := newShape(rect, [4]float32{})
		for y := 0; y < 140; y++ {
			lo, hi := solidSpan(&shape, float32(y), float32(y+1))
			for x := max(lo, 0); x < min(hi, 140); x++ {
				if got := coverage(&shape, float32(x)+.5, float32(y)+.5); got != 1 {
					t.Fatalf("case %d pixel (%d,%d), coverage %g", i, x, y, got)
				}
			}
		}
	}
}
