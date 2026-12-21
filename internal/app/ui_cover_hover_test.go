package app

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// Synthetic native UI engine work during the same pointer sweep for each
// cover. It is not a GPU/display benchmark or a measurement of live playback.
func BenchmarkNowPlayingCoverHover(b *testing.B) {
	for _, style := range []string{"album", "turntable", "vinyl", "cassette", "disc"} {
		b.Run(style, func(b *testing.B) {
			a := portraitTestApp(false)
			a.npPane, a.settings.LyricsVisualizer = paneLyrics, style
			art := a.art.original.cover
			const size = 360
			v := ui.NewTesterWith(func(c *ui.Context) {
				a.pal = paletteFor(c.Theme())
				ui.Box(c).Fill().Center().Background(ui.Hex("#292d35")).Children(func() {
					a.npCover(c, a.pl.Current(), art, size)
				})
			}, 420, 420, ui.TesterOptions{Dark: true, Now: time.Unix(700, 0)})
			v.Advance(time.Second)
			v.Move(115, 145)
			v.Advance(time.Second / 60)
			b.ReportAllocs()
			b.ResetTimer()
			for i := range b.N {
				v.Move(110+float32(i%4)*63, 135+float32(i%3)*49)
				v.Advance(time.Second / 60)
			}
		})
	}
}
