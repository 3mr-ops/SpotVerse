package app

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

func sidebarRecentItem(uri, name string) spotify.HomeItem {
	return spotify.HomeItem{List: &spotify.Playlist{ID: uri, Name: name}}
}
func TestSidebarRecentAccountScopeAndCap(t *testing.T) {
	a := newTestApp()
	old := sidebarRecentItem("spotify:album:approved", "Trusted last album")
	foreign := sidebarRecentItem("spotify:playlist:unknown", "Do not expose")
	a.settings.HomeResume = &homeResumeEntry{Account: a.profile.UserID, URI: old.ID()}
	a.playedFrom = []spotify.HomeItem{foreign, old}
	if len(a.sidebarRecent.entries) != 0 {
		t.Fatal("unverified restore warmed sidebar")
	}
	a.syncSidebarRecentAccount()
	s := &a.sidebarRecent
	if s.open || len(s.entries) != 1 || s.entries[0].uri != old.ID() {
		t.Fatalf("unscoped history entered sidebar: %+v", s.entries)
	}
	s.remember("nobody", foreign)
	s.remember(a.profile.UserID, sidebarRecentItem("spotify:show:pod", "Podcast"))
	if len(s.entries) != 1 {
		t.Fatal("account mismatch or non-collections were accepted")
	}
	for i := range 7 {
		s.remember(a.profile.UserID, sidebarRecentItem(fmt.Sprintf("spotify:playlist:%d", i), fmt.Sprint(i)))
	}
	s.remember(a.profile.UserID, sidebarRecentItem("spotify:playlist:4", "Renamed"))
	if len(s.entries) != 5 || s.entries[0].name != "Renamed" || s.entries[1].name != "6" || s.entries[4].name != "2" {
		t.Fatalf("recency or cap violated: %+v", s.entries)
	}
	s.open = true
	a.profile = nil
	a.syncSidebarRecentAccount()
	if s.open || s.owner != "" || len(s.entries) != 0 {
		t.Fatal("sign-out did not clear sidebar")
	}
	a.profile = &spotify.Profile{UserID: "other"}
	a.syncSidebarRecentAccount()
	if s.open || s.owner != "other" || len(s.entries) != 0 {
		t.Fatal("new profile inherited last profile's history")
	}
}
func TestSidebarRecentWaitsForObservedPlayback(t *testing.T) {
	a := testConnectApp(t)
	a.syncSidebarRecentAccount()
	p := &spotify.Playlist{ID: "spotify:playlist:confirmed", Name: "Confirmed list", Tracks: []spotify.Track{{ID: "one", Name: "First"}}}
	a.playlists[p.ID] = p
	a.playItem(&spotify.HomeItem{List: p})
	if len(a.sidebarRecent.entries) != 0 {
		t.Fatal("request alone created a recent")
	}
	report := func(id string, seq int, paused bool) {
		raw := fmt.Sprintf(`{"active_device_id":"phone","server_timestamp_ms":"%d","player_state":{"is_playing":true,"is_paused":%t,"context_uri":"%s","track":{"uri":"spotify:track:one","metadata":{"title":"First"}}}}`, seq, paused, id)
		a.connectEvent(spotify.ConnectEvent{Kind: "cluster", Data: json.RawMessage(raw)})
		a.notePlayed()
	}
	report("", 1, false)
	report(p.ID, 2, true)
	if len(a.sidebarRecent.entries) != 0 {
		t.Fatal("paused or bare track treated as collection proof")
	}
	report(p.ID, 3, false)
	if len(a.sidebarRecent.entries) != 1 || a.sidebarRecent.entries[0].uri != p.ID {
		t.Fatal("confirmed collection did not appear")
	}
}
func TestSidebarRecentDisclosureNavigationAndLayout(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			a := sidebarTestFixture(lang)
			a.settings.SidebarWidth = 168
			a.route = route{page: pageFriends}
			a.syncSidebarRecentAccount()
			item := sidebarRecentItem("spotify:album:unsaved", "Fixture night album")
			a.sidebarRecent.remember(a.profile.UserID, item)
			// Target already loaded, so this test never asks Spotify.
			a.playlists[item.ID()] = item.List
			a.pl.Cue([]spotify.Track{{ID: "keep", Name: "Current track"}})
			tt := ui.NewTester(a.view, 690, 950)
			rtl := lang == "ar"
			if rtl {
				tt.SetDirection(ui.RightToLeft)
			}
			tt.SetPreferences(ui.Preferences{ReduceMotion: true})
			tt.Frame()
			label := "Recent albums and playlists"
			section := railControls(t, tt, label)
			folders := railControls(t, tt, "Playlist folders")
			if tt.HasText(item.List.Name) || a.sidebarRecent.open {
				t.Fatal("rows automatically expanded")
			}
			if folders.Bounds.Y+folders.Bounds.H > section.Bounds.Y || (section.Bounds.X > 345) != rtl {
				t.Fatalf("section affected existing navigation or did not mirror: %+v %+v", section.Bounds, folders.Bounds)
			}
			click(t, tt, l10n.T(label))
			tt.Frame()
			row, ok := tt.AccessByRole(ui.RoleButton, item.List.Name)
			if !ok || row.Bounds.X < section.Bounds.X-1 || row.Bounds.X+row.Bounds.W > section.Bounds.X+section.Bounds.W+1 {
				t.Fatalf("row left narrow sidebar: %+v", row.Bounds)
			}
			tt.Key(0, ui.KeyTab)
			tt.Frame()
			if !tt.Focused(item.List.Name) {
				t.Fatal("keyboard focus missed the first recent")
			}
			tt.Key(0, ui.KeySpace)
			tt.Frame()
			if a.route.page != pagePlaylist || a.route.playlist != item.ID() {
				t.Fatalf("did not open exact unsaved album: %+v", a.route)
			}
			if a.pl.Playing() || len(a.pl.Queue()) != 1 || a.pl.Current() == nil || a.pl.Current().ID != "keep" {
				t.Fatal("opening album changed audio or queue")
			}
			a.profile = &spotify.Profile{UserID: "other"}
			a.syncSidebarRecentAccount()
			tt.Frame()
			if _, ok := tt.AccessByRole(ui.RoleButton, l10n.T(label)); ok {
				t.Fatal("other profile can see the sidebar section")
			}
		})
	}
}
func TestSidebarRecentStaysInsideMaterialLibraryDrawer(t *testing.T) {
	testLanguage(t, "en")
	a := sidebarTestFixture("en")
	a.settings.AppTheme = "material-dark"
	a.syncSidebarRecentAccount()
	item := sidebarRecentItem("spotify:playlist:confirmed", "Fixture mix")
	a.sidebarRecent.remember(a.profile.UserID, item)
	tt := ui.NewTester(a.view, 1360, 820)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "Recent albums and playlists"); ok {
		t.Fatal("recent section duplicated the Material toolbar")
	}
	click(t, tt, "Your Library")
	tt.Frame()
	railControls(t, tt, "Recent albums and playlists")
	if tt.HasText(item.List.Name) {
		t.Fatal("Material drawer opened with recent rows expanded")
	}
}
