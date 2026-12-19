package app

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

// Studio Paper makes the cover and masthead the main stage without moving
// real playback to a mock layout, or adding any paused frame requests.
func TestStudioPaperPlaybackSpread(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			rtl := lang == "ar"
			a := portraitTestApp(rtl)
			a.settings.LyricsTheme = "dark"
			a.settings.LyricsLanguage = "off"
			a.settings.Fog = false
			a.settings.GlassIntensity = 0
			a.pl.Current().Album.ID = "spotify:album:studio-paper-fixture"
			a.pl.Current().Album.Name = "Quiet hours"
			a.pl.Current().Artists = []spotify.Artist{{ID: "spotify:artist:fixture-paper", Name: "Piper Field"}}
			a.art.art[regularCoverRequest(a.pl.Current().Album.PicURL, 120)] = a.art.original.cover
			const width, height = 1140, 765
			tt := ui.NewTester(a.view, width, height)
			if rtl {
				tt.SetDirection(ui.RightToLeft)
			}
			tt.SetPreferences(ui.Preferences{ReduceMotion: true})
			tt.Frame()
			tt.Advance(time.Second)
			standardCover, standardOK := tt.Find(l10n.T("Album cover"))
			name := a.pl.Current().Name
			standardTitle, standardTitleOK := tt.Find(name)
			if !standardOK || !standardTitleOK || standardTitle.Y < standardCover.Y+standardCover.H {
				t.Fatalf("standard geometry changed: art=%+v title=%+v", standardCover, standardTitle)
			}
			saveTestFrame(t, tt, "studio-paper-before-"+lang+".png")
			tt.Move(width/2, height-2)
			tt.Advance(time.Second)
			oldFrames := framesAt(a, tt, 6*time.Second)

			a.settings.AppTheme = "studio-paper"
			tt.Frame()
			tt.Advance(time.Second)
			cover, coverOK := tt.Find(l10n.T("Album cover"))
			title, titleOK := tt.Find(name)
			v, volumeOK := tt.Find(l10n.T("Volume"))
			line := "Somewhere the night meets the blue"
			if rtl {
				line = "\u0647\u0646\u0627 \u064a\u0644\u062a\u0642\u064a \u0627\u0644\u0644\u064a\u0644 \u0628\u0627\u0644\u0623\u0632\u0631\u0642"
			}
			words, lyricOK := tt.Find(line)
			if !coverOK || !titleOK || !lyricOK || !volumeOK || cover.W < standardCover.W*1.10 ||
				title.Y+title.H > cover.Y || cover.Y+cover.H > v.Y ||
				(cover.X < words.X) == rtl || (rtl && words.X+words.W > cover.X) ||
				(!rtl && cover.X+cover.W > words.X) || a.npArt != a.art.original.cover {
				t.Fatalf("spread geometry failed: old art=%+v new art=%+v title=%+v lyrics=%+v volume=%+v", standardCover, cover, title, words, v)
			}
			frames := framesAt(a, tt, 6*time.Second)
			t.Logf("6s paused: default=%d, Studio Paper=%d", oldFrames, frames)
			if frames > oldFrames+1 || frames > 3 {
				t.Fatal("Studio Paper added idle redraws")
			}
			saveTestFrame(t, tt, "studio-paper-spread-"+lang+".png")
			tt.ClickAt(v.X+v.W*.71, v.Y+v.H*.5)
			if a.volume < .61 || a.volume > .81 {
				t.Fatalf("Studio Paper volume did not update: %v", a.volume)
			}
			if err := tt.Click(l10n.T("List")); err != nil {
				t.Fatal(err)
			}
			if a.npPane != paneQueue {
				t.Fatal("Studio Paper List button did not switch to queue")
			}
			if err := tt.Click(lyricsName(a.pl.Current())); err != nil {
				t.Fatal(err)
			}
			tt.SetSize(540, 720)
			tt.Frame()
			tt.Advance(time.Second)
			if !a.portraitShowing || a.settings.LyricsVisualizer != "album" {
				t.Fatal("Studio Paper disturbed compact Vertical Player")
			}
		})
	}
}
