package app

import (
	"encoding/json"
	"fmt"
	"image"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/l10n"
	"vinyl/internal/lyrics"
	"vinyl/internal/player"
	"vinyl/internal/spotify"
)

// Unlike the first regression, never restore the full provider queue
// between skips. Acknowledgements may repeatedly contain only the current
// URI, no occurrence UID, and no context/prev/next metadata for >2s.
func TestJewelCaseRearSurvivesConsecutivePartialSkipsAndToggle(t *testing.T) {
	t.Cleanup(player.SetLyricsFetcherForTest(func(spotify.Track) []lyrics.Line { return nil }))
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			a := testConnectApp(t)
			a.settings = defaultSettings()
			a.settings.LyricsVisualizer = "album" // use actual per-album CD override
			a.albumVisualizer.account = a.profile.UserID
			a.albumVisualizer.modes = map[string]string{}
			a.settings.LyricsTheme = "dark"
			a.npPane, a.nowPlaying, a.npOpen = paneQueue, true, true
			a.art.sem = make(chan struct{})
			scope, album := jewelTestPlaylistID, "spotify:album:2222222222222222222222"
			a.albumVisualizer.modes[album] = jewelCaseMode
			q := make([]spotify.Track, 8)
			provider := make([]spotify.ConnectTrack, len(q))
			for i := range q {
				tr := spotify.Track{ID: fmt.Sprintf("rear-fixture-%d", i), UID: fmt.Sprintf("occurrence-%d", i), Name: fmt.Sprintf("Rear fixture track %d", i), Duration: 180000, Album: spotify.Album{ID: album, Name: "Rear fixture album", PicURL: "fixture:rear-art"}, Artists: []spotify.Artist{{Name: "Fixture artist"}}}
				q[i] = tr
				provider[i] = spotify.ConnectTrack{URI: tr.URI(), UID: tr.UID, Provider: "context", Metadata: map[string]string{"title": tr.Name, "album_uri": album, "album_title": tr.Album.Name, "image_url": tr.Album.PicURL, "duration": "180000", "artist_name": "Fixture artist"}}
			}
			a.playlists[scope] = &spotify.Playlist{ID: scope, Name: "Rear fixture playlist", Tracks: q}
			a.playlists[album] = &spotify.Playlist{ID: album, Name: "Rear fixture album", Tracks: q[:7]}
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
			cue := func(i int, complete bool) {
				if complete {
					a.pl.Cue(q[i:])
				} else {
					tr := q[i]
					tr.UID = ""
					a.pl.Cue([]spotify.Track{tr})
				}
				a.pl.AttachFixtureOutput(&jewelPerfOutput{})
			}
			cue(2, true)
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
			if _, ok := v.Find(l10n.T("Album")); !ok {
				t.Fatal("missing album view on playlist")
			}
			if _, ok := v.Find(l10n.T("Playlist")); !ok {
				t.Fatal("verified playlist toggle missing")
			}
			box, ok := v.Find(l10n.T("CD case"))
			if !ok {
				t.Fatal("missing CD Case override")
			}
			before := v.Image()
			pix := append([]byte(nil), before.Pix...)
			roi := image.Rect(int(box.X)-80, int(box.Y)-120, int(box.X+box.W)+70, int(box.Y)-3).Intersect(before.Bounds())
			diff := func() int {
				after := v.Image()
				n := 0
				for y := roi.Min.Y; y < roi.Max.Y; y++ {
					for x := roi.Min.X; x < roi.Max.X; x++ {
						j := after.PixOffset(x, y)
						if pix[j] != after.Pix[j] || pix[j+1] != after.Pix[j+1] || pix[j+2] != after.Pix[j+2] {
							n++
						}
					}
				}
				return n
			}
			advancePastHold := func() {
				// The production capture is timestamped at the request.
				// Advance the tester beyond that *actual* deadline without
				// rewriting it, even on a busy test machine whose wall clock
				// ran ahead of the simulated rendering clock.
				d := max(jewelVisualHoldDuration+400*time.Millisecond, a.connect.jewelVisual.expires.Sub(v.Now())+50*time.Millisecond)
				v.Advance(d)
				v.Frame()
			}
			check := func(stage string) {
				t.Helper()
				v.Frame()
				if r, _ := v.Find(l10n.T("CD case")); r != box {
					t.Fatal("main case moved")
				}
				if _, ok := v.Find(l10n.T("Album")); !ok {
					t.Fatalf("%s: album toggle disappeared", stage)
				}
				if _, ok := v.Find(l10n.T("Queue")); !ok {
					t.Fatalf("%s: unknown-source queue toggle disappeared", stage)
				}
				if n := diff(); n > 100 {
					t.Fatalf("%s: previously exposed rear cases popped (%d px)", stage, n)
				}
				if len(a.pl.Queue()) != 1 || a.pl.Current().UID != "" {
					t.Fatal("decorations invented provider queue entries")
				}
			}
			for at := 3; at <= 5; at++ {
				click(t, v, l10n.T("Next"))
				cue(at, false)
				cluster("", "local", at, false, false)
				machine("", at, false)
				v.Frame()
				advancePastHold()
				check(fmt.Sprintf("successive skip %d beyond 2s", at))
				click(t, v, l10n.T("Play/Pause"))
				cluster("", "local", at, true, false)
				machine("", at, true)
				advancePastHold()
				check(fmt.Sprintf("UID-less pause %d", at))
			}
			click(t, v, l10n.T("Album"))
			v.Frame()
			if _, ok := v.Find("Rear fixture album"); !ok {
				t.Fatal("Album toggle unavailable with no verified playlist")
			}
			cluster(scope, "local", 5, true, true)
			machine(scope, 5, true)
			v.Frame()
			if _, ok := v.Find("Rear fixture album"); !ok {
				t.Fatal("playlist metadata recovery reset manual album choice")
			}
			click(t, v, l10n.T("Playlist"))
			v.Frame()
			if _, ok := v.Find("Rear fixture playlist"); !ok {
				t.Fatal("verified playlist could not be selected")
			}
			// Automatic advance: no transport click, but the live previous view
			// had already observed the real adjacent next occurrence.
			cue(6, false)
			cluster("", "local", 6, false, false)
			machine("", 6, false)
			v.Frame()
			advancePastHold()
			check("automatic advance")
			click(t, v, l10n.T("Queue"))
			v.Frame()
			if _, ok := v.Find(l10n.T("Tracks in queue")); !ok {
				t.Fatal("unknown source labelled as playlist/album")
			}
			if len(a.pl.Queue()) != 1 {
				t.Fatal("queue toggle changed actual queue")
			}
			// Explicit new source must actually remove the old decorations.
			a.playCollection(spotify.HomeItem{List: a.playlists[album]}, q[:7], 0)
			cue(0, false)
			machine(album, 0, false)
			cluster(album, "local", 0, false, false)
			v.Frame()
			advancePastHold()
			if n := diff(); n < 500 {
				t.Fatal("true source switch retained previous collection's rear cases")
			}
			if _, ok := v.Find(l10n.T("Album")); !ok {
				t.Fatal("album view removed on actual album")
			}
			if _, ok := v.Find(l10n.T("Queue")); !ok {
				t.Fatal("queue view removed on actual album")
			}
			saveTestFrame(t, v, "jewel-unknown-toggle-"+lang+".png")
		})
	}
}
