// Tint photos on the software renderer as two static, composited textures.
// The same color change remains animated; no full-face shader is interpreted
// at each hover, spin, or color transition.
package app

import (
	"image"
	"image/draw"
	"math"
	"sync"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
)

type photoTintParams struct {
	low, high, strength, base, slope float32
	againstGreen                     bool
}

type photoTintLayers struct{ base, mask *ui.Bitmap }

type photoTintAsset struct {
	original *ui.Bitmap
	layers   func() photoTintLayers
}

func newPhotoTintAsset(src image.Image, params photoTintParams) photoTintAsset {
	// Bitmap and lazy CPU layers share the one immutable premultiplied source.
	b := src.Bounds()
	pixels := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(pixels, pixels.Bounds(), src, b.Min, draw.Src)
	return photoTintAsset{
		original: ui.NewBitmap(pixels),
		layers:   sync.OnceValue(func() photoTintLayers { return photoTintLayerPixels(pixels, params) }),
	}
}

// At a source pixel the shader's output is C + tint*T, with alpha A.
// A white tinted layer of opacity T over a base with alpha (A-T)/(1-T)
// and color C/(1-T) produces the same premultiplied color and coverage.
// Calculate the two constant fields once; an animated accent just tints a
// texture. No turntable/cassette imagery or effects are disabled on low-end PCs.
func photoTintLayerPixels(src *image.RGBA, params photoTintParams) photoTintLayers {
	base, mask := image.NewRGBA(src.Bounds()), image.NewRGBA(src.Bounds())
	toByte := func(v float32) uint8 { return uint8(math.Round(float64(max(0, min(1, v)) * 255))) }
	for y := 0; y < src.Bounds().Dy(); y++ {
		for x := 0; x < src.Bounds().Dx(); x++ {
			i := src.PixOffset(x, y)
			a := float32(src.Pix[i+3]) / 255
			if a == 0 {
				continue
			}
			r, g, b := float32(src.Pix[i])/255, float32(src.Pix[i+1])/255, float32(src.Pix[i+2])/255
			d := r - b
			if params.againstGreen {
				d = r - g
			}
			f := clamp01((d - params.low) / (params.high - params.low))
			f = f * f * (3 - 2*f)
			light := r*.25 + g*.60 + b*.15
			t := min(a, params.strength*(params.base+light*params.slope)*a*f)
			t = min(t, .999)
			inv := 1 - t
			ba := (a - t) / inv
			neutral := light * (1 - params.strength) * a * f
			br, bg, bb := (r*(1-f)+neutral)/inv, (g*(1-f)+neutral)/inv, (b*(1-f)+neutral)/inv
			j := base.PixOffset(x, y)
			base.Pix[j], base.Pix[j+1], base.Pix[j+2], base.Pix[j+3] = toByte(min(ba, br)), toByte(min(ba, bg)), toByte(min(ba, bb)), toByte(ba)
			q := toByte(t)
			mask.Pix[j], mask.Pix[j+1], mask.Pix[j+2], mask.Pix[j+3] = q, q, q, q
		}
	}
	return photoTintLayers{ui.NewBitmap(base), ui.NewBitmap(mask)}
}

func photoTintContain(r ui.Rect, asset *ui.Bitmap) ui.Rect {
	if asset == nil || r.W <= 0 || r.H <= 0 {
		return ui.Rect{}
	}
	w, h := asset.Size()
	scale := min(r.W/float32(w), r.H/float32(h))
	cw, ch := float32(w)*scale, float32(h)*scale
	return ui.Rect{X: r.X + (r.W-cw)*.5, Y: r.Y + (r.H-ch)*.5, W: cw, H: ch}
}

func paintPhotoTint(p *ui.Painter, r ui.Rect, asset photoTintAsset, tint ui.Color, effect func() *shader.Shader) {
	if asset.original == nil || r.W <= 0 || r.H <= 0 {
		return
	}
	if p.Accelerated() {
		effect().Draw(p, r, shader.Options{Images: [4]*ui.Bitmap{asset.original}, Uniforms: map[string]any{"Tint": [3]float32{float32(tint.R) / 255, float32(tint.G) / 255, float32(tint.B) / 255}}})
		return
	}
	paintPhotoTintLayers(p, r, asset, tint)
}

func paintPhotoTintLayers(p *ui.Painter, r ui.Rect, asset photoTintAsset, tint ui.Color) {
	if asset.layers == nil || r.W <= 0 || r.H <= 0 {
		return
	}
	layers := asset.layers()
	p.ImageRegion(layers.base, ui.Rect{}, r, ui.ImageOptions{})
	p.ImageRegion(layers.mask, ui.Rect{}, r, ui.ImageOptions{Tint: ui.RGB(tint.R, tint.G, tint.B)})
}

// Retain the exact preexisting cached-layer shader on hardware GPUs.
// The software renderer can skip the expensive effect after the input
// layer was painted and draw the immutable tint textures instead.
type turntablePhotoEffect struct {
	gpu   shader.Effect
	asset photoTintAsset
	tint  ui.Color
}

func (e turntablePhotoEffect) EffectMargin() ui.Point { return e.gpu.EffectMargin() }
func (e turntablePhotoEffect) PaintEffect(p *ui.Painter, box ui.Rect, content *ui.Bitmap, inset ui.Point) {
	if p.Accelerated() {
		e.gpu.PaintEffect(p, box, content, inset)
		return
	}
	paintPhotoTintLayers(p, photoTintContain(box, e.asset.original), e.asset, e.tint)
}
