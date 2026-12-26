package app

import (
	"image"
	"image/color"
	"sync"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
)

func imageDelta(a, b *image.RGBA) (maxDelta int, average float64) {
	for i, v := range a.Pix {
		d := int(v) - int(b.Pix[i])
		if d < 0 {
			d = -d
		}
		maxDelta = max(maxDelta, d)
		average += float64(d)
	}
	return maxDelta, average / float64(len(a.Pix))
}

// Compare software fallback against the original analytic shader at equal
// dimensions and representative hover points. A small texture quantization
// difference is acceptable; wrong corner clipping or lost glare is not.
func TestSoftwareCoverGlareTextureMatchesShader(t *testing.T) {
	const side = 112
	for _, tc := range []struct{ x, y, shine float32 }{{56, 56, 1}, {5, 12, .85}, {102, 96, .5}} {
		render := func(reference bool) *image.RGBA {
			return ui.Render(func(c *ui.Context) {
				ui.Box(c).Fill().Background(ui.Hex("#303840")).Draw(func(p *ui.Painter, r ui.Rect) {
					if reference {
						shaderCoverGlare(p, r, tc.x, tc.y, tc.shine)
					} else {
						paintCoverGlare(p, r, tc.x, tc.y, tc.shine)
					}
				})
			}, side, side, 1)
		}
		full, texture := render(true), render(false)
		worst, avg := imageDelta(full, texture)
		if worst > 4 || avg > 0.65 {
			t.Errorf("hover at (%v,%v): fallback pixel delta max=%d mean=%f", tc.x, tc.y, worst, avg)
		}
		t.Logf("hover at (%v,%v): max channel delta %d, mean %.3f", tc.x, tc.y, worst, avg)
	}
}

func TestSoftwarePhotoTintLayersMatchShader(t *testing.T) {
	const side = 64
	source := image.NewRGBA(image.Rect(0, 0, side, side))
	// Include transparent and translucent edges, strong warm highlights,
	// neutral dark grooves, and opaque colors like the deck photographs.
	for y := 0; y < side; y++ {
		for x := 0; x < side; x++ {
			a := uint8(255)
			if x < 12 {
				a = uint8(x * 255 / 12)
			}
			n := color.NRGBA{R: uint8(x * 255 / (side - 1)), G: uint8(y * 255 / (side - 1)), B: uint8((x + y) * 255 / (2*side - 2)), A: a}
			source.Set(x, y, n)
		}
	}
	for _, tc := range []struct {
		name   string
		params photoTintParams
		effect func() *shader.Shader
	}{
		{"turntable", photoTintParams{low: .018, high: .13, strength: .62, base: .32, slope: .82, againstGreen: true}, turntableTintReference},
		{"cassette", photoTintParams{low: .06, high: .20, strength: .75, base: .32, slope: .88}, cassetteShellTint},
	} {
		t.Run(tc.name, func(t *testing.T) {
			asset := newPhotoTintAsset(source, tc.params)
			for _, tint := range []ui.Color{ui.Hex("#dde2a8"), ui.Hex("#563e99"), ui.Hex("#c37c4a")} {
				render := func(reference bool) *image.RGBA {
					return ui.Render(func(c *ui.Context) {
						ui.Box(c).Fill().Background(ui.Hex("#24324b")).Draw(func(p *ui.Painter, r ui.Rect) {
							if reference {
								tc.effect().Draw(p, r, shader.Options{Images: [4]*ui.Bitmap{asset.original}, Uniforms: map[string]any{"Tint": [3]float32{float32(tint.R) / 255, float32(tint.G) / 255, float32(tint.B) / 255}}})
							} else {
								paintPhotoTint(p, r, asset, tint, tc.effect)
							}
						})
					}, side, side, 1)
				}
				worst, avg := imageDelta(render(true), render(false))
				// The shader can make a very warm highlight slightly
				// brighter than an 8-bit premultiplied component can
				// represent in the base texture. Bound those isolated
				// highlights as well as mean error over the entire image.
				if worst > 8 || avg > .25 {
					t.Errorf("tint %v: software delta max=%d mean=%f", tint, worst, avg)
				}
				t.Logf("tint %v: max channel delta %d, mean %.3f", tint, worst, avg)
			}
			if one, two := asset.layers(), asset.layers(); one.base != two.base || one.mask != two.mask {
				t.Fatal("tint layers reallocated instead of reusing immutable photos")
			}
		})
	}
}

// The hardware turntable uses its original layer shader. This fragment is
// the same color formula sampled from an ordinary bitmap, so the software
// comparison can isolate the tint from the containing layer and transforms.
var turntableTintReference = sync.OnceValue(func() *shader.Shader {
	return shader.MustCompile(`package main
var Tint vec3
func Fragment(_ vec4,pos vec2) vec4 {
	pixel:=image0Sample(pos/rectSize()*image0Size())
	pink:=smoothstep(0.018,0.13,pixel.r-pixel.g)
	light:=dot(pixel.rgb,vec3(0.25,0.60,0.15))
	metal:=mix(vec3(light),Tint*(0.32+light*0.82),0.62)
	return vec4(mix(pixel.rgb,metal*pixel.a,pink),pixel.a)
}
`)
})
