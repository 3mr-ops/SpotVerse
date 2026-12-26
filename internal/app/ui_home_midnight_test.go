package app

import (
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/player"
	"vinyl/internal/spotify"
)

func TestMidnightDeskHomeResponsive(t *testing.T) {
	for _, tc := range []struct {
		lang  string
		width int
		wide  bool
	}{{"en", 1350, true}, {"ar", 1350, true}, {"ar", 780, false}} {
		t.Run(tc.lang+map[bool]string{true: "-wide", false: "-narrow"}[tc.wide], func(t *testing.T) {
			testLanguage(t, tc.lang)
			a := newTestApp()
			a.settings = defaultSettings()
			a.settings.Language = tc.lang
			a.settings.AppTheme = "midnight"
			a.settings.path = filepath.Join(t.TempDir(), "settings.json")
			a.profile = &spotify.Profile{UserID: "midnight-home-edit-fixture"}
			a.route = route{page: pageHome}
			a.homeSections = testSections(1)
			a.homeSections[0].Title, a.homeSections[0].URI = "Synthetic shelf", "spotify:section:midnight-fixture"
			a.settings.HomeShortcutHeight = 84
			for i := 1; i <= 8; i++ {
				a.homeShortcuts = append(a.homeShortcuts, spotify.HomeItem{List: &spotify.Playlist{
					ID: fmt.Sprintf("spotify:playlist:midnightfixture%d", i), Name: fmt.Sprintf("Suggestion %d", i),
				}})
			}
			for i, name := range []string{"Evening side A", "Evening side B", "Evening side C", "Evening side D"} {
				tr := statsSong(fmt.Sprintf("fixture%d", i), name, "singer", "record")
				tr.Album.PicURL = fmt.Sprintf("synthetic:midnight-home-proof-%d", i)
				art := editorialFixtureArt(i)
				for _, pixels := range []int{64, 96} {
					a.art.art[regularCoverRequest(tr.Album.PicURL, pixels)] = art
				}
				a.played = append(a.played, tr)
			}
			v := ui.NewTester(a.view, tc.width, 1160)
			if tc.lang == "ar" {
				v.SetDirection(ui.RightToLeft)
			}
			v.SetPreferences(ui.Preferences{ReduceMotion: true})
			v.Frame()
			v.Advance(time.Second)
			v.Frame()
			shortcuts, ok := v.Find(l10n.T("Your shortcuts"))
			recentHeading, ok2 := v.AccessByRole(ui.RoleHeading, l10n.T("Recently played"))
			recent := recentHeading.Bounds
			if !ok || !ok2 || !v.HasText("Evening side A") || !v.HasText("Synthetic shelf") || !v.HasText(l10n.T("Music")) ||
				v.HasText(l10n.T("Recently played")+" \u00b7 "+l10n.T("Songs")) || a.pl.Current() != nil {
				t.Fatal("desk composition, existing Home routes, or playback state missing")
			}
			lead, leadOK := v.AccessByRole(ui.RoleButton, "Evening side A")
			last, lastOK := v.AccessByRole(ui.RoleButton, "Evening side D")
			if !leadOK || !lastOK || lead.Bounds.H < 50 || lead.Bounds.H != last.Bounds.H || lead.Bounds.W != last.Bounds.W {
				t.Fatalf("recent rows should be equally sized: first=%+v second=%+v", lead.Bounds, last.Bounds)
			}
			if tc.wide {
				for i, name := range []string{"Evening side A", "Evening side B", "Evening side C", "Evening side D"} {
					song, gotSong := v.AccessByRole(ui.RoleButton, name)
					tile, gotTile := v.AccessByRole(ui.RoleButton, fmt.Sprintf("Suggestion %d", i*2+1))
					if !gotSong || !gotTile || max(song.Bounds.Y-tile.Bounds.Y, tile.Bounds.Y-song.Bounds.Y) > 2 ||
						max(song.Bounds.H-tile.Bounds.H, tile.Bounds.H-song.Bounds.H) > 1 {
						t.Fatalf("paired row %d does not follow its suggestion rectangle: song=%+v tile=%+v", i, song.Bounds, tile.Bounds)
					}
				}
				x := int(last.Bounds.X + last.Bounds.W/2)
				y := int(last.Bounds.Y + last.Bounds.H + 21)
				bg, pixel := a.pal.bg, v.Image().RGBAAt(x, y)
				if pixel.R != bg.R || pixel.G != bg.G || pixel.B != bg.B {
					t.Fatalf("history panel stretched below its content at (%d,%d): got %v, want the page background %v", x, y, pixel, bg)
				}
				if max(shortcuts.Y-recent.Y, recent.Y-shortcuts.Y) > 24 || (tc.lang == "ar" && shortcuts.X <= recent.X) || (tc.lang == "en" && recent.X <= shortcuts.X) {
					t.Fatalf("wrong pane order: %v / %v", shortcuts, recent)
				}
			} else if recent.Y <= shortcuts.Y+24 {
				t.Fatalf("desk must stack at narrow width: %v / %v", shortcuts, recent)
			}
			if n := framesAt(a, v, 12*time.Second); n > 3 {
				t.Fatalf("static desk requested %d frames", n)
			}
			saveTestFrame(t, v, "midnight-desk-"+tc.lang+map[bool]string{true: "-wide", false: "-narrow"}[tc.wide]+".png")
			click(t, v, l10n.T("Edit Home"))
			v.Frame()
			left := l10n.T("Section options") + ": " + l10n.T("Your shortcuts")
			right := l10n.T("Section options") + ": " + l10n.T("Recently played")
			if !v.HasText(left) || !v.HasText(right) || !v.HasText("Evening side A") || !v.HasText("Suggestion 1") {
				t.Fatal("inline Midnight Home did not keep both actual panes with independent controls")
			}
			if _, ok := v.AccessByRole(ui.RoleButton, "Evening side A"); ok {
				t.Fatal("an inline Midnight history row retained its normal playback action")
			}
			if tc.wide {
				m, mok := v.Find(left)
				n, nok := v.Find(right)
				if !mok || !nok || m.Y != n.Y || (tc.lang == "ar" && m.X <= n.X) || (tc.lang == "en" && m.X >= n.X) {
					t.Fatalf("the draft broke Midnight’s paired control geometry: %+v / %+v", m, n)
				}
				first, firstOK := v.Find("Evening side A")
				firstTile, firstTileOK := v.Find("Suggestion 1")
				for i, name := range []string{"Evening side B", "Evening side C", "Evening side D"} {
					line, gotLine := v.Find(name)
					tile, gotTile := v.Find(fmt.Sprintf("Suggestion %d", (i+1)*2+1))
					delta := (line.Y - first.Y) - (tile.Y - firstTile.Y)
					if !firstOK || !firstTileOK || !gotLine || !gotTile || delta < -2 || delta > 2 {
						t.Fatalf("draft row %d drifted from its matching suggestion: delta %.1f", i+2, delta)
					}
				}
			}
			saveTestFrame(t, v, "inline-home-midnight-"+tc.lang+map[bool]string{true: "-wide", false: "-narrow"}[tc.wide]+".png")
			click(t, v, l10n.T("Cancel"))
			v.Frame()
			prefs := a.homeLayout.saved.clone()
			prefs.setShown(homeShortcutsID, false)
			a.homeLayout.saved = prefs
			v.Frame()
			solo, soloOK := v.AccessByRole(ui.RoleButton, "Evening side A")
			if !soloOK || v.HasText(l10n.T("Your shortcuts")) || v.HasText(l10n.T("Listening desk")) ||
				max(solo.Bounds.H-defaultHomeShortcutHeight, defaultHomeShortcutHeight-solo.Bounds.H) > 1 {
				t.Fatalf("hiding the shortcuts left a phantom desk counterpart: %+v", solo)
			}
			if tc.lang == "en" && tc.wide {
				saveTestFrame(t, v, "midnight-desk-standalone-en.png")
			}
			if tc.wide {
				prefs.setShown(homeShortcutsID, true)
				prefs.Order = []string{homeShortcutsID, homeFeedPrefix + a.homeSections[0].URI, homeSongsID}
				a.homeLayout.saved = prefs
				v.Frame()
				left, leftOK := v.Find(l10n.T("Your shortcuts"))
				shelf, shelfOK := v.Find("Synthetic shelf")
				recentControl, songsOK := v.AccessByRole(ui.RoleHeading, l10n.T("Recently played"))
				songs := recentControl.Bounds
				if !leftOK || !shelfOK || !songsOK || !(left.Y < shelf.Y && shelf.Y < songs.Y) ||
					v.HasText(l10n.T("Listening desk")) {
					t.Fatalf("moving the recent section still forced it into a pair: %+v / %+v / %+v", left, shelf, songs)
				}
				if tc.lang == "ar" {
					saveTestFrame(t, v, "midnight-desk-reordered-ar.png")
				}
			}
			a.homeLayout.saved = defaultHomeLayout()
			a.settings.AppTheme = ""
			v.Frame()
			if v.HasText(l10n.T("Your shortcuts")) || !v.HasText("Synthetic shelf") ||
				!v.HasText(l10n.T("Recently played")) || v.HasText(l10n.T("Recently played")+" \u00b7 "+l10n.T("Songs")) {
				t.Fatal("default composition accidentally changed")
			}
		})
	}
}

// Exercise the narrow panel with a synthetic queue interceptor and a cached album.
func TestMidnightRecentSongsActions(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			a := newTestApp()
			a.pal = selectedAppTheme("midnight").colors()
			a.played = []spotify.Track{
				{ID: "episode", Name: "Not a song", Episode: true},
				statsSong("first", "First song", "one", "first"),
				statsSong("selected", "Second song", "two", ""),
				statsSong("third", "Third song", "three", "third"),
				statsSong("fourth", "Fourth song", "four", "fourth"),
				statsSong("fifth", "Outside four", "five", "fifth"),
			}
			a.played[2].Album = spotify.Album{}
			album := spotify.Album{ID: "spotify:album:cached", Name: "Known album with a deliberately long title"}
			a.streamDetails = map[string]spotify.TrackRowInfo{"selected": {Album: album, Plays: 123456789}}
			var requested player.QueueRequest
			a.pl.Control = func(action string, request any) bool {
				if action != "play" {
					t.Fatalf("unexpected player operation %q", action)
				}
				requested = request.(player.QueueRequest)
				return true // intercept: no real playback and no Spotify traffic
			}
			v := ui.NewTester(func(c *ui.Context) {
				a.midnightRecentSongs(c, homeRecentSongs(a.played), defaultHomeShortcutHeight)
			}, 278, 420)
			v.SetPreferences(ui.Preferences{ReduceMotion: true})
			if lang == "ar" {
				v.SetDirection(ui.RightToLeft)
			}
			v.Frame()
			for _, absent := range []string{"123,456,789", album.Name, "Not a song", "Outside four"} {
				if _, present := v.Find(absent); present {
					t.Fatalf("unexpected visible desk text %q", absent)
				}
			}
			song, songOK := v.AccessByRole(ui.RoleButton, "Second song")
			label := l10n.T("Go to album: ") + album.Name
			action, actionOK := v.AccessByRole(ui.RoleButton, label)
			if !songOK || !actionOK || song.Bounds.W < 175 ||
				(action.Bounds.X < song.Bounds.X) != (lang == "ar") {
				t.Fatalf("compact song and album controls missing or misaligned: %+v / %+v", song, action)
			}
			click(t, v, label)
			if a.next == nil || a.next.page != pagePlaylist || a.next.playlist != album.ID || len(requested.Tracks) != 0 {
				t.Fatalf("album action changed playback or routed incorrectly: %+v / %+v", a.next, requested)
			}
			a.next = nil
			for i := 0; i < 10 && !v.Focused("Second song"); i++ {
				v.Key(0, ui.KeyTab)
			}
			if !v.Focused("Second song") {
				t.Fatal("song is not keyboard reachable")
			}
			v.Key(0, ui.KeyEnter)
			if a.next != nil || len(requested.Tracks) != 4 || requested.Start != 1 ||
				requested.Tracks[requested.Start].ID != "selected" {
				t.Fatalf("keyboard picked the wrong song or queue: %+v", requested)
			}
		})
	}
}
