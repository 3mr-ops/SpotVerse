package app

import (
	"github.com/egoist/mygo/ui"
	"testing"
	"time"
	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

// Both tonal players keep the real seek, repeat, volume and play controls;
// the cover and transport must not cover the adjacent lyrics or each other.
func TestMaterialAlbumPlayerActions(t *testing.T) {
	for _, tc := range []struct {
		lang, theme string
		w, h        int
	}{{"en", "material-light", 1140, 765}, {"ar", "material-dark", 860, 600}} {
		t.Run(tc.lang, func(t *testing.T) {
			testLanguage(t, tc.lang)
			rtl := tc.lang == "ar"
			a := portraitTestApp(rtl)
			a.settings.AppTheme = tc.theme
			a.settings.LyricsVisualizer = materialDeckMode
			a.settings.Fog = false
			a.settings.Smoke = false
			a.settings.LyricsTheme = "dark"
			a.settings.LyricsLanguage = "off"
			current := a.pl.Current()
			current.Album.ID = "spotify:album:material-fixture"
			current.Artists = []spotify.Artist{{Name: "Lumen", ID: "spotify:artist:fixture"}}
			a.art.art[regularCoverRequest(current.Album.PicURL, 120)] = a.art.original.cover
			output := &findTestOutput{position: 5 * time.Second}
			a.pl.AttachFixtureOutput(output)
			a.pl.TogglePlay()
			v := ui.NewTester(a.view, tc.w, tc.h)
			if rtl {
				v.SetDirection(ui.RightToLeft)
				v.SetTitleBar(ui.TitleBar{Left: 138})
			} else {
				v.SetTitleBar(ui.TitleBar{Right: 138})
			}
			v.SetPreferences(ui.Preferences{ReduceMotion: true})
			v.Move(float32(tc.w/2), float32(tc.h-3))
			v.Frame()
			v.Advance(time.Second)
			// Inspect accessibility after the opening overlay has removed the covered page.
			v.Frame()
			saveTestFrame(t, v, "astra-material-"+tc.lang+".png")
			rect := func(label string) ui.Rect {
				t.Helper()
				r, ok := v.Find(label)
				if !ok || r.W < 2 || r.H < 2 || r.X < 0 || r.Y < 0 || r.X+r.W > float32(tc.w)+1 || r.Y+r.H > float32(tc.h)+1 {
					t.Fatalf("%s not usable: %+v", label, r)
				}
				return r
			}
			art := rect(l10n.T("Album cover"))
			title := rect(current.Name)
			play := rect(l10n.T("Play/Pause"))
			prev := rect(l10n.T("Previous"))
			next := rect(l10n.T("Next"))
			vol := rect(l10n.T("Volume"))
			seek := rect(l10n.T("Playback position"))
			if art.W < 250 || art.Y+art.H > title.Y+2 || play.H < 48 || prev.X+prev.W > play.X+1 || play.X+play.W > next.X+1 || seek.Y+seek.H > play.Y || play.Y+play.H > vol.Y {
				t.Fatalf("crowded view: art=%+v title=%+v prev=%+v play=%+v next=%+v seek=%+v volume=%+v", art, title, prev, play, next, seek, vol)
			}
			lines, _ := a.pl.Lyrics()
			words := rect(lines[1].Text)
			if (!rtl && art.X+art.W > words.X+1) || (rtl && words.X+words.W > art.X+1) {
				t.Fatalf("lyrics overlap the artwork: %+v %+v", art, words)
			}
			if a.npArt != a.art.original.cover {
				t.Fatal("did not reuse the original art")
			}
			if n := framesAt(a, v, 6*time.Second); n > 3 {
				t.Fatalf("unexpected paused frames: %d", n)
			} else {
				t.Logf("paused pending frames: %d/60", n)
			}
			v.ClickAt(seek.X+seek.W*.62, seek.Y+seek.H/2)
			v.Frame()
			if output.position < 110*time.Second || output.position > 133*time.Second || a.pl.Playing() {
				t.Fatalf("seeking should not resume: %v", output.position)
			}
			was := output.position
			v.Key(0, ui.KeyLeft)
			v.Frame()
			if output.position >= was {
				t.Fatal("keyboard seek did not move backwards")
			}
			v.ClickAt(vol.X+vol.W*.73, vol.Y+vol.H/2)
			if a.volume < .64 || a.volume > .82 {
				t.Fatalf("volume: %.2f", a.volume)
			}
			wasRepeat := a.pl.Repeat()
			if err := v.Click(l10n.T("Repeat")); err != nil || a.pl.Repeat() == wasRepeat {
				t.Fatal("repeat disconnected")
			}
			if err := v.Click(l10n.T("Play/Pause")); err != nil || output.playCalls != 1 {
				t.Fatalf("play button disconnected: calls=%d err=%v", output.playCalls, err)
			}
			if err := v.Click(l10n.T("List")); err != nil || a.npPane != paneQueue {
				t.Fatal("queue unreachable")
			}
			if err := v.Click(lyricsName(current)); err != nil {
				t.Fatal(err)
			}
			v.SetSize(540, 720)
			v.Frame()
			if !a.portraitShowing || a.materialPlayerActive(540, 720) {
				t.Fatal("material intercepted Vertical Player")
			}
		})
	}
}
