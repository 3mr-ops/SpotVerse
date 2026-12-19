package app

import (
	"encoding/json"
	"fmt"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

// Only acknowledged playing context can replace the shortcut, even when a
// queued, paused or context-free report carries the same song.
func TestHomeResumeFollowsConfirmedCollection(t *testing.T) {
	a := testConnectApp(t)
	previous := spotify.HomeItem{List: &spotify.Playlist{ID: "spotify:album:previous", Name: "Previous"}}
	pl := &spotify.Playlist{ID: "spotify:playlist:actual", Name: "Actual", Tracks: []spotify.Track{{ID: "one", Name: "Shared Song"}}}
	a.playedFrom = []spotify.HomeItem{previous}
	a.homeShortcuts = []spotify.HomeItem{{List: pl}}
	if _, ok := a.homeResumeItem(); ok {
		t.Fatal("unconfirmed history became a resume entry")
	}
	a.settings.HomeResume = &homeResumeEntry{Account: a.profile.UserID, URI: previous.ID()}
	a.playlists[pl.ID] = pl
	a.playItem(&spotify.HomeItem{List: pl})
	report := func(uri string, seq int, paused bool) {
		raw := fmt.Sprintf(`{"active_device_id":"phone","server_timestamp_ms":"%d","player_state":{"is_playing":true,"is_paused":%t,"context_uri":"%s","track":{"uri":"spotify:track:one","metadata":{"title":"Shared Song"}}}}`, seq, paused, uri)
		a.connectEvent(spotify.ConnectEvent{Kind: "cluster", Data: json.RawMessage(raw)})
		a.notePlayed()
	}
	report("", 1, false)
	if got, ok := a.homeResumeItem(); !ok || got.ID() != previous.ID() {
		t.Fatal("context-free playback replaced previous collection")
	}
	report(pl.ID, 2, true)
	if got, ok := a.homeResumeItem(); !ok || got.ID() != previous.ID() {
		t.Fatal("a paused queue replaced previous collection")
	}
	report(pl.ID, 3, false)
	if got, ok := a.homeResumeItem(); !ok || got.ID() != pl.ID {
		t.Fatalf("confirmed collection not exposed: %s", got.ID())
	}
	a.profile = &spotify.Profile{UserID: "other"}
	if _, ok := a.homeResumeItem(); ok {
		t.Fatal("other account sees prior account's featured shortcut")
	}
}

// Promoting a confirmed collection reuses its existing tile, preserves the
// relative order of other shortcuts, and navigates without touching playback.
func TestHomeResumeUsesSingleTileAndDoesNotPlay(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			a := newTestApp()
			a.settings.GlassIntensity = 0
			prev := spotify.HomeItem{List: &spotify.Playlist{ID: "spotify:artist:radio", Name: "Other context"}}
			newest := spotify.HomeItem{List: &spotify.Playlist{ID: "spotify:album:resume", Name: "\u0644\u064a\u0644"}}
			older := spotify.HomeItem{List: &spotify.Playlist{ID: "spotify:playlist:older", Name: "Older mix"}}
			a.playedFrom = []spotify.HomeItem{prev, newest}
			a.homeShortcuts = []spotify.HomeItem{newest, older}
			a.settings.HomeResume = &homeResumeEntry{Account: a.profile.UserID, URI: newest.ID()}
			var ids []string
			for _, item := range a.gridItems() {
				ids = append(ids, item.ID())
			}
			if !slices.Equal(ids, []string{newest.ID(), prev.ID(), older.ID()}) {
				t.Fatalf("shortcut order/duplicates: %v", ids)
			}
			a.pl.Cue([]spotify.Track{{ID: "unrelated", Name: "Another track"}})
			view := ui.NewTester(func(c *ui.Context) { a.shortcutGrid(c) }, 700, 160)
			if lang == "ar" {
				view.SetDirection(ui.RightToLeft)
			}
			view.Frame()
			label := l10n.T("Jump back in") + " \u00b7 " + newest.List.Name
			first, ok := view.Find(label)
			other, otherOK := view.Find(prev.List.Name)
			if !ok || !otherOK {
				t.Fatalf("missing labeled tiles: %v %v", ok, otherOK)
			}
			if (lang == "ar" && first.X <= other.X) || (lang == "en" && first.X >= other.X) {
				t.Fatalf("tiles did not mirror: %v, %v", first, other)
			}
			if err := view.Click(label); err != nil {
				t.Fatal(err)
			}
			view.Frame()
			if a.next == nil || a.next.page != pagePlaylist || a.next.playlist != newest.ID() {
				t.Fatalf("resume opened wrong route: %+v", a.next)
			}
			if a.pl.Playing() || a.pl.Current() == nil || a.pl.Current().ID != "unrelated" || len(a.pl.Queue()) != 1 {
				t.Fatal("opening the collection changed playback")
			}
		})
	}
}
