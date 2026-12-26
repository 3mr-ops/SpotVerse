package app

import (
	"encoding/json"
	"fmt"
	"slices"
	"testing"

	"vinyl/internal/lyrics"
	"vinyl/internal/player"
	"vinyl/internal/spotify"
)

// The locally acknowledged playback machine may advertise the song's
// incidental album despite an explicit playlist selection. The requested
// source is the pending fence; only the real matching cluster can establish
// the playlist's queue. Repeated incidental album snapshots must not lock
// out that eventual confirmation or replace the queue with its stale album.
func TestConnectRequestedPlaylistFenceIgnoresIncidentalAlbum(t *testing.T) {
	t.Cleanup(player.SetLyricsFetcherForTest(func(spotify.Track) []lyrics.Line { return nil }))
	for _, raw := range []string{"album", "empty"} {
		t.Run(raw, func(t *testing.T) {
			a := testConnectApp(t)
			a.settings = defaultSettings()
			a.art.sem = make(chan struct{})
			playlist := "spotify:playlist:1111111111111111111111"
			album := "spotify:album:2222222222222222222222"
			q := make([]spotify.Track, 7)
			provider := make([]spotify.ConnectTrack, len(q))
			for i := range q {
				q[i] = spotify.Track{ID: fmt.Sprintf("source-fence-%d", i), UID: fmt.Sprintf("entry-%d", i), Name: fmt.Sprintf("Fixture track %d", i), Duration: 180000, Album: spotify.Album{ID: album, Name: "Fixture album", PicURL: "fixture:cover"}, Artists: []spotify.Artist{{Name: "Fixture artist"}}}
				tr := q[i]
				provider[i] = spotify.ConnectTrack{URI: tr.URI(), UID: tr.UID, Provider: "context", Metadata: map[string]string{"title": tr.Name, "album_uri": album, "album_title": tr.Album.Name, "image_url": tr.Album.PicURL, "duration": "180000", "artist_name": "Fixture artist"}}
			}
			a.playlists[playlist] = &spotify.Playlist{ID: playlist, Name: "Actual playlist", Tracks: q}
			a.playlists[album] = &spotify.Playlist{ID: album, Name: "Fixture album", Tracks: q[2:4]}
			stamp := int64(100)
			cluster := func(scope string, at, end int, full bool) {
				stamp++
				ct := provider[at]
				p := map[string]any{"context_uri": scope, "is_playing": true, "is_paused": false, "track": ct}
				if full {
					p["prev_tracks"], p["next_tracks"] = provider[:at], provider[at+1:end]
				}
				b, err := json.Marshal(map[string]any{"active_device_id": "local", "server_timestamp_ms": stamp, "player_state": p})
				if err != nil {
					t.Fatal(err)
				}
				a.connectEvent(spotify.ConnectEvent{Kind: "cluster", Data: b})
			}
			machine := func(scope, id string, at int) {
				tr := q[at]
				meta := map[string]any{"uri": tr.URI(), "name": tr.Name, "group_name": tr.Album.Name, "group_uri": album, "duration": 180000, "images": []map[string]string{{"url": "fixture:cover"}}, "authors": []map[string]string{{"name": "Fixture artist"}}}
				m := map[string]any{"state_machine_id": id, "attributes": map[string]string{"context_uri": scope}, "tracks": []map[string]any{{"metadata": meta}}, "states": []map[string]any{{"state_id": id, "track": 0}}}
				b, err := json.Marshal(map[string]any{"type": "replace_state", "state_ref": map[string]any{"state_index": 0, "paused": false}, "state_machine": m})
				if err != nil {
					t.Fatal(err)
				}
				a.connectEvent(spotify.ConnectEvent{Kind: "command", Data: b})
			}
			a.pl.Cue(q[2:4])
			a.pl.AttachFixtureOutput(&jewelPerfOutput{})
			cluster(album, 2, 4, true)
			machine(album, "initial", 2)
			cluster(album, 2, 4, true)
			// The same production collection-play entry point as the Playlist row.
			a.playCollection(spotify.HomeItem{List: a.playlists[playlist]}, q, 2)
			if !a.connect.sourceChanging || a.connect.sourceRequestURI != playlist {
				t.Fatal("did not request playlist through Connect")
			}
			incidental := album
			if raw == "empty" {
				incidental = ""
			}
			machine(incidental, "playlist-ack", 2)
			cluster(album, 2, 4, true) // delayed old-context snapshot
			if len(a.pl.Queue()) != 1 {
				t.Fatalf("borrowed unconfirmed album suffix: %d", len(a.pl.Queue()))
			}
			cluster(playlist, 2, len(q), true)
			got := a.pl.Queue()
			if a.activeCollectionURI() != playlist || a.connect.collectionSwitchURI != "" || !slices.EqualFunc(got, q[2:], previousOccurrence) {
				t.Fatalf("confirmed playlist not accepted: observed %q pending %q queue count %d want %d", a.activeCollectionURI(), a.connect.collectionSwitchURI, len(got), len(q)-2)
			}
			// The actual presentation paths recover the real verified neighbors, and
			// the next transport can retain that context when album metadata repeats.
			if s := a.jewelStackSlots(a.pl.Current()); !s.present[0] || !s.present[1] || !s.present[2] || !s.present[3] {
				t.Fatalf("confirmed decorative neighbors missing: %v", s.present)
			}
			a.pl.Next()
			a.pl.Cue(q[3:])
			a.pl.AttachFixtureOutput(&jewelPerfOutput{})
			machine(incidental, "next-ack", 3)
			cluster(incidental, 3, len(q), true)
			if a.activeCollectionURI() != playlist || !slices.EqualFunc(a.pl.Queue(), q[3:], previousOccurrence) {
				t.Fatalf("next lost confirmed playlist/queue: %q, %d", a.activeCollectionURI(), len(a.pl.Queue()))
			}
		})
	}
}
