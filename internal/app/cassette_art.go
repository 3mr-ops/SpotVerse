package app

import (
	"bytes"
	_ "embed"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"sync"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
)

//go:embed cassette-vintage-v2.png
var cassettePhoto []byte

//go:embed turntable-deck-v3.png
var turntablePhoto []byte

//go:embed turntable-arm-v3.png
var turntableArmPhoto []byte

var turntableArmBitmap = sync.OnceValue(func() *ui.Bitmap {
	img, err := png.Decode(bytes.NewReader(turntableArmPhoto))
	if err != nil {
		return nil
	}
	return ui.NewBitmap(img)
})

var turntableDeck = sync.OnceValue(func() photoTintAsset {
	img, err := png.Decode(bytes.NewReader(turntablePhoto))
	if err != nil {
		return photoTintAsset{}
	}
	bounds := img.Bounds()
	deck := image.NewNRGBA(bounds)
	draw.Draw(deck, bounds, img, bounds.Min, draw.Src)
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			dx := (float64(x-bounds.Min.X)/float64(bounds.Dx()) - platterX) / 0.395
			dy := (float64(y-bounds.Min.Y)/float64(bounds.Dy()) - platterY) / 0.405
			if dx*dx+dy*dy <= 1 {
				deck.SetNRGBA(x, y, color.NRGBA{})
			}
		}
	}
	return newPhotoTintAsset(deck, photoTintParams{low: .018, high: .13, strength: .62, base: .32, slope: .82, againstGreen: true})
})

func turntableBitmap() *ui.Bitmap { return turntableDeck().original }

const (
	platterX      = 0.425
	platterY      = 0.502
	platterRadius = 0.406
)

// Cut out the disc before applying any UI transform. The deck pixels
// outside the circle stay transparent even in a rotated cached layer.
var turntableRecordBitmap = sync.OnceValue(func() *ui.Bitmap {
	photo, err := png.Decode(bytes.NewReader(turntablePhoto))
	if err != nil {
		return nil
	}
	b := photo.Bounds()
	d := int(math.Round(float64(min(b.Dx(), b.Dy())) * 2 * platterRadius))
	cx := b.Min.X + int(float64(b.Dx())*platterX)
	cy := b.Min.Y + int(float64(b.Dy())*platterY)
	disc := image.NewNRGBA(image.Rect(0, 0, d, d))
	radius := float64(d) / 2
	for y := range d {
		for x := range d {
			coverage := max(0, min(1, radius-math.Hypot(float64(x)+0.5-radius, float64(y)+0.5-radius)+0.5))
			if coverage == 0 {
				continue
			}
			// Normalize the photographed ellipse to a round texture so
			// its silhouette stays fixed while it spins.
			sx := cx + int((float64(x)+0.5-radius)/radius*float64(b.Dx())*0.378)
			sy := cy + int((float64(y)+0.5-radius)/radius*float64(b.Dy())*0.388)
			disc.Set(x, y, photo.At(sx, sy))
			pixel := disc.NRGBAAt(x, y)
			pixel.A = uint8(float64(pixel.A) * coverage)
			disc.SetNRGBA(x, y, pixel)
		}
	}
	return ui.NewBitmap(disc)
})

const cassetteReelPeriod = 3200 * time.Millisecond

type cassetteParts struct {
	shell photoTintAsset
	reels [2]*ui.Bitmap
}

var cassetteReelX = [2]float32{437.0 / 1536, 1106.0 / 1536}

const cassetteReelY = 473.0 / 1024
const cassetteReelDiameter = 186.0 / 1536

var cassetteArtwork = sync.OnceValue(func() cassetteParts {
	img, err := png.Decode(bytes.NewReader(cassettePhoto))
	if err != nil {
		return cassetteParts{}
	}
	b := img.Bounds()
	clean := image.NewNRGBA(b)
	draw.Draw(clean, b, img, b.Min, draw.Src)
	// Replace the central fastener with the adjacent molded-plastic texture.
	cx := b.Min.X + int(float64(b.Dx())*0.50)
	cy := b.Min.Y + int(float64(b.Dy())*0.80)
	radius := int(float64(b.Dx()) * 0.033)
	for y := -radius; y <= radius; y++ {
		for x := -radius; x <= radius; x++ {
			weight := max(0, min(1, (float64(radius)-math.Hypot(float64(x), float64(y)))/5))
			dst := clean.NRGBAAt(cx+x, cy+y)
			src := color.NRGBAModel.Convert(img.At(cx+x+2*radius, cy+y)).(color.NRGBA)
			mix := func(a, b uint8) uint8 { return uint8(float64(a)*(1-weight) + float64(b)*weight) }
			clean.SetNRGBA(cx+x, cy+y, color.NRGBA{R: mix(dst.R, src.R), G: mix(dst.G, src.G), B: mix(dst.B, src.B), A: dst.A})
		}
	}
	var parts cassetteParts
	diameter := int(math.Round(float64(b.Dx()) * cassetteReelDiameter))
	r := float64(diameter) / 2
	for i, x := range cassetteReelX {
		left := b.Min.X + int(math.Round(float64(x)*float64(b.Dx()))) - diameter/2
		top := b.Min.Y + int(math.Round(cassetteReelY*float64(b.Dy()))) - diameter/2
		reel := image.NewNRGBA(image.Rect(0, 0, diameter, diameter))
		for y := range diameter {
			for x := range diameter {
				distance := math.Hypot(float64(x)+0.5-r, float64(y)+0.5-r)
				if distance >= r {
					continue
				}
				pixel := clean.NRGBAAt(left+x, top+y)
				pixel.A = uint8(float64(pixel.A) * min(1, (r-distance)/2))
				reel.SetNRGBA(x, y, pixel)
				// Leave only the fixed outer rim in the shell. The reel has
				// its own opaque hub, so no teeth show through from below.
				clean.SetNRGBA(left+x, top+y, color.NRGBA{R: 32, G: 30, B: 29, A: 255})
			}
		}
		parts.reels[i] = ui.NewBitmap(reel)
	}
	parts.shell = newPhotoTintAsset(clean, photoTintParams{low: .06, high: .20, strength: .75, base: .32, slope: .88})
	return parts
})

// Reuse the uniform map while a cover spins and its tint stays the same.
type coverTintEffect struct {
	shader *shader.Shader
	color  ui.Color
	effect shader.Effect
}

func (t *coverTintEffect) forColor(s *shader.Shader, accent ui.Color) shader.Effect {
	if t.shader != s || t.color != accent {
		t.shader, t.color = s, accent
		rgb := [3]float32{float32(accent.R) / 255, float32(accent.G) / 255, float32(accent.B) / 255}
		t.effect = s.Effect(shader.Options{Uniforms: map[string]any{"Tint": rgb}})
	}
	return t.effect
}

var cassetteShellTint = sync.OnceValue(func() *shader.Shader {
	return shader.MustCompile(`package main
var Tint vec3
func Fragment(_ vec4, pos vec2) vec4 {
	pixel := image0Sample(pos / rectSize() * image0Size())
	warm := smoothstep(0.06, 0.20, pixel.r - pixel.b)
	light := dot(pixel.rgb, vec3(0.25, 0.60, 0.15))
	shell := mix(vec3(light), Tint * (0.32 + light * 0.88), 0.75)
	return vec4(mix(pixel.rgb, shell * pixel.a, warm), pixel.a)
}
`)
})

func (a *app) vintageCassette(c *ui.Context, art *ui.Bitmap, size, opacity float32, animate bool) {
	const photoRatio = 2.0 / 3.0
	width := size * 0.99
	height := width * photoRatio
	ui.Box(c).Fill().Center().Children(func() {
		ui.Box(c.Key("cassette-tape")).
			Size(width, height).Opacity(opacity).
			Direction(ui.LeftToRight).Children(func() {
			parts := cassetteArtwork()
			print := ui.Box(c.Key("cassette-print")).Absolute().Top(0).Left(0).Right(0).Bottom(0)
			cache := ui.Local(print, "cassette-face-raster", func() coverFaceRaster { return coverFaceRaster{} })
			accent := ui.Color{}
			if art != nil {
				accent = a.trackAccent(a.pl.Current(), ui.Hex("#9AA8C8"))
			}
			print.Draw(func(p *ui.Painter, r ui.Rect) {
				if parts.shell.original != nil {
					bmp := cache.bitmap(p, r, art, accent, func(cp *ui.Painter, box ui.Rect) {
						paintCassetteFace(cp, box, parts.shell, art, accent)
					})
					p.ImageRegion(bmp, ui.Rect{}, r, ui.ImageOptions{})
				}
			})
			title, artist, album, duration := "Mix tape", "", "", ""
			if song := a.pl.Current(); song != nil {
				title, artist = song.Name, song.ArtistNames()
				album, duration = song.Album.Name, clock(song.Length())
			}
			ink := ui.Hex("#FFF7E9")
			ui.Column(c).Absolute().Left(width * 0.115).Right(width * 0.115).Top(height * 0.135).Gap(1).Children(func() {
				ui.Text(c, title).FontSize(width * 0.048).FontWeight(800).TextColor(ink).SingleLine()
				if artist != "" {
					ui.Text(c, artist).FontSize(width * 0.034).TextColor(ink.Alpha(0.82)).SingleLine()
				}
			})
			ui.Row(c).Absolute().Left(width * 0.115).Right(width * 0.115).Top(height * 0.608).
				Gap(8).AlignItems(ui.Center).Children(func() {
				ui.Text(c, "A").FontSize(width * 0.036).FontWeight(800).TextColor(ink).Shrink(0)
				ui.Text(c, album).FontSize(width * 0.031).TextColor(ink).SingleLine().Grow(1).MinWidth(0)
				ui.Text(c, duration).FontSize(width * 0.031).FontFeatures("tnum").TextColor(ink).Shrink(0)
			})
			hidden := c.WindowHidden()
			d := width * cassetteReelDiameter
			for i, x := range cassetteReelX {
				reel := parts.reels[i]
				ui.Box(c.Key(i)).Absolute().Left(width*x-d/2).
					Top(height*cassetteReelY-d/2).Size(d, d).PassThrough().AccessHidden(true).Draw(func(p *ui.Painter, r ui.Rect) {
					angle := a.coverSpinAngle(p, cassetteReelPeriod, animate, hidden)
					p.Transform(ui.Rotation(angle), r.X+r.W*.5, r.Y+r.H*.5, func() {
						p.ImageRegion(reel, ui.Rect{}, r, ui.ImageOptions{Tint: white.Alpha(.90)})
					})
				})
			}
		})
	})
}

func paintCassetteFace(p *ui.Painter, r ui.Rect, shell photoTintAsset, art *ui.Bitmap, tint ui.Color) {
	p.Clip(r, r.W*.037, func() {
		if art == nil {
			p.ImageRegion(shell.original, ui.Rect{}, r, ui.ImageOptions{})
		} else {
			paintPhotoTint(p, r, shell, tint, cassetteShellTint)
		}
		label := ui.Rect{X: r.X + r.W*.075, Y: r.Y + r.H*.105, W: r.W * .85, H: r.H * .61}
		window := ui.Rect{X: r.X + r.W*.198, Y: r.Y + r.H*.327, W: r.W * .605, H: r.H * .254}
		var shape ui.Path
		for _, box := range []ui.Rect{label, window} {
			shape.MoveTo(box.X, box.Y).LineTo(box.X+box.W, box.Y).
				LineTo(box.X+box.W, box.Y+box.H).LineTo(box.X, box.Y+box.H).Close()
		}
		shape.FillRule(ui.EvenOdd)
		p.ClipPath(&shape, func() {
			p.Fill(label, ui.Hex("#201D24"), 0)
			if art != nil {
				p.Image(art, label, ui.Cover)
			}
			p.FillGradient(label, ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{
				{Color: ui.RGBA(12, 10, 15, .82), At: 0},
				{Color: ui.RGBA(12, 10, 15, .15), At: .47},
				{Color: ui.RGBA(12, 10, 15, .86), At: 1},
			}}, 0)
		})
		if art == nil {
			return
		}
		window = ui.Rect{X: r.X + r.W*.191, Y: r.Y + r.H*.321, W: r.W * .618, H: r.H * .266}
		p.Clip(window, r.W*.024, func() {
			w, h := art.Size()
			p.ImageRegion(art, ui.Rect{}, coverRect(window, float32(w), float32(h)), ui.ImageOptions{Tint: white.Alpha(.76)})
		})
	})
}
