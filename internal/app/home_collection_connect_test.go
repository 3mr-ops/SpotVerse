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
