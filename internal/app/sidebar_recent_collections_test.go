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

// This presentation-only change must leave genuine listening history and
// the library's existing Recents sort available on the real app routes.
func TestSidebarRecentSubsectionRemovedENAR(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			for _, surface := range []struct {
				name, theme string
				w, h        int
				desktop     bool
				compact     bool
			}{
				{"sidebar", "", 760, 940, false, false},
				{"material-rail", "material-dark", 1360, 850, true, false},
				{"material-compact", "material-dark", 920, 850, false, true},
			} {
				t.Run(surface.name, func(t *testing.T) {
					a := sidebarTestFixture(lang)
					a.settings.AppTheme = surface.theme
					a.settings.SidebarWidth = 180
					a.settings.SidebarCollapsed = surface.compact
					a.route = route{page: pageFriends}
					a.recentLoading = true // make this fixture independent of Spotify
					item := sidebarRecentItem("spotify:album:unsaved", "Fixture night album")
					played := spotify.Track{ID: "previous", Name: "Fixture listening history", Duration: 180000}
					a.settings.HomeResume = &homeResumeEntry{Account: a.profile.UserID, URI: item.ID()}
					a.playedFrom = []spotify.HomeItem{item}
					a.played = []spotify.Track{played}
					a.syncSidebarRecentAccount()
					a.sidebarRecent.open = true // a seeded disclosure would have rendered if still mounted
					a.setCachedPlaylist(item.ID(), item.List)
					a.pl.Cue([]spotify.Track{{ID: "keep", Name: "Current track", Duration: 126000}})
					v := ui.NewTester(a.view, surface.w, surface.h)
					if lang == "ar" {
						v.SetDirection(ui.RightToLeft)
					}
					v.SetPreferences(ui.Preferences{ReduceMotion: true})
					v.Frame()
					if a.materialShell() != surface.desktop {
						t.Fatal("fixture did not enter the expected desktop or compact shell")
					}
					if surface.compact {
						railControls(t, v, "Expand sidebar")
						click(t, v, l10n.T("Expand sidebar"))
						v.Frame()
						if a.settings.SidebarCollapsed {
							t.Fatal("the actual compact Library did not open")
						}
					}
					railControls(t, v, "Library layout")
					railControls(t, v, "Search your library")
					if !v.HasText(l10n.T("Recents")) || !v.HasText("Moon Deck") {
						t.Fatal("removing the subsection also removed the library sort or saved playlists")
					}
					if v.HasText(l10n.T("Recent albums and playlists")) || v.HasText(item.List.Name) {
						t.Fatal("the redundant disclosure or its rows are still rendered")
					}
					if _, ok := v.AccessByRole(ui.RoleButton, l10n.T("Recent albums and playlists")); ok {
						t.Fatal("the removed disclosure remains keyboard-accessible")
					}
					saveTestFrame(t, v, "no-recent-collections-"+surface.name+"-"+lang+".png")
					railControls(t, v, "Recently played")
					click(t, v, l10n.T("Recently played"))
					v.Frame()
					if a.route.page != pageRecent || !v.HasText(played.Name) {
						t.Fatal("the Recent page or listening history disappeared")
					}
					railControls(t, v, "Library layout")
					if len(a.sidebarRecent.entries) != 1 || a.sidebarRecent.entries[0].uri != item.ID() ||
						len(a.playedFrom) != 1 || a.pl.Playing() || a.pl.Current() == nil || a.pl.Current().ID != "keep" {
						t.Fatal("the presentation-only change altered local history or playback")
					}
					a.settings.HideHomeShortcuts = false
					a.homeSections = testSections(1)
					click(t, v, l10n.T("Made for you"))
					v.Frame()
					label := l10n.T("Jump back in") + " · " + item.List.Name
					if _, ok := v.AccessByRole(ui.RoleButton, label); !ok {
						t.Fatal("removing the sidebar disclosure also removed Jump Back In on Home")
					}
				})
			}
		})
	}
}
