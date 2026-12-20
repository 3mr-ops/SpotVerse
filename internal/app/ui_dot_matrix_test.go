package app

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

func TestDotMatrixHomeLibraryAndSettings(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			a := newTestApp()
			a.settings = defaultSettings()
			a.settings.Language = lang
			a.settings.AppTheme = dotMatrixTheme
			a.homeSections = testSections(1)
			a.settings.HideHomeShortcuts = true
			width := 1020
			rtl := lang == "ar"
			if rtl {
				width = 680
			}
			tt := ui.NewTester(a.view, width, 850)
			if rtl {
				tt.SetDirection(ui.RightToLeft)
			}
			tt.SetPreferences(ui.Preferences{ReduceMotion: true})
			tt.Frame()
			desk, ok := tt.Find(l10n.T("Quick actions"))
			command, ok2 := tt.AccessByRole(ui.RoleButton, l10n.T("Listening Console"))
			if !ok || !ok2 || command.Bounds.X < 0 || command.Bounds.X+command.Bounds.W > float32(width) || command.Bounds.Y <= desk.Y {
				t.Fatalf("patchbay not usable at %d: %+v %+v", width, desk, command.Bounds)
			}
			if tt.HasText(l10n.T("Dot Matrix")) {
				t.Fatal("theme name appeared in Home content")
			}
			saveTestFrame(t, tt, "spotverse-dot-matrix-home-"+lang+".png")
			click(t, tt, l10n.T("Listening Console"))
			tt.Frame()
			if !a.listeningConsole {
				t.Fatal("actual patchbay control did not open console")
			}
			a.listeningConsole = false
			pl := &spotify.Playlist{ID: "spotify:playlist:matrix-fixture", Name: "Fixture library", Tracks: []spotify.Track{{ID: "one", Name: "First library song", Duration: 150000}}}
			a.route = route{page: pagePlaylist, playlist: pl.ID}
			a.playlists[pl.ID] = pl
			tt.Frame()
			if !tt.HasText("Fixture library") || !tt.HasText("First library song") {
				t.Fatal("matrix library lost real track and header")
			}
			a.route = route{page: pageSettings}
			a.settingsSection = settingsAppearance
			tt.Frame()
			if !tt.HasText(l10n.T("Theme colors")) || !tt.HasText(l10n.T("Icon pack")) {
				t.Fatal("distinct Settings lost its real controls")
			}
			a.settings.IconPack = "rounded"
			tt.Frame()
			if iconForPack(dotMatrixTheme, iconPlay) == iconPlay || iconForPack("rounded", iconPlay) == iconForPack(dotMatrixTheme, iconPlay) {
				t.Fatal("instrument glyphs are not independent from other packs")
			}
		})
	}
}
func TestDotMatrixPlayerKeepsTransportAndAlternateViews(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			rtl := lang == "ar"
			a := portraitTestApp(rtl)
			a.settings.AppTheme = dotMatrixTheme
			a.settings.LyricsLanguage = "off"
			a.settings.Fog = false
			a.npPane = paneLyrics
			const w, h = 1100, 738
			tt := ui.NewTester(a.view, w, h)
			if rtl {
				tt.SetDirection(ui.RightToLeft)
				tt.SetTitleBar(ui.TitleBar{Left: 130})
			} else {
				tt.SetTitleBar(ui.TitleBar{Right: 130})
			}
			tt.SetPreferences(ui.Preferences{ReduceMotion: true})
			tt.Frame()
			tt.Advance(time.Second)
			tt.Frame()
			if !a.matrixNowPlaying(w, h) || !tt.HasText(l10n.T("Now Playing")) {
				t.Fatal("matrix deck did not appear")
			}
			cover, cok := tt.Find(l10n.T("Album cover"))
			pos, pok := tt.Find(l10n.T("Playback position"))
			vol, vok := tt.Find(l10n.T("Volume"))
			if !cok || !pok || !vok || (cover.X > w/2) != rtl || pos.Y < h-100 || vol.Y < h-100 {
				t.Fatalf("matrix art or transport clipped: cover=%+v seek=%+v volume=%+v", cover, pos, vol)
			}
			saveTestFrame(t, tt, "spotverse-dot-matrix-player-"+lang+".png")
			before := a.pl.Position()
			tt.ClickAt(pos.X+pos.W*.61, pos.Y+pos.H*.5)
			if a.pl.Position() <= before+15*time.Second {
				t.Fatal("matrix seek is decorative")
			}
			a.npPane = paneQueue
			tt.Frame()
			if !a.matrixNowPlaying(w, h) || !tt.HasText(l10n.T("Up next")) {
				t.Fatal("matrix player lost the normal queue")
			}
			a.npPane = paneStage
			tt.Frame()
			if a.matrixNowPlaying(w, h) {
				t.Fatal("matrix replaced Stage")
			}
			a.npPane = paneLyrics
			a.settings.LyricsVisualizer = "artwork-wash"
			if a.matrixNowPlaying(w, h) || a.matrixNowPlaying(540, 730) {
				t.Fatal("matrix overrode the selected visualizer or narrow player")
			}
		})
	}
}
