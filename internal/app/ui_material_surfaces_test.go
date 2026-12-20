package app

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

// Material groups must keep their actual collection, drawer, settings,
// modal and queue actions usable after the wide to compact switch.
func TestMaterialSurfacesRoutes(t *testing.T) {
	for _, tc := range []struct {
		lang, theme string
		width       int
	}{{"en", "material-light", 1240}, {"ar", "material-dark", 850}} {
		t.Run(tc.lang, func(t *testing.T) {
			testLanguage(t, tc.lang)
			rtl := tc.lang == "ar"
			a := newTestApp()
			a.settings = defaultSettings()
			a.settings.AppTheme, a.settings.Language = tc.theme, tc.lang
			a.settings.Fog = false
			a.settings.LyricsLanguage = "off"
			a.route = route{page: pageHome}
			a.homeSections = testSections(1)
			const id = "spotify:playlist:material-surface"
			libraryName, trackName := "Night archive", "After Hours"
			if rtl {
				libraryName, trackName = "أرشيف الليل", "بعد منتصف الليل"
			}
			art := portraitTestApp(false).art.original
			for _, px := range []int{48, 64, 96, 128, 192, 256, 320, 400, 480, 600, 640} {
				a.art.art[regularCoverRequest(art.source, px)] = art.cover
			}
			a.profile.Nickname = "Listener"
			a.homeSections[0].Title = "Late night listening"
			names := []string{"Blue room", "Daybreak", "Under the stars", "After the rain", "Quiet rooms", "On the way"}
			if rtl {
				a.profile.Nickname = "مستمع"
				a.homeSections[0].Title = "استماع آخر الليل"
				names = []string{"الغرفة الزرقاء", "الفجر", "تحت النجوم", "بعد المطر", "غرف هادئة", "في الطريق"}
			}
			for i, item := range a.homeSections[0].Items {
				item.List.Name, item.List.CoverURL = names[i], art.source
			}
			list := spotify.Playlist{ID: id, Name: libraryName, CoverURL: art.source, Tracks: []spotify.Track{{ID: "surface-fixture", Name: trackName, Duration: 181000,
				Album: spotify.Album{PicURL: art.source}}}}
			a.mine = []spotify.Playlist{list}
			a.playlists[id] = &list
			tt := ui.NewTester(a.view, tc.width, 800)
			if rtl {
				tt.SetDirection(ui.RightToLeft)
			}
			tt.SetPreferences(ui.Preferences{ReduceMotion: true})
			stable := func() { tt.Frame(); tt.Advance(time.Second); tt.Frame() }
			stable()
			if _, ok := tt.AccessByRole(ui.RoleHeading, l10n.T("Your shortcuts")); !ok {
				t.Fatal("the grouped home controls are not exposed as a section")
			}
			saveTestFrame(t, tt, "material-surfaces-home-"+tc.lang+".png")
			click(t, tt, libraryName)
			if a.route.page != pagePlaylist || a.route.playlist != id {
				t.Fatal("collection shortcut changed its action")
			}
			if !rtl {
				click(t, tt, l10n.T("Your Library"))
				if !a.materialLibraryOpen {
					t.Fatal("wide drawer did not open")
				}
				saveTestFrame(t, tt, "material-surfaces-library-"+tc.lang+".png")
				tt.Key(0, ui.KeyEscape)
				tt.Frame()
			}
			tt.Key(quickActionsMods, ui.KeyK)
			tt.Frame()
			if !a.quickActions.open || !tt.Focused(l10n.T("Find an action")) {
				t.Fatal("keyboard dialog did not focus the action query")
			}
			saveTestFrame(t, tt, "material-surfaces-dialog-"+tc.lang+".png")
			tt.Key(0, ui.KeyEscape)
			tt.Frame()
			if a.quickActions.open {
				t.Fatal("Escape did not dismiss the modal")
			}
			click(t, tt, l10n.T("Settings"))
			stable()
			if a.route.page != pageSettings {
				t.Fatal("settings not reachable")
			}
			search, searchOK := tt.Find(l10n.T("Search settings"))
			access, tabOK := tt.AccessByRole(ui.RoleTab, l10n.T("Lyrics"))
			tab := access.Bounds
			if !searchOK || !tabOK || tab.X < 0 || tab.X+tab.W > float32(tc.width)+1 || tab.Y < search.Y {
				t.Fatalf("unreachable settings navigation: %+v %+v", search, tab)
			}
			click(t, tt, l10n.T("Lyrics"))
			stable()
			if a.settingsSection != settingsLyrics {
				t.Fatal("compact navigation changed tab action")
			}
			saveTestFrame(t, tt, "material-surfaces-settings-"+tc.lang+".png")
			a.art.original = art
			a.pl.Cue([]spotify.Track{{ID: "now", Name: l10n.T("Now Playing"), Duration: 180000,
				Album: spotify.Album{PicURL: art.source}}, list.Tracks[0]})
			a.nowPlaying, a.npPane = true, paneQueue
			stable()
			if !a.materialPlayerActive(float32(tc.width), 800) {
				t.Fatal("Material Queue fell back to the legacy transport")
			}
			row, ok := tt.AccessByRole(ui.RoleButton, trackName)
			if !ok || !row.Focusable || row.Bounds.W <= 0 || row.Bounds.H <= 0 {
				t.Fatal("upcoming track is not accessible")
			}
			saveTestFrame(t, tt, "material-surfaces-queue-"+tc.lang+".png")
			click(t, tt, l10n.T("Cover Strip"))
			if !a.queueCovers.open || a.pl.Current().ID != "now" {
				t.Fatal("queue tool changed playback")
			}
		})
	}
}
