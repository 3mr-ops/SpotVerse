package app

import (
	"image"
	"image/color"
	"image/draw"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
)

// Signal reverses the wide information hierarchy while keeping the real
// sliders, queue tab, original cover and existing compact player.
func TestSignalNowPlayingDesk(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			rtl := lang == "ar"
			a := portraitTestApp(rtl)
			a.settings.AppTheme = "signal"
			a.settings.LyricsTheme = "dark"
			a.settings.LyricsLanguage = "off"
			a.settings.Fog = false
			a.settings.GlassIntensity = 0
			a.npPane = paneLyrics
			a.pl.Current().Album.ID = "spotify:album:signal-fixture"
			const width, height = 1140, 765
			tt := ui.NewTester(a.view, width, height)
			if rtl {
				tt.SetDirection(ui.RightToLeft)
				tt.SetTitleBar(ui.TitleBar{Left: 130})
			} else {
				tt.SetTitleBar(ui.TitleBar{Right: 130})
			}
			tt.SetPreferences(ui.Preferences{ReduceMotion: rtl})
			tt.Frame()
			tt.Advance(time.Second)
			tt.Move(width/2, 20)
			tt.Advance(time.Second)
			line := "Somewhere the night meets the blue"
			if rtl {
				line = "\u0647\u0646\u0627 \u064a\u0644\u062a\u0642\u064a \u0627\u0644\u0644\u064a\u0644 \u0628\u0627\u0644\u0623\u0632\u0631\u0642"
			}
			words, wok := tt.Find(line)
			cover, cok := tt.Find(l10n.T("Album cover"))
			pos, pok := tt.Find(l10n.T("Playback position"))
			vol, vok := tt.Find(l10n.T("Volume"))
			if !wok || !cok || !pok || !vok ||
				(cover.X > words.X) == rtl || (rtl && cover.X+cover.W > words.X) || (!rtl && words.X+words.W > cover.X) ||
				pos.Y < height-130 || vol.Y < pos.Y || a.npArt != a.art.original.cover {
				t.Fatalf("Signal desk layout lost artwork, lyrics or footer: lyrics=%+v art=%+v pos=%+v volume=%+v", words, cover, pos, vol)
			}
			tt.Move(width/2, height-4)
			tt.Advance(time.Second)
			saveTestFrame(t, tt, "signal-player-"+lang+".png")
			before := a.pl.Position()
			tt.ClickAt(pos.X+pos.W*.53, pos.Y+pos.H*.5)
			if a.pl.Position() <= before+15*time.Second {
				t.Fatalf("footer seek did not drive player: %v", a.pl.Position())
			}
			tt.ClickAt(vol.X+vol.W*.72, vol.Y+vol.H*.5)
			if a.volume < .64 || a.volume > .80 {
				t.Fatalf("footer volume did not drive player: %v", a.volume)
			}
			if err := tt.Click(l10n.T("List")); err != nil {
				t.Fatal(err)
			}
			tt.Advance(time.Second)
			if a.npPane != paneQueue || !a.signalNowPlaying(width, height) {
				t.Fatal("queue no longer accessible in the Signal layout")
			}
			saveTestFrame(t, tt, "signal-queue-"+lang+".png")
			if err := tt.Click(lyricsName(a.pl.Current())); err != nil {
				t.Fatal(err)
			}
			tt.Advance(time.Second)
			if a.npPane != paneLyrics {
				t.Fatal("returning to lyrics failed")
			}
			tt.SetSize(540, 720)
			tt.Frame()
			tt.Advance(time.Second)
			if !a.portraitShowing || a.settings.LyricsVisualizer != "album" {
				t.Fatal("Signal replaced the existing compact player")
			}
			tt.SetSize(width, height)
			tt.Frame()
			tt.Advance(time.Second)
			if a.portraitShowing {
				t.Fatal("resizing back did not restore the desk")
			}
			a.pl.Seek(5 * time.Second)
			a.settings.AppTheme = ""
			tt.Frame()
			tt.Advance(time.Second)
			cover, cok = tt.Find(l10n.T("Album cover"))
			words, wok = tt.Find(line)
			if !wok || !cok || (cover.X < words.X) == rtl {
				t.Fatal("regular theme inherited the Signal layout")
			}
			saveTestFrame(t, tt, "signal-baseline-"+lang+".png")
		})
	}
}

// The broad Signal readout and its dock remain visible with bright, dark,
// and missing poster art, and a stopped player doesn't keep repainting.
func TestSignalBackdropVariants(t *testing.T) {
	testLanguage(t, "en")
	a := portraitTestApp(false)
	a.settings.AppTheme = "signal"
	a.settings.LyricsTheme = "dark"
	a.settings.Fog = false
	a.settings.GlassIntensity = 0
	tt := ui.NewTester(a.view, 1140, 765)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Frame()
	tt.Advance(time.Second)
	original := a.art.original.cover
	for _, v := range []struct {
		name string
		fill color.RGBA
	}{
		{"bright", color.RGBA{R: 253, G: 244, B: 159, A: 255}},
		{"dark", color.RGBA{R: 28, G: 6, B: 84, A: 255}},
		{"missing", color.RGBA{}},
	} {
		if v.name == "missing" {
			a.pl.Current().Album.PicURL = ""
		} else {
			img := image.NewRGBA(image.Rect(0, 0, 180, 180))
			draw.Draw(img, img.Bounds(), image.NewUniform(v.fill), image.Point{}, draw.Src)
			original.bmp = ui.NewBitmap(img)
			original.tint = ui.RGB(v.fill.R, v.fill.G, v.fill.B)
		}
		tt.Frame()
		tt.Advance(time.Second)
		line, lineOK := tt.Find("Somewhere the night meets the blue")
		vol, volOK := tt.Find(l10n.T("Volume"))
		if !lineOK || !volOK || line.Y < 40 || vol.Y+vol.H > 765 {
			t.Fatalf("readout or transport moved out of the window in %s artwork: line=%+v volume=%+v", v.name, line, vol)
		}
		saveTestFrame(t, tt, "signal-"+v.name+".png")
	}
	tt.Move(570, 762)
	tt.Advance(time.Second)
	if n := framesAt(a, tt, 6*time.Second); n > 3 {
		t.Fatalf("paused Signal scene requested %d render frames", n)
	}
	if err := tt.Click(l10n.T("Close Now Playing")); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	tt.Frame()
	if a.nowPlaying || a.npArt != nil || a.art.original.cover != nil {
		t.Fatal("closing Signal retained visual resources")
	}
}
