package app

import (
	"encoding/json"
	"fmt"
	"image"
	"os"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/l10n"
	"vinyl/internal/lyrics"
	"vinyl/internal/player"
	"vinyl/internal/spotify"
)

// Real transport controls followed by alternating UID-less provider
// snapshots used to rebuild the whole booklet/stack as Queue or Album.
// Verify both the actual rendered heading and decorative coverage while
// leaving the real, incomplete provider queue exactly as supplied.
func TestJewelCaseVisualContextAlternatingAcknowledgement(t *testing.T) {
	t.Cleanup(player.SetLyricsFetcherForTest(func(spotify.Track) []lyrics.Line { return nil }))
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			a := testConnectApp(t)
			a.settings = defaultSettings()
			a.settings.LyricsVisualizer = jewelCaseMode
			a.settings.LyricsTheme = "dark"
			a.npPane, a.nowPlaying, a.npOpen = paneQueue, true, true
			a.art.sem = make(chan struct{})
			scope, album := jewelTestPlaylistID, "spotify:album:2222222222222222222222"
			q := make([]spotify.Track, 7)
			provider := make([]spotify.ConnectTrack, len(q))
			for i := range q {
				tr := spotify.Track{ID: fmt.Sprintf("fixture-context-%d", i), UID: fmt.Sprintf("entry-%d", i), Name: fmt.Sprintf("Visual fixture track %d", i), Duration: 180000, Album: spotify.Album{ID: album, Name: "Visual fixture album", PicURL: "fixture:context-art"}, Artists: []spotify.Artist{{Name: "Visual fixture artist"}}}
				q[i] = tr
				provider[i] = spotify.ConnectTrack{URI: tr.URI(), UID: tr.UID, Provider: "context", Metadata: map[string]string{"title": tr.Name, "album_uri": album, "album_title": tr.Album.Name, "image_url": tr.Album.PicURL, "duration": "180000", "artist_name": "Visual fixture artist"}}
			}
			a.playlists[scope] = &spotify.Playlist{ID: scope, Name: "Visual fixture playlist", Tracks: q}
			a.playlists[album] = &spotify.Playlist{ID: album, Name: "Visual fixture album", Tracks: q[:3]}
			a.art.art[regularCoverRequest(q[0].Album.PicURL, 640)] = &artwork{bmp: jewelDamageTestArt(), tint: ui.Hex("#6377ac")}
			stamp := int64(100)
			cluster := func(source, device string, at int, paused, complete bool) {
				stamp++
				tr := provider[at]
				p := map[string]any{"context_uri": source, "is_playing": !paused, "is_paused": paused}
				if complete {
					p["prev_tracks"], p["next_tracks"] = provider[:at], provider[at+1:]
				} else {
					tr.UID = ""
				}
				p["track"] = tr
				raw, _ := json.Marshal(map[string]any{"active_device_id": device, "server_timestamp_ms": stamp, "player_state": p})
				a.connectEvent(spotify.ConnectEvent{Kind: "cluster", Data: raw})
			}
			mid := 0
			machine := func(source string, at int, paused bool) {
				mid++
				meta := map[string]any{"uri": q[at].URI(), "name": q[at].Name, "group_name": q[at].Album.Name, "group_uri": album, "duration": 180000, "images": []map[string]string{{"url": q[at].Album.PicURL}}}
				m := map[string]any{"state_machine_id": fmt.Sprint(mid), "attributes": map[string]string{"context_uri": source}, "tracks": []map[string]any{{"metadata": meta}}, "states": []map[string]any{{"state_id": fmt.Sprintf("state-%d-%d", at, mid), "track": 0}}}
				raw, _ := json.Marshal(map[string]any{"type": "replace_state", "state_ref": map[string]any{"state_index": 0, "paused": paused}, "state_machine": m})
				a.connectEvent(spotify.ConnectEvent{Kind: "command", Data: raw})
			}
			cue := func(i int) {
				a.pl.Cue(q[i:])
				a.pl.AttachFixtureOutput(&jewelPerfOutput{})
			}
			cue(2)
			cluster(scope, "local", 2, false, true)
			machine(scope, 2, false)
			cluster(scope, "local", 2, false, true)
			v := ui.NewTesterWith(a.view, 1440, 840, ui.TesterOptions{Dark: true, RefreshHz: 90, Preferences: ui.Preferences{ReduceMotion: true}})
			if lang == "ar" {
				v.SetDirection(ui.RightToLeft)
			}
			v.Frame()
			v.Advance(time.Second)
			v.Frame()
			box, ok := v.Find(l10n.T("CD case"))
			if !ok {
				t.Fatal("missing CD Case")
			}
			before := v.Image()
			pix := append([]byte(nil), before.Pix...)
			roi := image.Rect(int(box.X)-80, int(box.Y)-120, int(box.X+box.W)+70, int(box.Y)-3).Intersect(before.Bounds())
			title := func(label string) {
				t.Helper()
				v.Frame()
				if _, ok := v.Find("Visual fixture playlist"); !ok {
					t.Fatalf("%s: last confirmed playlist heading vanished: actual %q", label, a.activeCollectionURI())
				}
				if rect, _ := v.Find(l10n.T("CD case")); rect != box {
					t.Fatal("case geometry jumped")
				}
			}
			title("initial")
			click(t, v, l10n.T("Play/Pause"))
			a.connect.jewelVisual.expires = v.Now().Add(jewelVisualHoldDuration)
			for i, source := range []string{"", scope, album, scope, ""} {
				complete := source == scope
				cluster(source, "local", 2, true, complete)
				machine(source, 2, true)
				title(fmt.Sprintf("pause fluctuation %d", i))
				if !complete {
					if a.activeCollectionURI() == scope {
						t.Fatal("fixture failed to exercise unproved source")
					}
					if len(a.pl.Queue()) != 1 || a.pl.Current().UID != "" {
						t.Fatal("visual hold fabricated provider queue")
					}
					if _, ok := v.Find(l10n.T("Loading…")); !ok {
						t.Fatal("ambiguous booklet not marked loading")
					}
					// The catalog is only a visual reference until occurrence
					// metadata recovers; it must not start a new playback queue.
					jobs := len(a.connect.jobs)
					_ = v.Click("Visual fixture track 5")
					if len(a.connect.jobs) != jobs || len(a.pl.Queue()) != 1 {
						t.Fatal("stale visual row remained actionable")
					}
					diff := 0
					after := v.Image()
					for y := roi.Min.Y; y < roi.Max.Y; y++ {
						for x := roi.Min.X; x < roi.Max.X; x++ {
							j := after.PixOffset(x, y)
							if pix[j] != after.Pix[j] || pix[j+1] != after.Pix[j+1] || pix[j+2] != after.Pix[j+2] {
								diff++
							}
						}
					}
					if diff > 100 {
						t.Fatalf("previous disc stack visibly popped: %d changed pixels above the case", diff)
					}
					if os.Getenv("NM_FRAMES") != "" {
						saveTestFrame(t, v, "jewel-uid-gap-"+lang+".png")
					}
				}
			}
			// Recover a fully confirmed source, then skip into another incomplete
			// acknowledgement. The new disc is real, prior slots may be held.
			cluster(scope, "local", 2, true, true)
			machine(scope, 2, true)
			title("confirmed")
			click(t, v, l10n.T("Next"))
			a.connect.jewelVisual.expires = v.Now().Add(jewelVisualHoldDuration)
			cue(3)
			cluster("", "local", 3, false, false)
			machine("", 3, false)
			title("skip gap")
			if len(a.pl.Queue()) != 1 {
				t.Fatal("skip visual path altered real queue")
			}
			// Expire the one-shot hold while still lacking facts: do not claim the
			// previous collection indefinitely, or invent an interactive neighbor.
			v.Advance(jewelVisualHoldDuration + 50*time.Millisecond)
			v.Frame()
			if _, ok := v.Find("Visual fixture playlist"); ok {
				t.Fatal("expired stale playlist still shown")
			}
			if _, ok := v.Find(l10n.T("Queue")); !ok {
				t.Fatal("expired provenance did not show honest queue")
			}
			// Confirmed source recovers and explicit different-source selection
			// invalidates any visual carry, even for this same recording.
			cluster(scope, "local", 3, false, true)
			machine(scope, 3, false)
			title("recovered")
			click(t, v, l10n.T("Play/Pause"))
			a.playCollection(spotify.HomeItem{List: a.playlists[album]}, q[:3], 2)
			cue(2)
			machine(album, 2, false)
			v.Frame()
			if _, ok := v.Find("Visual fixture playlist"); ok {
				t.Fatal("explicit album switch retained stale playlist")
			}
			if a.connect.jewelVisual.scope != "" {
				t.Fatal("explicit source selection left visual hold armed")
			}
			cluster("", "remote", 2, false, false)
			v.Frame()
			if a.connect.jewelVisual.scope != "" {
				t.Fatal("different device borrowed visual hold")
			}
		})
	}
}
