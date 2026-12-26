package app

import (
	"encoding/json"
	"fmt"
	"github.com/egoist/mygo/ui"
	"testing"
	"time"
	"vinyl/internal/player"
	"vinyl/internal/spotify"
)

func TestHomeCollectionPlayingFollowsConnectContext(t *testing.T) {
	testLanguage(t, "en")
	a := testConnectApp(t)
	a.pal.accent = ui.Hex("#29e18b")
	list := &spotify.Playlist{ID: "spotify:playlist:active", Name: "Playlist A", Tracks: []spotify.Track{{ID: "first", Name: "A"}, {ID: "one", Name: "Shared Song"}}}
	album := &spotify.Playlist{ID: "spotify:album:other", Name: "Album B", Tracks: list.Tracks}
	a.playlists[list.ID], a.playlists[album.ID] = list, album
	active, other := spotify.HomeItem{List: list}, spotify.HomeItem{List: album}

	a.playItem(&active)
	if a.queuedFrom == nil || len(a.connect.jobs) != 1 {
		t.Fatal("Home play did not preserve the pending Connect collection")
	}
	if a.homeCollectionPlaying(&active) || a.homeCollectionPlaying(&other) {
		t.Fatal("showed a marker before playback was confirmed")
	}

	snapshot := func(context string, stamp int, paused bool) {
		raw := fmt.Sprintf(`{"active_device_id":"phone","server_timestamp_ms":"%d","player_state":{"is_playing":true,"is_paused":%t,"context_uri":"%s","track":{"uri":"spotify:track:one","metadata":{"title":"Shared Song"}}}}`, stamp, paused, context)
		a.connectEvent(spotify.ConnectEvent{Kind: "cluster", Data: json.RawMessage(raw)})
	}
	snapshot(list.ID, 1, false)
	if len(a.pl.Queue()) == len(list.Tracks) {
		t.Fatal("fixture did not model Spotify slicing the queue at the playing track")
	}
	if !a.homeCollectionPlaying(&active) || a.homeCollectionPlaying(&other) {
		t.Fatal("marker did not follow actual playlist context after Connect confirmed it")
	}

	for _, shortcuts := range []bool{false, true} {
		view := ui.NewTester(func(c *ui.Context) {
			ui.Row(c).Children(func() {
				ui.Column(c).Width(220).Children(func() {
					if shortcuts {
						a.shortcutTile(c.Key("shortcut"), &active, 56)
					} else {
						a.homeCard(c.Key("shelf"), &active)
					}
				})
			})
		}, 520, 340)
		view.Frame()
		marker, ok := view.Find("Now Playing")
		if !ok {
			t.Fatalf("missing marker for shortcuts=%v", shortcuts)
		}
		pixels := func() []uint8 {
			im := view.Image()
			var out []uint8
			for y := int(marker.Y); y < int(marker.Y+marker.H); y++ {
				for x := int(marker.X); x < int(marker.X+marker.W); x++ {
					p := im.RGBAAt(x, y)
					out = append(out, p.R, p.G, p.B, p.A)
				}
			}
			return out
		}
		before := pixels()
		view.Advance(200 * time.Millisecond)
		after := pixels()
		moves := false
		for i := range before {
			if before[i] != after[i] {
				moves = true
				break
			}
		}
		if !moves {
			t.Fatalf("marker did not paint moving bars for shortcuts=%v, bounds=%+v", shortcuts, marker)
		}
	}
	snapshot(album.ID, 2, false)
	if a.homeCollectionPlaying(&active) || !a.homeCollectionPlaying(&other) {
		t.Fatal("two collections sharing the same track did not follow the observed context")
	}
	snapshot(album.ID, 3, true)
	if a.homeCollectionPlaying(&other) {
		t.Fatal("paused playback showed animated bars")
	}
	snapshot("", 4, false)
	if a.homeCollectionPlaying(&active) || a.homeCollectionPlaying(&other) {
		t.Fatal("an anonymous queue incorrectly borrowed a collection")
	}
}

func TestHomePlaybackContextSentWithoutReplacingQueue(t *testing.T) {
	uri := "spotify:album:actual"
	body := connectPlayBody(player.QueueRequest{ContextURI: uri, Start: 1, Tracks: []spotify.Track{{ID: "alpha"}, {ID: "beta"}}})
	p := body["context"].(map[string]any)
	tracks := p["pages"].([]any)[0].(map[string]any)["tracks"].([]map[string]string)
	if p["uri"] != uri || len(tracks) != 2 || tracks[1]["uri"] != "spotify:track:beta" {
		t.Fatalf("real context or requested queue missing: %#v", p)
	}
}

// On wide title rows, the equalizer belongs at the mirrored far edge,
// not next to short text. Leave room inside the card for its halo.
func TestHomePlayingMarkerPinsToTrailingEdge(t *testing.T) {
	testLanguage(t, "en")
	for _, rtl := range []bool{false, true} {
		for _, shortcut := range []bool{false, true} {
			a := newTestApp()
			a.pal.accent = ui.Hex("#29e18b")
			collection := &spotify.Playlist{ID: "spotify:playlist:active", Name: "Mix", Tracks: []spotify.Track{{ID: "track", Name: "Song"}}}
			item := spotify.HomeItem{List: collection}
			a.playFrom(item, collection.Tracks, 0)
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Width(240).Children(func() {
					if shortcut {
						a.shortcutTile(c.Key("tile"), &item, 56)
					} else {
						a.homeCardTitle(c, &item, collection.Name)
					}
				})
			}, 240, 75)
			if rtl {
				tt.SetDirection(ui.RightToLeft)
			}
			tt.Frame()
			title, titleOK := tt.Find("Mix")
			marker, markerOK := tt.Find("Now Playing")
			edge, gap := 240-marker.X-marker.W, marker.X-title.X-title.W
			if rtl {
				edge, gap = marker.X, title.X-marker.X-marker.W
			}
			// The shortcut marker is inset by its 10-DIP tile padding. Its accessible title labels the whole button, so only the shelf exposes a standalone text rectangle.
			if !titleOK || !markerOK || edge < 0 || edge > 11 || (!shortcut && gap < 50) {
				t.Fatalf("RTL=%v shortcut=%v title=%+v marker=%+v edge=%.1f gap=%.1f", rtl, shortcut, title, marker, edge, gap)
			}
		}
	}
}

func TestHomeShortcutsPutAcknowledgedConnectPlaylistFirst(t *testing.T) {
	a := testConnectApp(t)
	a.pl.Changed = a.playbackChanged
	list := &spotify.Playlist{ID: "spotify:playlist:active", Name: "Remote Mix", Tracks: []spotify.Track{{ID: "one", Name: "Shared Song"}}}
	other := &spotify.Playlist{ID: "spotify:playlist:other", Name: "Queued Mix", Tracks: list.Tracks}
	for i := 0; i < shortcutsMax; i++ {
		a.playedFrom = append(a.playedFrom, spotify.HomeItem{List: &spotify.Playlist{ID: fmt.Sprintf("spotify:playlist:old%d", i), Name: fmt.Sprintf("Old %d", i)}})
	}
	a.playlists[list.ID], a.playlists[other.ID] = list, other
	snapshot := func(context string, stamp int, paused bool) {
		raw := fmt.Sprintf("{\"active_device_id\":\"phone\",\"server_timestamp_ms\":\"%d\",\"player_state\":{\"is_playing\":true,\"is_paused\":%t,\"context_uri\":\"%s\",\"track\":{\"uri\":\"spotify:track:one\",\"metadata\":{\"title\":\"Shared Song\"}}}}", stamp, paused, context)
		a.connectEvent(spotify.ConnectEvent{Kind: "cluster", Data: json.RawMessage(raw)})
	}
	check := func(wantFirst string, forbidden string) {
		t.Helper()
		got := a.gridItems()
		if len(got) != shortcutsMax || got[0].ID() != wantFirst {
			t.Fatalf("shortcut list should start with %s and stay bounded: %+v", wantFirst, got)
		}
		for _, item := range got {
			if item.ID() == forbidden {
				t.Fatalf("unplayed playlist %s appeared among shortcuts", forbidden)
			}
		}
	}
	snapshot(list.ID, 1, true)
	check("spotify:playlist:old0", list.ID)
	snapshot(list.ID, 2, false)
	check(list.ID, other.ID)
	a.playFrom(spotify.HomeItem{List: other}, other.Tracks, 0)
	check(list.ID, other.ID)
	snapshot(other.ID, 3, true)
	check(list.ID, other.ID)
	snapshot(list.ID, 4, false)
	check(list.ID, other.ID)
	snapshot(other.ID, 5, false)
	check(other.ID, "")
	if a.queuedFrom != nil || len(a.playedFrom[0].List.Tracks) != 0 || !a.homeCollectionPlaying(&spotify.HomeItem{List: other}) {
		t.Fatal("Connect did not commit the acknowledged context as a lightweight playing shortcut")
	}
}

func TestHomeShortcutsShowPlaylistAfterLocalTrackClick(t *testing.T) {
	testLanguage(t, "en")
	a := newTestApp()
	source := &spotify.Playlist{ID: "spotify:playlist:actual", Name: "My True Source", Tracks: []spotify.Track{{ID: "same", Name: "Song to Play"}}}
	other := &spotify.Playlist{ID: "spotify:playlist:other", Name: "Another Collection", Tracks: source.Tracks}
	a.playlists[source.ID], a.playlists[other.ID] = source, other
	for i := 0; i < shortcutsMax; i++ {
		a.playedFrom = append(a.playedFrom, spotify.HomeItem{List: &spotify.Playlist{ID: fmt.Sprintf("spotify:playlist:old%d", i), Name: fmt.Sprintf("Old %d", i)}})
	}
	a.route = route{page: pagePlaylist, playlist: source.ID}
	view := ui.NewTester(a.view, 1200, 800)
	view.Frame()
	if err := view.Click("Song to Play"); err != nil {
		t.Fatal(err)
	}
	if a.pl.Current() == nil || a.pl.Current().ID != "same" || a.activeCollectionURI() != source.ID {
		t.Fatal("playlist row did not start its actual local playlist context")
	}
	a.route = route{page: pageHome}
	view.Frame()
	if got := a.gridItems(); len(got) != shortcutsMax || got[0].ID() != source.ID {
		t.Fatalf("played playlist did not enter the full Home rectangle grid: %+v", got)
	}
	if _, found := view.Find(source.Name); !found {
		t.Fatal("current playlist shortcut did not render on Home")
	}
}

func TestHomeShortcutsUseLateMetadataOnlyForCurrentPlaylist(t *testing.T) {
	a := testConnectApp(t)
	a.pl.Changed = a.playbackChanged
	list := &spotify.Playlist{ID: "spotify:playlist:unseen", Name: "Just Discovered"}
	stale := &spotify.Playlist{ID: "spotify:playlist:stale", Name: "Unrelated Arrival"}
	raw := fmt.Sprintf("{\"active_device_id\":\"phone\",\"server_timestamp_ms\":\"2\",\"player_state\":{\"is_playing\":true,\"context_uri\":\"%s\",\"track\":{\"uri\":\"spotify:track:one\",\"metadata\":{\"title\":\"A Song\"}}}}", list.ID)
	a.connectEvent(spotify.ConnectEvent{Kind: "cluster", Data: json.RawMessage(raw)})
	if len(a.gridItems()) != 0 {
		t.Fatal("unknown context should not produce a guessed shortcut")
	}
	a.receivePlaylist(stale.ID, stale, nil, false, time.Time{})
	if len(a.gridItems()) != 0 {
		t.Fatal("stale playlist detail became a recent shortcut")
	}
	a.receivePlaylist(list.ID, list, nil, false, time.Time{})
	if got := a.gridItems(); len(got) != 1 || got[0].ID() != list.ID {
		t.Fatalf("confirmed playlist was not promoted on detail arrival: %+v", got)
	}
}

func TestHomeShortcutsFollowShuffledSelfConnectSameSong(t *testing.T) {
	testLanguage(t, "en")
	for _, lateCluster := range []bool{false, true} {
		t.Run(fmt.Sprint(lateCluster), func(t *testing.T) {
			a := testConnectApp(t)
			pl := &spotify.Playlist{ID: "spotify:playlist:actual", Name: "AR", Tracks: []spotify.Track{{ID: "one", Name: "Shared Song"}}}
			old := &spotify.Playlist{ID: "spotify:playlist:old", Name: "Previous Queue", Tracks: pl.Tracks}
			a.playlists[pl.ID], a.playlists[old.ID] = pl, old
			a.route = route{page: pagePlaylist, playlist: pl.ID}
			a.pl.Cue(pl.Tracks)
			a.pl.ShowVideo(nil) // Already playing this same song on a local output.
			defer a.pl.StopConnect()
			changes := 0
			a.pl.Changed = func() { changes++; a.notePlayed() }
			cluster := func(id string, at int) {
				raw := fmt.Sprintf("{\"active_device_id\":\"%s\",\"server_timestamp_ms\":\"%d\",\"player_state\":{\"is_playing\":true,\"context_uri\":\"%s\",\"track\":{\"uri\":\"spotify:track:one\",\"metadata\":{\"title\":\"Shared Song\"}}}}", a.connect.client.ID, at, id)
				a.connectEvent(spotify.ConnectEvent{Kind: "cluster", Data: json.RawMessage(raw)})
			}
			cluster(old.ID, 10)
			view := ui.NewTester(a.view, 1200, 800)
			view.Frame()
			click(t, view, "Enable shuffle")
			if !a.pl.Shuffle() || a.queuedFrom != nil {
				t.Fatal("shuffle should toggle without changing the current queue")
			}
			click(t, view, "Play")
			if a.queuedFrom == nil || a.queuedFrom.from.ID() != pl.ID || len(a.gridItems()) != 0 {
				t.Fatal("playlist header did not send the exact requested context without promoting an unconfirmed play")
			}
			contextURI := pl.ID
			if lateCluster {
				contextURI = ""
			}
			before := changes
			raw := fmt.Sprintf("{\"type\":\"replace_state\",\"state_ref\":{\"state_index\":0,\"paused\":false},\"state_machine\":{\"state_machine_id\":\"new\",\"attributes\":{\"context_uri\":\"%s\"},\"tracks\":[{\"metadata\":{\"uri\":\"spotify:track:one\",\"name\":\"Shared Song\"}}],\"states\":[{\"state_id\":\"same-track\",\"track\":0}]}}", contextURI)
			a.connectEvent(spotify.ConnectEvent{Kind: "command", Data: json.RawMessage(raw)})
			if changes != before {
				t.Fatal("fixture must exercise same-track reuse without a player Changed callback")
			}
			if lateCluster {
				cluster(old.ID, 10) // Same track, stale playlist snapshot.
				if len(a.gridItems()) != 0 || a.queuedFrom == nil {
					t.Fatal("stale previous context won before fresh matching evidence")
				}
				cluster(pl.ID, 11)
			}
			if got := a.gridItems(); len(got) != 1 || got[0].ID() != pl.ID || a.queuedFrom != nil {
				t.Fatalf("same-song playlist did not enter Home after exact ack: %+v", got)
			}
			a.route = route{page: pageHome}
			view.Frame()
			if _, found := view.Find(pl.Name); !found {
				t.Fatal("acknowledged playlist didn't render as Home rectangle")
			}
		})
	}
}
