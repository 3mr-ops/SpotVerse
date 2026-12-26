package ui

import (
	"slices"

	"github.com/egoist/mygo/internal/scene"
)

// Frosted returns a cached, softly blurred copy of a still bitmap. It preserves
// the aspect ratio and premultiplied colors, using at most 96x96 pixels. It is
// intended for decorations drawn repeatedly, not live canvases or video.
func (b *Bitmap) Frosted() *Bitmap {
	if b == nil || b.img == nil || min(b.w, b.h) < 3 || b.img.Scene != nil || b.img.Surface != nil {
		return b
	}
	if b.frosted != nil {
		return b.frosted
	}
	const limit = 96
	src := b.smaller(float32(max(b.w, b.h)) / limit)
	wasReleased := src.Pix == nil
	pixels := src.Pixels()
	if len(pixels) < 4*src.W*src.H {
		return b
	}
	small := shrinkImage(src, limit)
	w, h := small.W, small.H
	out := slices.Clone(small.Pix)
	if wasReleased {
		src.Pix = nil
	}
	tmp := make([]byte, len(out))
	r := max(1, (min(w, h)+16)/32)
	for range 3 {
		frostedBoxPass(tmp, out, h, w, w*4, 4, r)
		frostedBoxPass(out, tmp, w, h, 4, w*4, r)
	}
	b.frosted = &Bitmap{img: scene.NewImageRGBA(w, h, out), w: w, h: h}
	return b.frosted
}

// Three sliding box passes approximate a Gaussian without coarse sampling.
// Clamp edges and blur all channels, including premultiplied alpha.
func frostedBoxPass(dst, src []byte, lines, count, lineStride, sampleStride, radius int) {
	width := 2*radius + 1
	for line := range lines {
		base := line * lineStride
		var sum [4]int
		for k := -radius; k <= radius; k++ {
			off := base + max(0, min(count-1, k))*sampleStride
			for c := range 4 {
				sum[c] += int(src[off+c])
			}
		}
		for i := range count {
			at := base + i*sampleStride
			left := base + max(0, i-radius)*sampleStride
			right := base + min(count-1, i+radius+1)*sampleStride
			for c := range 4 {
				dst[at+c] = byte((sum[c] + width/2) / width)
				sum[c] += int(src[right+c]) - int(src[left+c])
			}
		}
	}
}

// FrostedEdge returns a bounded, immutable, softly blurred image whose
// outer left (or right) edge has a premultiplied alpha ramp. Two cached
// variants enable moving cover planes to fade without a transformed
// gradient clip, which GPU renderers must rasterize and upload anew.
func (b *Bitmap) FrostedEdge(left bool) *Bitmap {
	if b == nil {
		return nil
	}
	base := b.Frosted()
	if base == nil || base == b || base.img == nil {
		return base
	}
	i := 0
	if !left {
		i = 1
	}
	if b.frostedEdges[i] != nil {
		return b.frostedEdges[i]
	}
	src := base.img.Pixels()
	w, h := base.w, base.h
	if len(src) < w*h*4 {
		return base
	}
	pix := slices.Clone(src)
	for x := 0; x < w; x++ {
		d := x
		if !left {
			d = w - 1 - x
		}
		u := min(1, float64(d)/float64(max(1, w-1))/.72)
		alpha := int(255*u*u*(3-2*u) + .5)
		for y := 0; y < h; y++ {
			j := (y*w + x) * 4
			for k := range 4 {
				pix[j+k] = byte((int(pix[j+k])*alpha + 127) / 255)
			}
		}
	}
	b.frostedEdges[i] = &Bitmap{img: scene.NewImageRGBA(w, h, pix), w: w, h: h}
	return b.frostedEdges[i]
}
