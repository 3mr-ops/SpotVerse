package app

import (
	"github.com/egoist/mygo/ui"
	"testing"
	"time"
	"vinyl/internal/l10n"
)

// Artwork Wash owns the visualizer hero in the background. Selecting a
// cover visualizer inside the header must not build a second hero in the
// same tree. Exercise the actual selector in the full app view, not an
// initial visualizer setting.
func TestVisualizerSwitchArtworkWashToSpectrumCover(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			a := portraitTestApp(lang == "ar")
			a.settings.Language = lang
			a.settings.AppTheme = ""
			a.settings.LyricsVisualizer = "artwork-wash"
			a.settings.Fog = false
			a.settings.Smoke = false
			a.nowPlaying = true
			a.npPane = paneLyrics
			a.route = route{page: pageSearch}
			blockThemeFixtureArtwork(a)
			v := ui.NewTesterWith(a.view, 1160, 740, ui.TesterOptions{Dark: true, RefreshHz: 10, Now: time.Unix(700, 0)})
			if lang == "ar" {
				v.SetDirection(ui.RightToLeft)
			}
			v.Frame()
			v.Advance(time.Second)
			v.Frame()
			click(t, v, l10n.T("Visualizer"))
			v.Advance(300 * time.Millisecond)
			v.Frame()
			click(t, v, l10n.T("Spectrum cover"))
			v.Advance(300 * time.Millisecond)
			v.Frame()
			if a.lyricsVisualizerMode() != "spectrum" || a.visualizerOpen {
				t.Fatal("Spectrum selection was not applied")
			}
		})
	}
}
