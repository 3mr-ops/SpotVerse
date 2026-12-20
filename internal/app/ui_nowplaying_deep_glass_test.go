package app

import (
	"image"
	"image/color"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
)

// Deep Glass replaces the rendering layer only. The real controls and
// cached art are retained, and pausing does not add a repaint loop.
func TestDeepGlassPlaybackDesk(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			rtl := lang == "ar"
			a := portraitTestApp(rtl)
			a.settings.LyricsTheme = "dark"
			a.settings.LyricsLanguage = "off"
			a.settings.Fog = false
			a.settings.GlassIntensity = 0
			img := image.NewRGBA(image.Rect(0, 0, 64, 64))
			for y := range 64 {
				for x := range 64 {
					img.SetRGBA(x, y, color.RGBA{R: uint8(x*3 + 30), G: uint8(y*2 + 60), B: uint8(170 + x), A: 255})
				}
			}
			original := a.art.original.cover
			atmosphere := ui.NewBitmap(blurImage(img))
			original.backdrop = atmosphere
			a.art.art[regularCoverRequest(a.pl.Current().Album.PicURL, 120)] = original
			const width, height = 1000, 690
			tt := ui.NewTester(a.view, width, height)
			if rtl {
				tt.SetDirection(ui.RightToLeft)
			}
			tt.SetPreferences(ui.Preferences{ReduceMotion: true})
			tt.Frame()
			tt.Advance(time.Second)
			tt.Move(width/2, height-2)
			tt.Advance(time.Second)
			baseline := framesAt(a, tt, 6*time.Second)
			tt.Move(width/2, 20)
			if err := tt.Click(l10n.T("Visualizer")); err != nil {
				t.Fatal(err)
			}
			tt.Advance(time.Second)
			if err := tt.Click(l10n.T("Deep Glass")); err != nil {
				t.Fatal(err)
			}
			tt.Advance(time.Second)
			if a.settings.LyricsVisualizer != deepGlassMode || a.npArt != original || original.backdrop != atmosphere {
				t.Fatal("glass selection didn't reuse the original active art and its preblurred companion")
			}
			if tt.HasText(l10n.T("Deep Glass")) {
				t.Fatal("the visualizer name belongs in its picker, not over the album art")
			}
			w, h := atmosphere.Size()
			if w != 48 || h != 48 {
				t.Fatalf("cached source grew to %dx%d", w, h)
			}
			line := "Somewhere the night meets the blue"
			if rtl {
				line = "\u0647\u0646\u0627 \u064a\u0644\u062a\u0642\u064a \u0627\u0644\u0644\u064a\u0644 \u0628\u0627\u0644\u0623\u0632\u0631\u0642"
			}
			words, wok := tt.Find(line)
			cover, cok := tt.Find(l10n.T("Album cover"))
			vol, vok := tt.Find(l10n.T("Volume"))
			if !wok || !cok || !vok || (cover.X < words.X) == rtl || (rtl && words.X+words.W > cover.X) ||
				(!rtl && cover.X+cover.W > words.X) || vol.Y < height-130 {
				t.Fatalf("lyrics, art, or glass footer clipped: lyrics=%+v art=%+v volume=%+v", words, cover, vol)
			}
			tt.Move(width/2, height-2)
			tt.Advance(time.Second)
			glassFrames := framesAt(a, tt, 6*time.Second)
			t.Logf("6s paused: default=%d, glass=%d; shared texture=%dx%d", baseline, glassFrames, w, h)
			if glassFrames > baseline+1 || glassFrames > 3 {
				t.Fatalf("glass added idle work: %d redraws vs %d baseline", glassFrames, baseline)
			}
			saveTestFrame(t, tt, "deep-glass-"+lang+".png")
			tt.ClickAt(vol.X+vol.W*.73, vol.Y+vol.H*.5)
			if a.volume < .64 || a.volume > .81 {
				t.Fatalf("volume did not update: %v", a.volume)
			}
			if err := tt.Click(l10n.T("List")); err != nil {
				t.Fatal(err)
			}
			if a.npPane != paneQueue {
				t.Fatal("queue button did not switch panes")
			}
			if err := tt.Click(lyricsName(a.pl.Current())); err != nil {
				t.Fatal(err)
			}
			tt.SetPreferences(ui.Preferences{ReduceMotion: true, HighContrast: true})
			tt.Frame()
			tt.Advance(time.Second)
			if !tt.HasText(line) {
				t.Fatal("high contrast lost the active lyric")
			}
			saveTestFrame(t, tt, "deep-glass-contrast-"+lang+".png")
			tt.SetSize(540, 720)
			tt.Frame()
			tt.Advance(time.Second)
			if !a.portraitShowing || a.settings.LyricsVisualizer != deepGlassMode {
				t.Fatal("narrow fallback replaced the selected visualizer or lost Vertical Player")
			}
			if vol, ok := tt.Find(l10n.T("Volume")); !ok || vol.X < 0 || vol.X+vol.W > 540 {
				t.Fatalf("narrow volume outside viewport: %+v", vol)
			}
		})
	}
}
