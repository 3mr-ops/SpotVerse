package app

import (
	"encoding/json"
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/l10n"
	"vinyl/internal/lyrics"
	"vinyl/internal/player"
	"vinyl/internal/spotify"
)

// The actual CD Case controls send pause and skip to the provider. A
// replacement state may temporarily mention the song's album or omit its
// context while carrying the same verified playlist occurrence and queue.
func TestConnectPlaylistBookletSurvivesTransportHandoff(t *testing.T) {
	t.Cleanup(player.SetLyricsFetcherForTest(func(spotify.Track) []lyrics.Line { return nil }))
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			a := testConnectApp(t)
			a.settings = defaultSettings()
			a.settings.LyricsVisualizer = jewelCaseMode
			a.settings.LyricsTheme = "dark"
			a.nowPlaying, a.npOpen = true, true
			a.npPane = paneQueue
			a.art.sem = make(chan struct{})
			id := "spotify:playlist:1111111111111111111111"
			album := "spotify:album:2222222222222222222222"
			q := make([]spotify.Track, 82)
			provider := make([]spotify.ConnectTrack, len(q))
			for i := range q {
				tr := spotify.Track{ID: fmt.Sprintf("fixture-%d", i), UID: fmt.Sprintf("occurrence-%d", i), Name: fmt.Sprintf("Fixture track %d", i), Duration: 180000, Album: spotify.Album{ID: album, Name: "Fixture album", PicURL: "fixture:cover"}, Artists: []spotify.Artist{{Name: "Fixture artist"}}}
				q[i] = tr
				provider[i] = spotify.ConnectTrack{URI: tr.URI(), UID: tr.UID, Provider: "context", Metadata: map[string]string{"title": tr.Name, "album_uri": album, "album_title": tr.Album.Name, "image_url": tr.Album.PicURL, "duration": "180000", "artist_name": "Fixture artist"}}
			}
			a.playlists[id] = &spotify.Playlist{ID: id, Name: "Fixture playlist", Tracks: q}
			a.playlists[album] = &spotify.Playlist{ID: album, Name: "Fixture album", Tracks: q[:6]}
			a.art.art[regularCoverRequest("fixture:cover", 640)] = &artwork{bmp: jewelDamageTestArt(), tint: ui.Hex("#6377ac")}
			stamp := int64(100)
			cluster := func(scope, device string, at int, paused bool, prev bool) {
				stamp++
				p := map[string]any{"context_uri": scope, "track": provider[at], "next_tracks": provider[at+1:], "is_playing": !paused, "is_paused": paused}
				if prev {
					p["prev_tracks"] = provider[:at]
				}
				raw, _ := json.Marshal(map[string]any{"active_device_id": device, "server_timestamp_ms": stamp, "player_state": p})
				a.connectEvent(spotify.ConnectEvent{Kind: "cluster", Data: raw})
			}
			machine := func(scope, mid string, at int, paused bool) {
				meta := map[string]any{"uri": q[at].URI(), "name": q[at].Name, "group_name": q[at].Album.Name, "group_uri": album, "duration": 180000, "images": []map[string]string{{"url": "fixture:cover"}}, "authors": []map[string]string{{"name": "Fixture artist"}}}
				m := map[string]any{"state_machine_id": mid, "attributes": map[string]string{"context_uri": scope}, "tracks": []map[string]any{{"metadata": meta}}, "states": []map[string]any{{"state_id": fmt.Sprintf("state-%d", at), "track": 0}}}
				raw, _ := json.Marshal(map[string]any{"type": "replace_state", "state_ref": map[string]any{"state_index": 0, "paused": paused}, "state_machine": m})
				a.connectEvent(spotify.ConnectEvent{Kind: "command", Data: raw})
			}
			// Seed a genuine already-playing occurrence, without media lookup.
			a.pl.Cue(q[2:])
			a.pl.AttachFixtureOutput(&jewelPerfOutput{})
			cluster(id, "local", 2, false, true)
			machine(id, "initial", 2, false)
			cluster(id, "local", 2, false, true)
			view := ui.NewTesterWith(a.view, 1440, 840, ui.TesterOptions{Dark: true, RefreshHz: 90, Preferences: ui.Preferences{ReduceMotion: true}})
			if lang == "ar" {
				view.SetDirection(ui.RightToLeft)
			}
			check := func(at int, label string) {
				t.Helper()
				view.Frame()
				tr := a.pl.Current()
				book := a.jewelBook(tr)
				if a.activeCollectionURI() != id || book.context != id || !book.playlist || len(book.tracks) != 82 || book.active != at || a.carouselContext(tr) != "Fixture playlist" {
					t.Fatalf("%s: wrong playback source or booklet: context=%q, book=%q (%d rows active %d)", label, a.activeCollectionURI(), book.name, len(book.tracks), book.active)
				}
				if _, ok := view.Find("Fixture playlist"); !ok {
					t.Fatal("actual playlist title not rendered")
				}
				if _, ok := view.Find(fmt.Sprintf("1 / %d", len(q)-at)); !ok {
					t.Fatal("provider queue badge not retained")
				}
				if got, cur := a.pl.PlayOrder(); cur != 0 || len(got) != len(q)-at || !slices.EqualFunc(a.pl.Queue(), q[at:], func(a, b spotify.Track) bool { return previousOccurrence(a, b) }) {
					t.Fatal("visual context changed live queue")
				}
				slots := a.jewelStackSlots(tr)
				if !slots.present[0] || !slots.present[1] {
					t.Fatal("confirmed previous CDs disappeared")
				}
			}
			check(2, "initial")
			click(t, view, l10n.T("Play/Pause"))
			machine(album, "pause-state", 2, true)
			check(2, "pause acknowledgement with incidental album")
			cluster(album, "local", 2, true, false)
			check(2, "pause snapshot with album/omitted prev")
			click(t, view, l10n.T("Next"))
			// This fixture injects the already-loaded next player output rather
			// than opening real audio. The Connect machine and cluster entrypoints
			// still process the real acknowledged state from the actual UI click.
			a.pl.Cue(q[3:])
			a.pl.AttachFixtureOutput(&jewelPerfOutput{})
			machine("", "next-state", 3, false)
			check(3, "next acknowledgement without context")
			cluster("", "local", 3, false, false)
			check(3, "next snapshot without context")
			// Explicitly switching to an album is not a pause/skip continuation,
			// even when it starts from the same track and uses the existing output.
			a.playCollection(spotify.HomeItem{List: a.playlists[album]}, q[:6], 3)
			machine(album, "different-source", 3, false)
			view.Frame()
			if a.activeCollectionURI() != album || a.jewelBook(a.pl.Current()).playlist || len(a.pl.Queue()) > 6 {
				t.Fatal("explicit album switch inherited old playlist or its stale queue")
			}
			// A late old playlist snapshot from before the album switch may not
			// reintroduce the old 79-entry queue or its previous CD stack.
			cluster(id, "local", 3, false, false)
			view.Frame()
			if a.activeCollectionURI() != album || len(a.pl.Queue()) > 6 || a.jewelStackSlots(a.pl.Current()).present[0] {
				t.Fatal("late old playlist observation resurrected old context")
			}
			cluster(album, "local", 3, false, false)
			if a.activeCollectionURI() != album {
				t.Fatal("confirmed album ignored")
			}
			cluster("", "remote", 3, false, false)
			if a.activeCollectionURI() != "" || a.jewelBook(a.pl.Current()).playlist {
				t.Fatal("remote unscoped queue borrowed local playlist")
			}
		})
	}
}

func TestConnectCollectionContinuityRequiresExactOccurrence(t *testing.T) {
	old := spotify.ConnectCluster{Active: "local"}
	old.Player.ContextURI = jewelTestPlaylistID
	old.Player.Track = spotify.ConnectTrack{URI: "spotify:track:one", UID: "one", Metadata: map[string]string{"album_uri": "spotify:album:one"}}
	old.Player.Next = []spotify.ConnectTrack{{URI: "spotify:track:two", UID: "two"}}
	next := old
	next.Player.ContextURI = "spotify:album:one"
	if got := observedClusterCollection(old, jewelTestPlaylistID, next, false); got != jewelTestPlaylistID {
		t.Fatal("same occurrence lost collection")
	}
	if got := observedClusterCollection(old, jewelTestPlaylistID, next, true); got != "spotify:album:one" {
		t.Fatal("explicit switch lost album")
	}
	next.Player.Track.UID = "other-duplicate"
	if got := observedClusterCollection(old, jewelTestPlaylistID, next, false); got != "spotify:album:one" {
		t.Fatal("ambiguous duplicate inherited playlist")
	}
	next = old
	next.Player.ContextURI = ""
	next.Active = "other"
	if got := observedClusterCollection(old, jewelTestPlaylistID, next, false); got != "" {
		t.Fatal("new device inherited playlist")
	}
	next = old
	next.Player.ContextURI = ""
	next.Player.Next = []spotify.ConnectTrack{{URI: "spotify:track:other", UID: "other"}}
	if got := observedClusterCollection(old, jewelTestPlaylistID, next, false); got != "" {
		t.Fatal("changed queue inherited playlist")
	}
}

func TestJewelCaseRapidSkipDoesNotSnapDissolve(t *testing.T) {
	a, _ := jewelPerfFixture()
	r := ui.Rect{W: 180, H: 180}
	prints := []*artwork{{bmp: jewelDamageTestArt()}, {bmp: jewelDamageTestArt()}, {bmp: jewelDamageTestArt()}}
	index := 0
	var s jewelDiscMotion
	v := ui.NewTesterWith(func(c *ui.Context) {
		ui.Box(c).Fill().Draw(func(p *ui.Painter, _ ui.Rect) {
			a.paintJewelDiscMotion(p, r, fmt.Sprint(index), prints[index], jewelNeutralMaterial, false, &s)
		})
	}, 180, 180, ui.TesterOptions{RefreshHz: 90})
	index = 1
	v.Frame()
	v.Advance(70 * time.Millisecond)
	stamp := s.changedAt
	index = 2
	v.Frame()
	if s.old != prints[0].bmp || s.shown != prints[1].bmp || s.changedAt != stamp {
		t.Fatal("partially blended disc jumped to full opacity")
	}
	v.Advance(2*jewelDissolve + 80*time.Millisecond)
	v.Frame()
	if s.shown != prints[2].bmp || s.old != nil || v.FramePending() {
		t.Fatal("latest print did not settle with bounded redraw")
	}
}
