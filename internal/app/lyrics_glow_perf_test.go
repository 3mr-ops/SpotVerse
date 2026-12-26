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
