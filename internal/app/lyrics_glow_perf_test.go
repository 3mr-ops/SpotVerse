package app

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// Synthetic text-only fixture: isolate the lyric glow's mask churn while the
// word scale and alpha follow identical smooth attack/release envelopes.
func BenchmarkFocusedLyricGlowMasks(b *testing.B) {
	for _, fixed := range []bool{false, true} {
		b.Run(fmt.Sprintf("fixed=%t", fixed), func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				phase := float32(0)
				tt := ui.NewTesterWith(func(c *ui.Context) {
					c.Root().Background(ui.Hex("#14161a"))
					ui.RichText(c).Width(690).FontSize(48).FontWeight(800).Children(func() {
						ui.Text(c.Key("before"), "A quiet ").TextColor(white.Alpha(.48))
						amp := smoothWordRamp(phase)
						word := ui.Text(c.Key("active"), "silver sky ").TextColor(white.Alpha(.46 + .54*amp))
						if amp > 0 {
							blur := 5 + 7*amp
							if fixed {
								blur = 12
							}
							scale := 1 + .11*amp
							word.Scale(scale, scale).TextShadow(0, 0, blur, white.Alpha(.55*amp))
						}
						ui.Text(c.Key("after"), "glows").TextColor(white.Alpha(.48))
					})
					c.PacedAnimationFrame(activePaintFPS)
				}, 720, 180, ui.TesterOptions{Dark: true, RefreshHz: 90})
				for frame := 1; frame <= 90; frame++ {
					distance := max(frame-45, 45-frame)
					phase = 1 - float32(distance)/45
					tt.Advance(time.Second / 90)
				}
			}
		})
	}
}

// A wider synthetic lyrics surface: the same shaped words, scale, shadow
// and opacity, with expensive static neighbors left in place. Compare
// semantic rebuild vs retained painter at the identical 90Hz cadence.
func BenchmarkLyricRetainedPaint(b *testing.B) {
	for _, retained := range []bool{false, true} {
		b.Run(fmt.Sprintf("retained=%t", retained), func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				phase := float32(0)
				t := ui.NewTesterWith(func(c *ui.Context) {
					c.Root().Background(ui.Hex("#14161a"))
					ui.Column(c).Fill().Gap(15).Children(func() {
						for j := 0; j < 6; j++ {
							ui.Text(c.Key(j), "A quiet line of synthetic text").FontSize(40).FontWeight(800).TextColor(white.Alpha(.38))
						}
						row := ui.RichText(c.Key("active")).FillWidth().FontSize(48).FontWeight(800)
						styles := func(i int) ui.InlineSpanFrame {
							f := ui.InlineSpanFrame{Color: white.Alpha(.48)}
							if i == 1 {
								amp := smoothWordRamp(phase)
								f.Color = white.Alpha(.46 + .54*amp)
								if amp > 0 {
									f.Scale = 1 + .11*amp
									f.Shadow = ui.NewTextShadow(0, 0, 12, white.Alpha(.55*amp))
								}
							}
							return f
						}
						row.Children(func() {
							for j, w := range []string{"A quiet ", "silver sky ", "glows"} {
								word := ui.Text(c.Key(j), w)
								if !retained {
									f := styles(j)
									word.TextColor(f.Color)
									if f.Scale > 0 {
										word.Scale(f.Scale, f.Scale).TextShadow(0, 0, 12, white.Alpha(.55*smoothWordRamp(phase)))
									}
								}
							}
						})
						if retained {
							row.AnimatedInlineSpans(func(p *ui.Painter, f []ui.InlineSpanFrame) {
								for i := range f {
									f[i] = styles(i)
								}
								p.AnimationFrameRate(activePaintFPS)
							})
						} else {
							c.PacedAnimationFrame(activePaintFPS)
						}
						for j := 6; j < 12; j++ {
							ui.Text(c.Key(j), "Another quiet line of synthetic text").FontSize(40).FontWeight(800).TextColor(white.Alpha(.38))
						}
					})
				}, 960, 900, ui.TesterOptions{Dark: true, RefreshHz: 180})
				for frame := 1; frame <= 90; frame++ {
					distance := max(frame-45, 45-frame)
					phase = 1 - float32(distance)/45
					t.Advance(time.Second / 90)
				}
			}
		})
	}
}
