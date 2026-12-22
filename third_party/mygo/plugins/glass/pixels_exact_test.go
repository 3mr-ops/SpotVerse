package glass

import (
	"bytes"
	"image"
	"math"
	"math/rand"
	"slices"
	"testing"

	"github.com/egoist/mygo/internal/raster"
	"github.com/egoist/mygo/internal/scene"
)

// legacyGlassColor and legacyGlassSample are the original CPU operations,
// retained as independent references to prove output identity.
func legacyGlassColor(px *pixels, x, y float32, b *scene.BackdropImage) [4]float32 {
	m := &px.m
	t := max(-scene.SDRoundRect(px.rect, px.radii, x, y), 0)
	var nx, ny float32
	if t < m.bezel || t < 3*m.rimWidth {
		nx, ny = normal(x, y, px.rect, px.radii)
	}
	sx, sy := x, y
	if t < m.bezel {
		d := m.refraction * lens(t, m.bezel)
		sx, sy = x-nx*d, y-ny*d
	}
	c := px.tone(legacyGlassSample(b, sx, sy))
	for i := range c {
		c[i] += (m.tint[i] - c[i]) * m.tint[3]
	}
	if m.rim > 0 && t < 3*m.rimWidth {
		q := t / m.rimWidth
		a := m.rim * float32(math.Exp(float64(-q*q)))
		l := abs(nx*px.lx + ny*px.ly)
		for i := range c {
			c[i] += (l - c[i]) * a
		}
	}
	return [4]float32{c[0], c[1], c[2], 1}
}
func legacyGlassSample(b *scene.BackdropImage, x, y float32) [3]float32 {
	x, y = b.Transform.Point(x, y)
	k := float32(b.Down)
	u := (x-float32(b.Area.Min.X))/k - .5
	v := (y-float32(b.Area.Min.Y))/k - .5
	fu, fv := float32(math.Floor(float64(u))), float32(math.Floor(float64(v)))
	tx, ty := u-fu, v-fv
	x0, y0 := min(max(int(fu), 0), b.W-1), min(max(int(fv), 0), b.H-1)
	x1, y1 := min(max(int(fu)+1, 0), b.W-1), min(max(int(fv)+1, 0), b.H-1)
	p00, p10 := b.Pix[4*(y0*b.W+x0):][:3], b.Pix[4*(y0*b.W+x1):][:3]
	p01, p11 := b.Pix[4*(y1*b.W+x0):][:3], b.Pix[4*(y1*b.W+x1):][:3]
	var c [3]float32
	for i := range c {
		top := p00[i]*(1-tx) + p10[i]*tx
		bot := p01[i]*(1-tx) + p11[i]*tx
		c[i] = top*(1-ty) + bot*ty
	}
	return c
}

func TestGlassColorExactlyMatchesLegacy(t *testing.T) {
	rng := rand.New(rand.NewSource(441))
	for trial := 0; trial < 200; trial++ {
		rect := scene.Rect{X: rng.Float32()*50 - 30, Y: rng.Float32()*50 - 30, W: 80 + rng.Float32()*170, H: 50 + rng.Float32()*130}
		radii := [4]float32{rng.Float32() * 16, rng.Float32() * 12, rng.Float32() * 17, rng.Float32() * 19}
		if trial%3 == 0 {
			radii = [4]float32{}
		}
		m := paneMaterial(min(rect.W, rect.H), 1, 0, trial%2 == 0, trial%4 == 0)
		m.tint = [4]float32{.22, .35, .74, .39}
		if trial%5 == 0 {
			m = m.withStrength(.6, 1)
		}
		if trial%7 == 0 {
			m.bezel, m.refraction, m.rim = 0, 0, 0
		}
		op := scene.EffectOp{Effect: Effect, Params: m.params()}
		var px pixels
		px.Begin(&op, rect, radii)
		area := image.Rect(-4, -6, 257, 213)
		down := []int{1, 1, 2, 4, 8}[trial%5]
		b := scene.BackdropImage{Backdrop: scene.Backdrop{Area: area, Down: down}}
		b.W, b.H = b.Size()
		b.Pix = make([]float32, 4*b.W*b.H)
		for i := range b.Pix {
			b.Pix[i] = float32(rng.Intn(256)) / 255
		}
		if trial%7 == 0 {
			b.Transform = scene.Translation(3.75, -1.25)
		}
		for i := 0; i < 1000; i++ {
			x, y := rect.X+rng.Float32()*rect.W, rect.Y+rng.Float32()*rect.H
			if i%2 == 0 {
				x, y = float32(math.Floor(float64(x)))+.5, float32(math.Floor(float64(y)))+.5
			}
			if i%4 == 0 {
				x, y = rect.X+rect.W/2, rect.Y+rect.H/2
			}
			got, want := px.Color(x, y, &b), legacyGlassColor(&px, x, y, &b)
			if got != want {
				t.Fatalf("trial %d pixel (%g,%g): got %v want %v", trial, x, y, got, want)
			}
		}
	}
}

type legacyGlassPixels struct{ pixels }

func (p *legacyGlassPixels) Color(x, y float32, b *scene.BackdropImage) [4]float32 {
	return legacyGlassColor(&p.pixels, x, y, b)
}

func wideClearGlassScene() *scene.Scene {
	s := &scene.Scene{Width: 1200, Height: 800, Clear: scene.Color{R: 33, G: 43, B: 59, A: 255}}
	for i := 0; i < 16; i++ {
		x := float32(i * 80)
		s.Ops = append(s.Ops, scene.Op{Kind: scene.OpFill, Rect: scene.Rect{X: x, W: 40, H: 800}, Color: scene.Color{R: byte(20 + i*13), G: byte(7 + i*14), B: byte(240 - i*11), A: 255}})
	}
	pane := paneMaterial(580, 1, 0, true, true)
	pane.tint = [4]float32{.1, .12, .19, .39}
	paneOp(s, scene.Rect{X: 39.25, Y: 31.75, W: 1120.25, H: 707.5}, r4(12), pane, 0)
	pane = paneMaterial(80, 1, 0, false, true)
	paneOp(s, scene.Rect{X: 60, Y: 652, W: 1080, H: 75}, r4(0), pane, 0)
	return s
}

func TestGlassSceneMatchesLegacyExact(t *testing.T) {
	legacy := *Effect
	legacy.Pixels = func() scene.EffectPixels { return &legacyGlassPixels{} }
	for _, makeScene := range []func() *scene.Scene{testScene, wideClearGlassScene} {
		s := makeScene()
		want := *s
		want.Effects = append([]scene.EffectOp(nil), s.Effects...)
		for i := range want.Effects {
			want.Effects[i].Effect = &legacy
		}
		var a, b raster.Renderer
		defer a.Release()
		defer b.Release()
		for i := 0; i < 3; i++ {
			// Change the underlying art, keeping glass and all material parameters.
			color := scene.Color{R: byte(80 + i*11), G: byte(110 + i*8), B: 230, A: 255}
			s.Ops[0].Color = color
			want.Ops = s.Ops
			d1, d2 := a.Render(s), b.Render(&want)
			if !slices.Equal(d1, d2) {
				t.Fatalf("damage %v != %v", d1, d2)
			}
			if !bytes.Equal(a.Image.Pix, b.Image.Pix) {
				for j := range a.Image.Pix {
					if a.Image.Pix[j] != b.Image.Pix[j] {
						t.Fatalf("frame %d byte %d: %d != %d", i, j, a.Image.Pix[j], b.Image.Pix[j])
					}
				}
				t.Fatal("pixel lengths differ")
			}
		}
	}
}

func BenchmarkGlassWideClear(b *testing.B) {
	s := wideClearGlassScene()
	img := raster.NewImage(s.Width, s.Height)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		raster.Render(img, s)
	}
}
