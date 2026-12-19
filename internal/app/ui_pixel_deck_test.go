package app

import (
	"github.com/egoist/mygo/ui"
	"testing"
	"time"
	"vinyl/internal/l10n"
)

func TestEtchedDeckScale(t *testing.T) {
	for _, tc := range []struct {
		p, d time.Duration
		f    float64
		ok   bool
	}{{4, 0, 0, false}, {-1, 4, 0, true}, {1, 4, .25, true}, {5, 4, 1, true}} {
		f, ok := deckFraction(tc.p, tc.d)
		if f != tc.f || ok != tc.ok {
			t.Fatal(tc, f, ok)
		}
	}
	x0, y0 := deckVector(0)
	xm, ym := deckVector(.5)
	x1, y1 := deckVector(1)
	if x0 >= 0 || y0 <= 0 || xm < -.001 || xm > .001 || ym > -.999 || x1 <= 0 || y1 <= 0 {
		t.Fatal("elapsed arc geometry")
	}
	a, b := etchedPlate(), etchedPlate()
	w, h := a.Size()
	if a != b || w != 224 || h != 224 {
		t.Fatal("static artwork storage changed")
	}
}

func TestEtchedDeckRealSurface(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			rtl := lang == "ar"
			a := portraitTestApp(rtl)
			a.settings.LyricsTheme = "dark"
			a.settings.LyricsLanguage = "off"
			a.settings.GlassIntensity = 0
			a.settings.Fog = false
			baseArt := a.art.original.cover
			a.art.art[regularCoverRequest(a.pl.Current().Album.PicURL, 120)] = baseArt
			const w, h = 1100, 735
			tt := ui.NewTester(a.view, w, h)
			if rtl {
				tt.SetDirection(ui.RightToLeft)
			}
			tt.SetPreferences(ui.Preferences{ReduceMotion: true})
			tt.Frame()
			tt.Advance(time.Second)
			tt.Move(w/2, h-2)
			tt.Advance(time.Second)
			normal := framesAt(a, tt, 6*time.Second)
			tt.Move(w/2, 20)
			if err := tt.Click(l10n.T("Visualizer")); err != nil {
				t.Fatal(err)
			}
			tt.Advance(time.Second)
			if err := tt.Click(l10n.T("Pixel Deck")); err != nil {
				t.Fatal(err)
			}
			tt.Advance(time.Second)
			if a.settings.LyricsVisualizer != etchedDeckMode || a.npArt != baseArt {
				t.Fatal("gallery didn't choose original-cover deck")
			}
			art, artOK := tt.Find(l10n.T("Album cover"))
			v, volOK := tt.Find(l10n.T("Volume"))
			s, seekOK := tt.Find(l10n.T("Playback position"))
			line := "Somewhere the night meets the blue"
			if rtl {
				line = "هنا يلتقي الليل بالأزرق"
			}
			lyric, lyOK := tt.Find(line)
			if !artOK || !volOK || !seekOK || !lyOK || art.W < 100 || art.H < 100 || art.Y+art.H > s.Y || v.Y < s.Y || (art.X < lyric.X) == rtl {
				t.Fatalf("bad bounds: art=%+v lyrics=%+v seek=%+v volume=%+v", art, lyric, s, v)
			}
			img := tt.Image()
			red, green, blue, _ := img.At(int(art.X+art.W*.5), int(art.Y+art.H*.5)).RGBA()
			if blue <= red+8000 || green <= red+6000 {
				t.Fatalf("fixture artwork must be visible at spindle centre: %v %v %v", red, green, blue)
			}
			if lyric.Y < 44 || lyric.Y+lyric.H > s.Y {
				t.Fatalf("transcript escapes its rack: %+v", lyric)
			}
			saveTestFrame(t, tt, "astra-etched-deck-"+lang+".png")
			tt.Move(w/2, h-2)
			tt.Advance(time.Second)
			paused := framesAt(a, tt, 6*time.Second)
			t.Logf("paused overlay: standard=%d, Pixel Deck=%d; shared texture 224x224", normal, paused)
			if paused > normal || paused != 0 {
				t.Fatal("additional idle work")
			}
			tt.ClickAt(v.X+v.W*.65, v.Y+v.H*.5)
			if a.volume < .56 || a.volume > .75 {
				t.Fatalf("volume did not follow input: %v", a.volume)
			}
			tt.ClickAt(s.X+s.W*.5, s.Y+s.H*.5)
			tt.Frame()
			got := a.pl.Position()
			if got < 80*time.Second || got > 100*time.Second {
				t.Fatalf("seek did not follow input: %v", got)
			}
			if !tt.HasText("50%") {
				t.Fatal("the elapsed readout didn't follow the seek")
			}
			tt.Move(w/2, 20)
			if err := tt.Click(l10n.T("List")); err != nil || a.npPane != paneQueue {
				t.Fatalf("queue: %v", err)
			}
			if err := tt.Click(lyricsName(a.pl.Current())); err != nil {
				t.Fatal(err)
			}
			tt.SetPreferences(ui.Preferences{HighContrast: true, ReduceMotion: true})
			tt.Frame()
			tt.Advance(time.Second)
			if _, ok := tt.Find(l10n.T("Pixel Deck")); !ok {
				t.Fatal("high contrast lost hardware")
			}
			tt.SetSize(540, 720)
			tt.Frame()
			tt.Advance(time.Second)
			if a.settings.LyricsVisualizer != etchedDeckMode || a.etchedDeckActive(540, 720) || !a.portraitShowing {
				t.Fatal("compact fallback lost selection")
			}
		})
	}
}
