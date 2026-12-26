package app

import (
	"bytes"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/l10n"
	"vinyl/internal/lyrics"
)

func TestLiquidChromeAccessibilityAndGeometry(t *testing.T) {
	for _, lang := range []string{"en", "ar", "ja"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			rtl := lang == "ar"
			a := portraitTestApp(rtl)
			a.settings.Language = lang
			a.settings.AppTheme = chromeThemeID
			a.homeSections = matrixProofShelves(a, rtl)
			if lang == "ja" {
				a.pl.SetLyrics(lyrics.Build("[00:00.00]夜が静かにほどける\n[00:04.00]青い光に包まれて\n[00:08.00]音の行方を追いかける", "", ""))
			}
			a.route = route{page: pageHome}
			a.nowPlaying = false
			r := ui.NewTester(a.view, 1440, 880)
			if rtl {
				r.SetDirection(ui.RightToLeft)
			}
			r.SetPreferences(ui.Preferences{ReduceMotion: true})
			stable := func() { r.Frame(); r.Advance(300 * time.Millisecond); r.Frame() }
			stable()
			if !a.chromeActive() || a.carbonActive() {
				t.Fatal("Chrome theme is not isolated")
			}
			must := func(role ui.Role, label string) {
				t.Helper()
				e, ok := r.AccessByRole(role, l10n.T(label))
				if !ok || e.Bounds.W <= 2 || e.Bounds.H <= 2 {
					t.Fatalf("missing interactive surface: %q %+v", label, e)
				}
			}
			must(ui.RoleHeading, "Your shortcuts")
			saveTestFrame(t, r, "liquid-chrome-home-"+lang+".png")
			a.nowPlaying = true
			a.npPane = paneLyrics
			r.Move(620, 22)
			stable()
			if !a.chromePlayerActive(1440, 880) {
				t.Fatal("chrome player was not selected")
			}
			must(ui.RoleSlider, "Playback position")
			must(ui.RoleSlider, "Volume")
			must(ui.RoleButton, "Play/Pause")
			must(ui.RoleButton, "Shuffle")
			must(ui.RoleButton, "Repeat")
			saveTestFrame(t, r, "liquid-chrome-reader-"+lang+".png")
			r.SetSize(730, 790)
			r.SetPreferences(ui.Preferences{HighContrast: true, ReduceMotion: true})
			stable()
			must(ui.RoleButton, "Play/Pause")
			must(ui.RoleSlider, "Playback position")
		})
	}
}

// The sculpted sleeve is decorative: its real central controls stay clickable
// and its static reflections do not drive frames while playback is paused.
func TestLiquidChromeSleeveTransportAndPausedIdle(t *testing.T) {
	testLanguage(t, "en")
	a := portraitTestApp(false)
	a.settings.AppTheme = chromeThemeID
	a.nowPlaying = true
	a.npPane = paneLyrics
	out := &findTestOutput{position: 5 * time.Second}
	a.pl.AttachFixtureOutput(out)
	if a.pl.Playing() {
		a.pl.PauseLocalAtSleepDeadline(a.pl.LocalPlaybackEpoch())
	}
	builds := 0
	r := ui.NewTester(func(c *ui.Context) { builds++; a.view(c) }, 1440, 880)
	r.SetPreferences(ui.Preferences{ReduceMotion: true})
	r.Frame()
	r.Advance(3 * time.Second)
	previous := builds
	r.Advance(time.Second)
	if builds != previous || r.FramePending() {
		t.Fatalf("paused Chrome scheduled new frames: builds %d→%d", previous, builds)
	}
	if err := r.Click(l10n.T("Play/Pause")); err != nil {
		t.Fatal(err)
	}
	if err := r.Click(l10n.T("Shuffle")); err != nil || !a.pl.Shuffle() {
		t.Fatal("chrome shuffle did not change playback state")
	}
	if err := r.Click(l10n.T("Repeat")); err != nil || a.pl.Repeat() == 0 {
		t.Fatal("chrome repeat did not change playback state")
	}
	if !a.pl.Playing() || out.playCalls == 0 {
		t.Fatal("the metal art blocked the real play button")
	}
	if !a.pl.PauseLocalAtSleepDeadline(a.pl.LocalPlaybackEpoch()) {
		t.Fatal("could not pause synthetic playback")
	}
	r.Frame()
	seek, ok := r.AccessByRole(ui.RoleSlider, l10n.T("Playback position"))
	if !ok {
		t.Fatal("missing seek slider")
	}
	p := seek.Bounds
	r.Press(p.X+p.W*.37, p.Y+p.H*.5)
	r.Move(p.X+p.W*.60, p.Y+p.H*.5)
	r.Release(p.X+p.W*.60, p.Y+p.H*.5)
	r.Frame()
	if out.position < 100*time.Second || out.position > 116*time.Second {
		t.Fatalf("sleeve's timeline did not seek through the player: %v", out.position)
	}
	first := chromeSleeveImage()
	if first == nil {
		t.Fatal("sleeve did not decode")
	}
	a.settings.AppTheme = carbonThemeID
	r.Frame()
	a.settings.AppTheme = chromeThemeID
	r.SetSize(1160, 750)
	r.Frame()
	if chromeSleeveImage() != first {
		t.Fatal("switching theme or size decoded another sleeve")
	}
}

// The shared chrome starts neutral; on artwork surfaces its reflection
// can change color without regenerating the texture on the next frame.
func TestLiquidChromeReflectionFollowsSurface(t *testing.T) {
	asset := chromeAdaptiveAsset(liquidBannerBytes)
	neutral := asset(ui.Color{})
	amber := ui.Hex("#D07F35")
	warm := asset(amber)
	if neutral == nil || warm == nil || asset(amber) != warm {
		t.Fatal("adaptive chrome did not retain its last texture")
	}
	cold := asset(ui.Hex("#47A8CD"))
	pixels := func(b *ui.Bitmap) []byte {
		v := ui.NewTester(func(c *ui.Context) {
			ui.Image(c, b).Fill().Fit(ui.FillBox)
		}, 600, 140)
		v.Frame()
		return v.Image().Pix
	}
	n, w, c := pixels(neutral), pixels(warm), pixels(cold)
	if bytes.Equal(n, w) || bytes.Equal(w, c) || bytes.Equal(n, c) {
		t.Fatal("different surfaces kept the same baked reflection color")
	}
}
