// Software cover hover should be a texture draw rather than per-pixel shader
// interpretation. The GPU path remains the original analytic glare.
package app

import (
	"image"
	"math"
	"sync"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
)

const coverGlareSide = 256

// The shader's spread is separable, with Core=.16*width, Sigma=.225*width.
// Precompute the normalized profile once so changing the pointer or cover size
// never evaluates an exponential in each of the visible pixels.
func glareSpread(x float64) float64 {
	const core, sigma = .16, .225
	k := 1 / (math.Sqrt2 * sigma)
	erf := func(x float64) float64 {
		x2 := x * x
		y := math.Sqrt(max(0, 1-math.Exp(-x2*(1.2732395+.147*x2)/(1+.147*x2))))
		return math.Copysign(y, x)
	}
	return .5 * (erf((x+core)*k) - erf((x-core)*k))
}

var coverGlarePeak = glareSpread(0) * glareSpread(0)

var coverGlareBitmap = sync.OnceValue(func() *ui.Bitmap {
	img := image.NewRGBA(image.Rect(0, 0, coverGlareSide, coverGlareSide))
	var profile [coverGlareSide]float64
	for i := range profile {
		x := (2*(float64(i)+.5))/coverGlareSide - 1
		profile[i] = glareSpread(x)
	}
	for y, sy := range profile {
		for x, sx := range profile {
			b := uint8(math.Round(255 * min(1, max(0, sx*sy/coverGlarePeak))))
			i := y*img.Stride + 4*x
			img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = b, b, b, b
		}
	}
	return ui.NewBitmap(img)
})

func shaderCoverGlare(p *ui.Painter, r ui.Rect, gx, gy, shine float32) {
	glareShader().Draw(p, r, shader.Options{Radius: 16, Uniforms: map[string]any{
		"Center": [2]float32{gx, gy}, "Core": r.W * .16, "Sigma": r.W * .225, "Alpha": .26 * shine,
	}})
}

func paintCoverGlare(p *ui.Painter, r ui.Rect, gx, gy, shine float32) {
	if shine <= .01 || r.W <= 0 || r.H <= 0 {
		return
	}
	if p.Accelerated() {
		shaderCoverGlare(p, r, gx, gy, shine)
		return
	}
	d := r.W * 2
	sprite := ui.Rect{X: r.X + gx - r.W, Y: r.Y + gy - r.W, W: d, H: d}
	// Only draw the pixel area inside the album face, without recalculating
	// the soft profile when the cover tilts or moves.
	x, y := max(r.X, sprite.X), max(r.Y, sprite.Y)
	w, h := min(r.X+r.W, sprite.X+d)-x, min(r.Y+r.H, sprite.Y+d)-y
	if w <= 0 || h <= 0 {
		return
	}
	dst := ui.Rect{X: x, Y: y, W: w, H: h}
	f := float32(coverGlareSide) / d
	src := ui.Rect{X: (x - sprite.X) * f, Y: (y - sprite.Y) * f, W: w * f, H: h * f}
	p.Clip(r, 16, func() {
		p.ImageRegion(coverGlareBitmap(), src, dst, ui.ImageOptions{Tint: white.Alpha(.26 * shine * float32(coverGlarePeak))})
	})
}
