package app

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/lyrics"
	"vinyl/internal/player"
	"vinyl/internal/spotify"
)

// The actual provider UI jump issues exactly one requested occurrence.
// A report for the still-playing recording must not consume it, and
// cluster-first / machine-first target acknowledgements must not erase
// the verified playlist or collapse the locally playing queue prematurely.
func TestConnectPendingJumpAcknowledgementOrder(t *testing.T) {
	t.Cleanup(player.SetLyricsFetcherForTest(func(spotify.Track) []lyrics.Line { return nil }))
	for _, distance := range []int{-1, 1, 5} {
		for _, clusterFirst := range []bool{false, true} {
			t.Run(fmt.Sprintf("distance-%d/cluster-first-%t", distance, clusterFirst), func(t *testing.T) {
				testLanguage(t, "en")
				start := 0
				if distance < 0 {
					start = 2
				}
				target := start + distance
				a := testConnectApp(t)
				a.settings = defaultSettings()
				a.settings.LyricsVisualizer = coverCarouselMode
				a.npPane, a.nowPlaying, a.npOpen = paneCarousel, true, true
				a.art.sem = make(chan struct{})
				scope, album := jewelTestPlaylistID, "spotify:album:2222222222222222222222"
				q := make([]spotify.Track, 9)
				provider := make([]spotify.ConnectTrack, len(q))
				for i := range q {
					tr := spotify.Track{ID: fmt.Sprintf("jump-fixture-%d", i), UID: fmt.Sprintf("occurrence-%d", i), Name: fmt.Sprintf("Jump fixture %d", i), Duration: 180000, Album: spotify.Album{ID: album, Name: "Fixture album", PicURL: fmt.Sprintf("fixture:jump-art-%d", i)}, Artists: []spotify.Artist{{Name: "Fixture artist"}}}
					q[i] = tr
					provider[i] = spotify.ConnectTrack{URI: tr.URI(), UID: tr.UID, Provider: "context", Metadata: map[string]string{"title": tr.Name, "album_uri": album, "album_title": tr.Album.Name, "image_url": tr.Album.PicURL, "duration": "180000", "artist_name": "Fixture artist"}}
					art := &artwork{bmp: jewelDamageTestArt(), tint: ui.Hex("#6377ac")}
					for _, size := range []int{96, 192, 256, 320, 400, 480, 600, 640} {
						a.art.art[regularCoverRequest(tr.Album.PicURL, size)] = art
					}
				}
				a.playlists[scope] = &spotify.Playlist{ID: scope, Name: "Jump fixture playlist", Tracks: q}
				stamp := 0
				cluster := func(source, device string, at int, uid, art, next bool) {
					stamp++
					cur := provider[at]
					if !uid {
						cur.UID = ""
					}
					p := map[string]any{"context_uri": source, "is_playing": true, "track": cur}
					if next {
						suffix := append([]spotify.ConnectTrack(nil), provider[at+1:]...)
						if !art {
							for i := range suffix {
								meta := map[string]string{}
								for k, v := range suffix[i].Metadata {
									if k != "image_url" {
										meta[k] = v
									}
								}
								suffix[i].Metadata = meta
							}
						}
						p["next_tracks"] = suffix
						if uid {
							p["prev_tracks"] = provider[:at]
						}
					}
					raw, _ := json.Marshal(map[string]any{"active_device_id": device, "server_timestamp_ms": stamp, "player_state": p})
					a.connectEvent(spotify.ConnectEvent{Kind: "cluster", Data: raw})
				}
				mid := 0
				machine := func(kind, source string, at int) {
					mid++
					// No image in the machine; the exact cluster record supplies it.
					meta := map[string]any{"uri": q[at].URI(), "name": q[at].Name, "group_name": q[at].Album.Name, "group_uri": album, "duration": 180000, "authors": []map[string]string{{"name": "Fixture artist"}}}
					tracks := []map[string]any{{"metadata": meta}}
					states := []map[string]any{{"state_id": fmt.Sprintf("state-%d-%d", at, mid), "track": 0}}
					if at+1 < len(q) {
						after := map[string]any{"uri": q[at+1].URI(), "name": q[at+1].Name, "group_name": q[at+1].Album.Name, "group_uri": album, "duration": 180000, "authors": []map[string]string{{"name": "Fixture artist"}}}
						tracks = append(tracks, map[string]any{"metadata": after})
						states[0]["transitions"] = map[string]any{"advance": map[string]any{"state_index": 1}}
						states = append(states, map[string]any{"state_id": "next", "track": 1})
					}
					m := map[string]any{"state_machine_id": fmt.Sprint(mid), "attributes": map[string]string{"context_uri": source}, "tracks": tracks, "states": states}
					payload := map[string]any{"state_machine": m}
					if kind == "report" {
						payload["updated_state_ref"] = map[string]any{"state_index": 0}
					} else {
						payload["type"] = "replace_state"
						payload["state_ref"] = map[string]any{"state_index": 0, "paused": false}
					}
					raw, _ := json.Marshal(payload)
					a.connectEvent(spotify.ConnectEvent{Kind: kind, Data: raw})
				}
				cue := func(i int) { a.pl.Cue(q[i:]); a.pl.AttachFixtureOutput(&jewelPerfOutput{}) }
				cue(start)
				cluster(scope, "local", start, true, true, true)
				machine("command", scope, start)
				cluster(scope, "local", start, true, true, true)
				v := ui.NewTesterWith(a.view, 1440, 840, ui.TesterOptions{Dark: true, Preferences: ui.Preferences{ReduceMotion: true}})
				v.Frame()
				// The actual carousel selection path uses an exact occurrence and
				// Player.Jump, not a reconstruction of its source/queue. Farther
				// targets use the identical action as a one-cover click.
				if !a.carouselChoose(distance, distance, q[start].ID, q[target].URI(), q[target].UID) {
					t.Fatal("actual selection refused exact target")
				}
				if t0 := a.connect.collectionTarget; t0.track.UID != q[target].UID {
					t.Fatal("exact pending target not recorded")
				}
				checkBefore := func(label string) {
					t.Helper()
					if a.activeCollectionURI() != scope || len(a.pl.Queue()) != len(q)-start || a.pl.Current().ID != q[start].ID {
						t.Fatalf("%s: lost verified source or old actual local queue (source=%q len=%d)", label, a.activeCollectionURI(), len(a.pl.Queue()))
					}
				}
				machine("report", "", start)
				checkBefore("old heartbeat")
				if a.connect.collectionTarget.track.UID != q[target].UID {
					t.Fatal("old report consumed pending target")
				}
				if clusterFirst {
					// Current UID absent but its exact known succeeding occurrence proves
					// which requested track the cluster is acknowledging.
					cluster("", "local", target, false, false, true)
					checkBefore("cluster before local machine")
					machine("report", "", start)
					checkBefore("second old heartbeat")
				}
				cue(target)
				machine("command", album, target)
				if a.activeCollectionURI() != scope || len(a.pl.Queue()) != len(q)-target {
					t.Fatalf("machine acknowledgement dropped source/suffix: %q, %d", a.activeCollectionURI(), len(a.pl.Queue()))
				}
				cluster("", "local", target, false, false, true)
				machine("report", "", target)
				v.Frame()
				if _, ok := v.Find("Jump fixture playlist"); !ok {
					t.Fatalf("carousel title disappeared: %q", a.activeCollectionURI())
				}
				if a.activeCollectionURI() != scope || a.pl.Current().ID != q[target].ID || len(a.pl.Queue()) != len(q)-target {
					t.Fatal("confirmed target lost playlist")
				}
				for i, tr := range a.pl.Queue() {
					if tr.ID != q[target+i].ID || tr.Album.PicURL != q[target+i].Album.PicURL {
						t.Fatalf("observed exact-URI cover/order dropped at %d: %+v", i, tr)
					}
					if i > 0 && tr.UID != q[target+i].UID {
						t.Fatal("metadata repair changed actual UID")
					}
				}
				if a.pl.Current().UID != "" {
					t.Fatal("missing current occurrence UID was fabricated")
				}
				history := a.carouselProviderPrevious(a.pl.Current())
				if distance == 1 || distance == -1 {
					if !previousOccurrence(history[0], q[target-1]) {
						t.Fatalf("confirmed adjacent history disappeared: %+v", history)
					}
				} else if history[0].ID != "" {
					t.Fatal("unobserved far-jump predecessors were invented")
				}
				// When the next partial snapshot contains only the real current, the
				// queue remains actually partial. Verified source stays through the
				// bounded acknowledged request; no guessed queue rows or neighbors.
				cluster("", "local", target, false, false, false)
				machine("report", "", target)
				if a.activeCollectionURI() != scope || len(a.pl.Queue()) != 1 {
					t.Fatal("last acknowledged source or real partial queue wrong")
				}
				cluster("", "other", target, false, false, false)
				if a.activeCollectionURI() != "" || a.connect.collectionTarget.track.ID != "" {
					t.Fatal("new device inherited previous local transport")
				}
			})
		}
	}
}

// A request alone doesn't identify a UID-less duplicate. Conflicting
// positive occurrences and explicit source changes invalidate it.
func TestConnectPendingTargetRejectsAmbiguousDuplicate(t *testing.T) {
	tr := spotify.Track{ID: "repeated", UID: "selected"}
	before := spotify.Track{ID: "before", UID: "before"}
	target := connectCollectionTarget{track: tr, before: before, scope: jewelTestPlaylistID, device: "local", expires: time.Now().Add(time.Second), machineAck: true}
	cluster := spotify.ConnectCluster{Active: "local"}
	cluster.Player.Track = spotify.ConnectTrack{URI: tr.URI()}
	if target.observeTargetCluster(cluster, false) || target.clusterAck {
		t.Fatal("unproved duplicate treated as exact target")
	}
	cluster.Player.Track.UID = "another"
	if target.observeTargetCluster(cluster, false) || target.track.ID != "" {
		t.Fatal("different positive occurrence inherited requested source")
	}
	target = connectCollectionTarget{track: tr, before: before, scope: jewelTestPlaylistID, device: "local", expires: time.Now().Add(time.Second)}
	cluster.Player.Track.UID = tr.UID
	cluster.Player.ContextURI = "spotify:playlist:different"
	if target.observeTargetCluster(cluster, false) || target.track.ID != "" {
		t.Fatal("explicit different source inherited old target")
	}
}
