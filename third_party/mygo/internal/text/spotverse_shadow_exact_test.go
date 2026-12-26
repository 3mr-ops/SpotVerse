package text

import (
	"bytes"
	"math"
	"math/rand"
	"testing"
)

// Reference scalar algorithm before optimization.
func shadowLegacyBitmap(b bitmap, sigma float32) bitmap {
	pad := 0
	if sigma > 0 {
		pad = int(math.Ceil(float64(3*sigma))) + 1
	}
	w, h := b.w+2*pad, b.h+2*pad
	cov := make([]float32, w*h)
	for y := range b.h {
		for x := range b.w {
			i := y*b.w + x
			var c byte
			switch {
			case b.color:
				c = b.pix[4*i+3]
			case b.subpixel:
				p := b.pix[4*i:]
				c = max(p[0], p[1], p[2])
			default:
				c = b.pix[i]
			}
			cov[(y+pad)*w+x+pad] = float32(c) / 255
		}
	}
	if pad > 0 {
		// The kernel, normalized, and the blur in rows, then in columns.
		kernel := make([]float32, 2*pad+1)
		var sum float32
		for i := range kernel {
			d := float64(i - pad)
			kernel[i] = float32(math.Exp(-d * d / (2 * float64(sigma) * float64(sigma))))
			sum += kernel[i]
		}
		for i := range kernel {
			kernel[i] /= sum
		}
		tmp := make([]float32, w*h)
		blur := func(dst, src []float32, n, step, lines, across int) {
			for l := range lines {
				for i := range n {
					var v float32
					for k, kv := range kernel {
						if j := i + k - pad; j >= 0 && j < n {
							v += src[l*across+j*step] * kv
						}
					}
					dst[l*across+i*step] = v
				}
			}
		}
		blur(tmp, cov, w, 1, h, w) // rows
		blur(cov, tmp, h, w, w, 1) // columns
	}
	pix := make([]byte, w*h)
	for i, c := range cov {
		pix[i] = uint8(min(max(c, 0), 1)*255 + 0.5)
	}
	return bitmap{left: b.left - pad, top: b.top - pad, w: w, h: h, pix: pix}
}

// Reference implementation is the scalar algorithm before the optimization.
func shadowFixture(w, h, kind int, r *rand.Rand) bitmap {
	b := bitmap{left: -3, top: 5, w: w, h: h, color: kind == 1, subpixel: kind == 2}
	channels := 1
	if kind != 0 {
		channels = 4
	}
	b.pix = make([]byte, w*h*channels)
	_, _ = r.Read(b.pix)
	return b
}

func TestSpotVerseShadowExact(t *testing.T) {
	r := rand.New(rand.NewSource(20261222))
	n := 0
	check := func(b bitmap, sigma float32) {
		want, got := shadowLegacyBitmap(b, sigma), blurBitmap(b, sigma)
		if want.left != got.left || want.top != got.top || want.w != got.w || want.h != got.h || want.color != got.color || want.subpixel != got.subpixel || !bytes.Equal(want.pix, got.pix) {
			t.Fatalf("pixels differ: %dx%d color=%t subpixel=%t sigma=%g", b.w, b.h, b.color, b.subpixel, sigma)
		}
		n++
	}
	for _, dims := range [][2]int{{0, 0}, {1, 1}, {1, 9}, {7, 1}, {3, 5}, {12, 31}, {22, 38}, {48, 62}} {
		for kind := 0; kind < 3; kind++ {
			b := shadowFixture(dims[0], dims[1], kind, r)
			for i := 0; i <= 192; i++ {
				// Same discretization as ShadowGlyph, including full
				// focused-lyric range at both 1x and 2x.
				check(b, float32(i)/16)
			}
		}
	}
	for _, sigma := range []float32{0.011, 0.07, 0.125, 2.51, 5.91, 16, 32, 64} {
		for kind := 0; kind < 3; kind++ {
			check(shadowFixture(2, 3, kind, r), sigma)
		}
	}
	t.Logf("%d exact bitmap comparisons", n)
}

var shadowBenchSink bitmap

func BenchmarkSpotVerseShadowABBA(b *testing.B) {
	for _, fixture := range []struct {
		name  string
		w, h  int
		sigma float32
	}{{"lyric22x38-sigma3", 22, 38, 3}, {"lyric48x62-sigma6", 48, 62, 6}} {
		b.Run(fixture.name, func(b *testing.B) {
			src := shadowFixture(fixture.w, fixture.h, 0, rand.New(rand.NewSource(20261222)))
			for _, lane := range []struct {
				name string
				fn   func(bitmap, float32) bitmap
			}{{"A-legacy", shadowLegacyBitmap}, {"B-optimized", blurBitmap}, {"B-optimized-repeat", blurBitmap}, {"A-legacy-repeat", shadowLegacyBitmap}} {
				b.Run(lane.name, func(b *testing.B) {
					b.ReportAllocs()
					for i := 0; i < b.N; i++ {
						shadowBenchSink = lane.fn(src, fixture.sigma)
					}
				})
			}
		})
	}
}
