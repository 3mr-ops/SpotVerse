package ui

import (
	"bytes"
	"fmt"
	"testing"
	"time"
)

func TestAnimatedInlineSpansMatchesStaticPaint(t *testing.T) {
	for _, words := range [][]string{{"One quiet ", "silver sky ", "glows"}, {"مرحبا ", "بالعالم ", "اليوم"}, {"مرحبا ", "silver sky ", "اليوم"}} {
		for _, width := range []float32{210, 470} {
			for _, scale := range []float32{1, 1.055, 1.11} {
				t.Run(fmt.Sprintf("%s/%.0f/%.3f", words[0], width, scale), func(t *testing.T) {
					draw := func(dynamic bool) func(*Context) {
						return func(c *Context) {
							c.Root().Background(Hex("#14161a"))
							row := RichText(c).Width(width).FontSize(40).FontWeight(800).LineHeight(1.25).LetterSpacing(-.4).TextColor(RGB(255, 255, 255)).Direction(LeftToRight)
							if words[0] == "مرحبا " {
								row.Direction(RightToLeft)
							}
							row.Children(func() {
								for i, w := range words {
									child := Text(c.Key(i), w)
									if dynamic {
										continue
									}
									col := RGB(255, 255, 255).Alpha(.48)
									if i == 1 {
										col = RGB(255, 255, 255).Alpha(.9)
										if scale != 1 {
											child.Scale(scale, scale).TextShadow(0, 0, 12, RGB(255, 255, 255).Alpha(.4))
										}
									}
									child.TextColor(col)
								}
							})
							if dynamic {
								row.AnimatedInlineSpans(func(p *Painter, f []InlineSpanFrame) {
									for i := range f {
										f[i].Color = RGB(255, 255, 255).Alpha(.48)
										if i == 1 {
											f[i].Color = RGB(255, 255, 255).Alpha(.9)
											f[i].Scale = scale
											if scale != 1 {
												f[i].Shadow = NewTextShadow(0, 0, 12, RGB(255, 255, 255).Alpha(.4))
											}
										}
									}
								})
							}
						}
					}
					a, b := NewTester(draw(false), 520, 240), NewTester(draw(true), 520, 240)
					if !bytes.Equal(a.Image().Pix, b.Image().Pix) {
						n := 0
						ap, bp := a.Image().Pix, b.Image().Pix
						for j := range ap {
							if ap[j] != bp[j] {
								n++
							}
						}
						t.Fatalf("dynamic changed %d pixel bytes", n)
					}
				})
			}
		}
	}
}

func TestAnimatedInlineSpansPaintOnly(t *testing.T) {
	for _, hz := range []float32{90, 120, 180} {
		t.Run(fmt.Sprint(hz), func(t *testing.T) {
			n, paints := 0, 0
			bright := float32(.2)
			v := NewTesterWith(func(c *Context) {
				n++
				c.Root().Background(Hex("#14161a"))
				r := RichText(c).FontSize(36)
				r.Children(func() { Text(c, "test "); Text(c, "word") })
				r.AnimatedInlineSpans(func(p *Painter, f []InlineSpanFrame) {
					paints++
					for i := range f {
						f[i].Color = RGB(255, 255, 255).Alpha(bright)
					}
					p.AnimationFrameRate(90)
				})
			}, 360, 100, TesterOptions{RefreshHz: hz})
			before, beforePaints := n, paints
			pix := bytes.Clone(v.Image().Pix)
			for i := 1; i <= int(hz); i++ {
				bright = .2 + .7*float32(i)/hz
				v.Advance(time.Second / time.Duration(hz))
			}
			target := int(hz)
			if hz == 180 {
				target = 90
			}
			got := paints - beforePaints
			if n != before || bytes.Equal(pix, v.Image().Pix) || got < target-1 || got > target+1 {
				t.Fatalf("want %d paint-only updates; got %d paints %d builds", target, got, n-before)
			}
		})
	}
}

// Verify updated retained geometry, not only the first paint. The comparison
// includes a parent transform and fade and wrapped mixed-script words.
func TestAnimatedInlineSpansMovingMatchesStatic(t *testing.T) {
	phase := float32(0)
	makeView := func(dynamic bool) func(*Context) {
		return func(c *Context) {
			c.Root().Background(Hex("#14161a"))
			Column(c).Width(260).Scale(.94, .94).Opacity(.78).Children(func() {
				row := RichText(c).Width(240).FontSize(40).FontWeight(800).LineHeight(1.25).LetterSpacing(-.4).Direction(RightToLeft).TextColor(RGB(255, 255, 255))
				styles := func(i int) InlineSpanFrame {
					f := InlineSpanFrame{Color: RGB(255, 255, 255).Alpha(.48)}
					if i == 1 {
						f.Color = RGB(255, 255, 255).Alpha(.48 + .52*phase)
						f.Scale = 1 + .11*phase
						if phase > 0 {
							f.Shadow = NewTextShadow(0, 0, 12, RGB(255, 255, 255).Alpha(.55*phase))
						}
					}
					return f
				}
				row.Children(func() {
					for i, w := range []string{"مرحبا ", "quiet sky ", "اليوم"} {
						e := Text(c.Key(i), w)
						if !dynamic {
							f := styles(i)
							e.TextColor(f.Color)
							if i == 1 && phase > 0 {
								e.Scale(f.Scale, f.Scale).TextShadow(0, 0, 12, RGB(255, 255, 255).Alpha(.55*phase))
							}
						}
					}
				})
				if dynamic {
					row.AnimatedInlineSpans(func(p *Painter, f []InlineSpanFrame) {
						for i := range f {
							f[i] = styles(i)
						}
						p.AnimationFrameRate(90)
					})
				}
			})
		}
	}
	a, b := NewTester(makeView(false), 360, 240), NewTesterWith(makeView(true), 360, 240, TesterOptions{RefreshHz: 180})
	for _, v := range []float32{.25, .6, 1, .3, 0} {
		phase = v
		a.Frame()
		b.Advance(25 * time.Millisecond)
		// Composing a parent transform and recovering the parent's inverse
		// in static inline paint can round a few edge samples differently.
		ap, bp := a.Image().Pix, b.Image().Pix
		changed, maxDelta := 0, 0
		for i := range ap {
			d := max(int(ap[i])-int(bp[i]), int(bp[i])-int(ap[i]))
			if d > 0 {
				changed++
				maxDelta = max(maxDelta, d)
			}
		}
		if changed > max(4, len(ap)/10000) || maxDelta > 1 {
			t.Fatalf("retained phase %.2f: %d bytes disagree, maximum delta %d", v, changed, maxDelta)
		}
	}
}

func TestAnimatedInlineSpansReusesGlyphRanges(t *testing.T) {
	phase := float32(.2)
	v := NewTesterWith(func(c *Context) {
		c.Root().Background(Hex("#14161a"))
		Column(c).Children(func() {
			Text(c, "Constant label").FontSize(28)
			r := RichText(c).FontSize(36)
			r.Children(func() { Text(c, "test "); Text(c, "word") })
			r.AnimatedInlineSpans(func(p *Painter, f []InlineSpanFrame) {
				for i := range f {
					f[i].Color = RGB(255, 255, 255).Alpha(phase)
					f[i].Shadow = NewTextShadow(0, 0, 9, RGB(255, 255, 255).Alpha(phase*.5))
				}
				p.AnimationFrameRate(90)
			})
			Text(c, "Another constant label").FontSize(28)
		})
	}, 360, 180, TesterOptions{RefreshHz: 180})
	initial := len(v.rt.scene.Glyphs)
	partBefore := v.rt.partPaints
	for i := 1; i <= 180; i++ {
		phase = .2 + .6*float32(i)/180
		v.Advance(time.Second / 180)
		if got := len(v.rt.scene.Glyphs); got > initial+16 {
			t.Fatalf("retained glyphs grew from %d to %d", initial, got)
		}
	}
	if v.rt.partPaints-partBefore < 85 {
		t.Fatalf("only %d partial repaints", v.rt.partPaints-partBefore)
	}
}
