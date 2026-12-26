package ui

import (
	"testing"
	"time"
)

// Scale a logical span's retained geometry with no text reshaping or glyph
// accumulation; mixed-direction visual positions stay in the same paragraph.
func TestTextLayoutRepaintScaledRetained(t *testing.T) {
	for _, dir := range []Direction{LeftToRight, RightToLeft} {
		scale := float32(1.02)
		layout := ShapeRichTextWith([]Span{{Text: "نور "}, {Text: "orbit"}}, Font{Size: 32, Weight: 700}, TextShape{Width: 280, Align: Center, Direction: dir})
		beforeW, beforeH := layout.Size()
		builds := 0
		tt := NewTesterWith(func(c *Context) {
			builds++
			c.Root().Background(Hex("#151920"))
			Box(c).Width(280).Height(100).Draw(func(p *Painter, r Rect) {
				p.TextLayoutRepaintScaled(layout, r.X, r.Y, RGB(255, 255, 255), func(i int) (Color, TextShadow, Point, float32) {
					if i == 0 {
						return RGB(255, 255, 255), NewTextShadow(0, 0, 7, RGB(255, 255, 255).Alpha(.4)), Point{}, scale
					}
					return RGB(180, 180, 180), TextShadow{}, Point{}, 1
				})
				p.AnimationFrameRate(90)
			})
		}, 300, 120, TesterOptions{RefreshHz: 180})
		initial := len(tt.rt.scene.Glyphs)
		first := builds
		for i := range 180 {
			scale = 1 + .075*float32(i+1)/180
			tt.Advance(time.Second / 180)
			if got := len(tt.rt.scene.Glyphs); got > initial+16 {
				t.Fatalf("glyph range grew: %d -> %d", initial, got)
			}
		}
		if builds != first {
			t.Fatalf("semantic builds %d -> %d", first, builds)
		}
		scaled, plain := 0, 0
		for _, g := range tt.rt.scene.Glyphs {
			if g.Transform.Set && g.Transform.A > 1.06 {
				scaled++
			} else if !g.Transform.Set {
				plain++
			}
		}
		if scaled == 0 || plain == 0 {
			t.Fatalf("expected independently scaled and unscaled glyphs: %d/%d", scaled, plain)
		}
		if w, h := layout.Size(); w != beforeW || h != beforeH {
			t.Fatal("glyph scaling changed layout bounds")
		}
	}
}
