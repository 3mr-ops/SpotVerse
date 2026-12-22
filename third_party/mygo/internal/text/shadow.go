package text

import "math"

// blurBitmap returns the coverage of b blurred by a Gaussian of standard
// deviation sigma pixels, as a mask reaching three of them past b on each
// side: a glyph's shadow. Color glyphs blur their alpha, subpixel ones
// their most covered channel; a sigma of 0 leaves the coverage sharp.
func blurBitmap(b bitmap, sigma float32) bitmap {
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
		// The padded rows and columns are zero, so ignore taps outside the
		// source rectangle. Each pixel still accumulates the same nonzero
		// taps in ascending kernel order, with the original float32 arithmetic.
		for y := pad; y < pad+b.h; y++ {
			src, dst := cov[y*w:(y+1)*w], tmp[y*w:(y+1)*w]
			for x := range w {
				lo, hi := max(pad, x-pad), min(pad+b.w, x+pad+1)
				var v float32
				for j, c := range src[lo:hi] {
					v += c * kernel[lo+j-x+pad]
				}
				dst[x] = v
			}
		}
		// Convolve vertically by traversing complete, contiguous source rows
		// instead of walking strided columns. Per-pixel tap order stays the
		// same, so the resulting coverage, including rounding, is unchanged.
		clear(cov)
		for y := range h {
			dst := cov[y*w : (y+1)*w]
			lo, hi := max(pad, y-pad), min(pad+b.h, y+pad+1)
			for j := lo; j < hi; j++ {
				kv := kernel[j-y+pad]
				src := tmp[j*w : (j+1)*w]
				for x, c := range src {
					dst[x] += c * kv
				}
			}
		}
	}
	pix := make([]byte, w*h)
	for i, c := range cov {
		pix[i] = uint8(min(max(c, 0), 1)*255 + 0.5)
	}
	return bitmap{left: b.left - pad, top: b.top - pad, w: w, h: h, pix: pix}
}
