package app

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/l10n"
	"vinyl/internal/lyrics"
)

func TestY2KWorkstationRetainsPlaybackAndLibrary(t *testing.T) {
	for _, lang := range []string{"en", "ar", "ja"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			rtl := lang == "ar"
			a := portraitTestApp(rtl)
			a.settings.AppTheme = y2kThemeID
			a.settings.Language = lang
			a.homeSections = matrixProofShelves(a, rtl)
			a.route = route{page: pageHome}
			a.nowPlaying = false
			a.npPane = paneLyrics
			tr := a.pl.Current()
			if rtl {
				tr.Name = "ليلة في Berlin (Remix • 03:42)"
			}
			if lang == "ja" {
				tr.Name = "夕暮れのプレイリスト (Live)"
				a.pl.SetLyrics(lyrics.Build("[00:00.00]夜が静かにほどける\n[00:04.00]青い光に包まれて\n[00:08.00]音の行方を追いかける", "", ""))
			}
			if lang == "en" {
				tr.Name = "Lieblingssongs für lange Sommerabende in Berlin"
			}
			out := &findTestOutput{position: 5 * time.Second}
			a.pl.AttachFixtureOutput(out)
			if a.pl.Playing() {
				a.pl.PauseLocalAtSleepDeadline(a.pl.LocalPlaybackEpoch())
			}
			r := ui.NewTester(a.view, 1440, 880)
			if rtl {
				r.SetDirection(ui.RightToLeft)
			}
			r.SetPreferences(ui.Preferences{ReduceMotion: true})
			stable := func() { r.Frame(); r.Advance(300 * time.Millisecond); r.Frame() }
			stable()
			if !a.y2kActive() {
				t.Fatal("the theme did not select its own app surfaces")
			}
			if err := r.Click(l10n.T("Playlist folders")); err != nil {
				t.Fatal(err)
			}
			stable()
			if a.route.page != pagePlaylistFolders {
				t.Fatal("the desktop folder does not open the actual library")
			}
			a.route = route{page: pageHome}
			stable()
			saveTestFrame(t, r, "y2k-home-"+lang+".png")
			a.nowPlaying = true
			stable()
			if !a.y2kPlayerActive(1440, 880) {
				t.Fatal("dedicated workstation player was not selected")
			}
			if err := r.Click(l10n.T("Play/Pause")); err != nil || !a.pl.Playing() {
				t.Fatalf("workstation play did not reach player: %v", err)
			}
			if !a.pl.PauseLocalAtSleepDeadline(a.pl.LocalPlaybackEpoch()) {
				t.Fatal("cannot return to paused fixture")
			}
			r.Frame()
			seek, ok := r.AccessByRole(ui.RoleSlider, l10n.T("Playback position"))
			if !ok {
				t.Fatal("missing workstation seek")
			}
			play, havePlay := r.AccessByRole(ui.RoleButton, l10n.T("Play/Pause"))
			volume, haveVolume := r.AccessByRole(ui.RoleSlider, l10n.T("Volume"))
			if !havePlay || !haveVolume || play.Bounds.Y >= seek.Bounds.Y ||
				volume.Bounds.X < play.Bounds.X+play.Bounds.W+64 || volume.Bounds.X+volume.Bounds.W > 1430 || seek.Bounds.W < 800 ||
				max(play.Bounds.X+play.Bounds.W/2-720, 720-play.Bounds.X-play.Bounds.W/2) > 24 {
				t.Fatalf("transport does not have a centered, separate dock: play=%v volume=%v seek=%v", play.Bounds, volume.Bounds, seek.Bounds)
			}
			saveTestFrame(t, r, "y2k-player-before-seek-"+lang+".png")
			r.Press(seek.Bounds.X+seek.Bounds.W*.37, seek.Bounds.Y+seek.Bounds.H*.5)
			r.Move(seek.Bounds.X+seek.Bounds.W*.60, seek.Bounds.Y+seek.Bounds.H*.5)
			if out.position != 5*time.Second {
				t.Fatal("seek fired before release")
			}
			r.Release(seek.Bounds.X+seek.Bounds.W*.60, seek.Bounds.Y+seek.Bounds.H*.5)
			stable()
			if out.position < 100*time.Second || out.position > 116*time.Second {
				t.Fatalf("seek did not reach current track: %v", out.position)
			}
			saveTestFrame(t, r, "y2k-player-"+lang+".png")
			r.SetSize(730, 790)
			r.SetPreferences(ui.Preferences{HighContrast: true, ReduceMotion: true})
			stable()
			if _, ok := r.AccessByRole(ui.RoleSlider, l10n.T("Playback position")); !ok {
				t.Fatal("compact/high-contrast fallback lost the actual seek control")
			}
			saveTestFrame(t, r, "y2k-player-compact-"+lang+".png")
		})
	}
}

// The dimmed workstation keeps readable ink on both large panels and pastel controls.
func TestY2KWorkstationLowGlareContrast(t *testing.T) {
	p := y2kTheme.colors()
	if paletteContrast(p.bg, white) < 1.8 || paletteContrast(p.identity.raised, white) < 1.6 {
		t.Fatal("large Y2K surfaces drifted back toward white")
	}
	for _, bed := range []ui.Color{p.bg, p.sidebar, p.identity.raised, y2kCaptionColor(y2kAqua), y2kCaptionColor(y2kPink), y2kCaptionColor(y2kLime), y2kCaptionColor(y2kLemon)} {
		if paletteContrast(p.text, bed) < 4.5 || paletteContrast(p.muted, bed) < 4.5 {
			t.Fatal("dimmer Y2K surface lost readable label contrast")
		}
	}
}
