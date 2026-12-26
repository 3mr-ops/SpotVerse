package app

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
)

// Switching to the prism keeps the shared original artwork, follows the
// lyrics layout's direction, and doesn't leave the paused cover animating.
func TestPrismPreservesNowPlayingLayout(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			rtl := lang == "ar"
			a := portraitTestApp(rtl)
			a.npPane = paneLyrics
			a.settings.LyricsVisualizer = prismMode
			a.settings.Fog = false
			a.settings.GlassIntensity = 0
			a.settings.LyricsTheme = "dark"
			a.settings.LyricsLanguage = "off"
			a.pl.Current().Album.Name = "Midnight Sessions"
			line := "Somewhere the night meets the blue"
			if rtl {
				a.pl.Current().Album.Name = "\u062c\u0644\u0633\u0627\u062a \u0645\u0646\u062a\u0635\u0641 \u0627\u0644\u0644\u064a\u0644"
				line = "\u0647\u0646\u0627 \u064a\u0644\u062a\u0642\u064a \u0627\u0644\u0644\u064a\u0644 \u0628\u0627\u0644\u0623\u0632\u0631\u0642"
			}
			const width, height = 900, 690
			view := ui.NewTester(a.view, width, height)
			if rtl {
				view.SetDirection(ui.RightToLeft)
			}
			view.SetPreferences(ui.Preferences{ReduceMotion: true})
			view.Frame()
			view.Advance(time.Second)
			view.Move(width/2, 20)
			original := a.art.original.cover
			if err := view.Click(l10n.T("Visualizer")); err != nil {
				t.Fatal(err)
			}
			view.Advance(time.Second)
			if view.HasText(l10n.T("Prism")) {
				t.Fatal("legacy Prism is still offered as a new choice")
			}
			view.Key(0, ui.KeyEscape)
			view.Advance(time.Second)
			if a.settings.LyricsVisualizer != prismMode || a.portraitShowing || original == nil || a.npArt != original {
				t.Fatal("prism selection lost the artwork or wide layout")
			}
			cover, ok := view.Find(l10n.T("Album cover"))
			words, visible := view.Find(line)
			if !ok || !visible || (cover.X < words.X) == rtl || (rtl && words.X+words.W > cover.X) || (!rtl && cover.X+cover.W > words.X) {
				t.Fatalf("cover and lyric order/overlap: cover=%+v lyrics=%+v", cover, words)
			}
			view.Move(width/2, height-2)
			view.Advance(time.Second)
			if n := framesAt(a, view, 6*time.Second); n > 3 {
				t.Fatalf("stationary prism asked for %d frames", n)
			}
			saveTestFrame(t, view, "prism-"+lang+".png")
			if err := view.Click(l10n.T("Close Now Playing")); err != nil {
				t.Fatal(err)
			}
			view.Advance(time.Second)
			view.Frame()
			if a.nowPlaying || a.art.original.cover != nil {
				t.Fatal("Close did not release Now Playing original art")
			}
		})
	}
}
