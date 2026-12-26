package app

import (
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/spotify"
)

type carouselBridgeFixture struct {
	a            *app
	q            []spotify.Track
	provider     []spotify.ConnectTrack
	scope, album string
	color        []color.RGBA
	stamp        int64
}

func newCarouselBridgeFixture(t *testing.T) *carouselBridgeFixture {
	a := testConnectApp(t)
	a.art.sem = make(chan struct{})
	a.settings = defaultSettings()
	a.settings.Fog, a.settings.Smoke = false, false
	a.settings.LyricsVisualizer = coverCarouselMode
	a.nowPlaying, a.npPane = true, paneCarousel
	f := &carouselBridgeFixture{a: a, scope: "spotify:playlist:actual", album: "spotify:album:fixture", q: make([]spotify.Track, 84), provider: make([]spotify.ConnectTrack, 84), color: make([]color.RGBA, 84)}
	for i := range f.q {
		src := fmt.Sprintf("synthetic:bridge-%d", i)
		tr := spotify.Track{ID: fmt.Sprintf("bridge-%d", i), UID: fmt.Sprintf("occurrence-%d", i), Name: fmt.Sprintf("Bridge song %02d", i), Duration: 180000, Album: spotify.Album{ID: f.album, Name: "Fixture album", PicURL: src}, Artists: []spotify.Artist{{Name: "Fixture"}}}
		f.q[i] = tr
		f.provider[i] = spotify.ConnectTrack{URI: tr.URI(), UID: tr.UID, Provider: "context", Metadata: map[string]string{"title": tr.Name, "album_uri": f.album, "album_title": "Fixture album", "image_url": src, "artist_name": "Fixture"}}
		// Distinct colors cycle; each neighbor can be sampled at its exposed
		// outer edge. No real audio, account, artwork service or network.
		pal := []color.RGBA{{245, 16, 207, 255}, {16, 223, 246, 255}, {239, 211, 12, 255}, {234, 106, 12, 255}, {15, 234, 44, 255}, {91, 35, 245, 255}, {254, 40, 44, 255}}
		col := pal[i%len(pal)]
		f.color[i] = col
		im := image.NewRGBA(image.Rect(0, 0, 96, 96))
		draw.Draw(im, im.Bounds(), image.NewUniform(col), image.Point{}, draw.Src)
		art := &artwork{bmp: ui.NewBitmap(im), tint: ui.RGB(col.R, col.G, col.B), matrixSource: im}
		for _, sz := range []int{120, 320, 480, 640} {
			a.art.art[regularCoverRequest(src, sz)] = art
			a.art.art[regularCoverRequest(src, sz)+"#backdrop"] = art
		}
	}
	a.playlists[f.scope] = &spotify.Playlist{ID: f.scope, Name: "Verified eighty-one song queue", Tracks: f.q}
	return f
}
func (f *carouselBridgeFixture) update(scope, device string, at int, kind string) {
	f.stamp++
	cur := f.provider[at]
	p := map[string]any{"context_uri": scope, "is_playing": false, "is_paused": true}
	switch kind {
	case "complete", "coverless":
		prev := append([]spotify.ConnectTrack(nil), f.provider[:at]...)
		next := append([]spotify.ConnectTrack(nil), f.provider[at+1:]...)
		if kind == "coverless" {
			for i := 0; i < min(3, len(next)); i++ {
				x := next[i]
				m := map[string]string{}
				for k, v := range x.Metadata {
					if k != "image_url" {
						m[k] = v
					}
				}
				x.Metadata = m
				next[i] = x
			}
		}
		p["prev_tracks"], p["next_tracks"] = prev, next
	case "wrong", "wrong-exact":
		if kind == "wrong" {
			cur.UID = ""
		} else {
			p["prev_tracks"] = f.provider[:at]
		}
		next := append([]spotify.ConnectTrack(nil), f.provider[:at]...)
		next = append(next, f.provider[at+1:]...)
		slices.Reverse(next)
		p["next_tracks"] = next
	case "empty":
		cur.UID = ""
	}
	p["track"] = cur
	raw, _ := json.Marshal(map[string]any{"active_device_id": device, "server_timestamp_ms": f.stamp, "player_state": p})
	f.a.art.original = activeOriginalArt{source: f.q[at].Album.PicURL, cover: f.a.art.art[regularCoverRequest(f.q[at].Album.PicURL, 640)], finished: true}
	f.a.connectEvent(spotify.ConnectEvent{Kind: "cluster", Data: raw})
}

// An actual gesture selects a provider occurrence; the provider then sends
// an incomplete current-only or wrong-order projection for several seconds.
// The previous verified title and real art/order stay read-only, before
// coherent source+occurrence+neighbors supersede the transitional view.
func TestCarouselVerifiedProjectionDuringSwipeHandoff(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		for _, gesture := range []struct {
			step int
			long bool
		}{{1, false}, {-1, false}, {1, true}, {-1, true}} {
			long, step := gesture.long, gesture.step
			t.Run(fmt.Sprintf("rtl=%v/step=%d/long=%v", rtl, step, long), func(t *testing.T) {
				f := newCarouselBridgeFixture(t)
				a := f.a
				const start = 3
				f.update(f.scope, "phone", start, "complete")
				if len(a.pl.Queue()) != 81 {
					t.Fatal("fixture must begin with 81 actual queue entries")
				}
				tt := ui.NewTesterWith(a.view, 1200, 768, ui.TesterOptions{RefreshHz: 30, Now: time.Unix(1000, 0), Preferences: ui.Preferences{ReduceMotion: true}})
				dir := float32(1)
				if rtl {
					tt.SetDirection(ui.RightToLeft)
					dir = -1
				}
				tt.Frame()
				tt.Advance(npSettle + time.Millisecond)
				tt.Frame()
				tt.SetPreferences(ui.Preferences{})
				tt.Frame()
				if _, ok := tt.Find("Verified eighty-one song queue"); !ok {
					t.Fatal("missing initial verified title")
				}
				title := func() {
					if _, ok := tt.Find("Verified eighty-one song queue"); !ok {
						t.Fatalf("verified heading vanished: live context %q", a.activeCollectionURI())
					}
				}
				home, ok := tt.Find(f.q[start].Name)
				if !ok {
					t.Fatal("current card missing")
				}
				x, y := home.X+home.W*.5, home.Y+home.H*.5
				side := home.H
				distance := side * .7
				if long {
					x += dir * float32(step) * 340
					distance = 720
				}
				tt.Press(x, y)
				for i := 1; i <= 5; i++ {
					tt.Advance(16 * time.Millisecond)
					tt.Move(x-dir*float32(step)*distance*float32(i)/5, y)
				}
				if !long {
					tt.Advance(160 * time.Millisecond)
				}
				tt.Release(x-dir*float32(step)*distance, y)
				tt.Frame()
				if len(a.connect.jobs) != 1 {
					t.Fatalf("gesture did not issue exactly one real command: %d", len(a.connect.jobs))
				}
				mem := a.coverCarousel.visual
				if mem == nil || mem.intent.n == 0 {
					t.Fatal("exact swipe target not captured before provider acknowledgment")
				}
				want := mem.intent.at(mem.intent.current)
				target := -1
				for i := range f.q {
					if previousOccurrence(f.q[i], *want) {
						target = i
						break
					}
				}
				if (step < 0 && target != start-1) || (step > 0 && !long && target != start+1) || (step > 0 && long && target-start < 4) {
					t.Fatalf("gesture chose %d; long=%v", target, long)
				}
				// Old-current heartbeat must not erase the selected occurrence.
				f.update(f.scope, "phone", start, "complete")
				tt.Frame()
				if a.coverCarousel.visual == nil || a.coverCarousel.visual.intent.n == 0 {
					t.Fatal("old-current heartbeat erased intent")
				}
				// Reproduce the bad live snapshot: actual new recording, no context,
				// no current UID, and no neighbors. Later, an incidental album with
				// a badly ordered suffix is still not an authoritative collection.
				f.update("", "phone", target, "empty")
				tt.Frame()
				if len(a.pl.Queue()) != 1 || a.pl.Current().UID != "" {
					t.Fatal("fixture did not expose current-only provider state")
				}
				title()
				tt.Advance(600 * time.Millisecond)
				tt.Frame()
				if !a.coverCarousel.visualReadOnly {
					t.Fatal("ambiguous handoff was made interactive")
				}
				for _, delta := range []int{-2, -1, 0, 1, 2} {
					box, found := tt.Find(f.q[target+delta].Name)
					if !found {
						t.Fatalf("actual observed neighbor %d disappeared during handoff", delta)
					}
					if delta != 0 && (box.X > home.X) != (float32(delta)*dir > 0) {
						t.Fatalf("neighbor %d on wrong physical side: %v", delta, box)
					}
				}
				// Sample the real exterior artwork pixels on both halfway-exposed
				// neighbors, not merely labels or empty placeholder shells.
				checkArt := func(delta int) {
					t.Helper()
					box, ok := tt.Find(f.q[target+delta].Name)
					if !ok {
						t.Fatalf("missing neighbor %d", delta)
					}
					im := tt.Image()
					want := f.color[target+delta]
					hits := 0
					rr := image.Rect(int(box.X), int(box.Y), int(box.X+box.W), int(box.Y+box.H)).Intersect(im.Bounds())
					for yy := rr.Min.Y + 5; yy < rr.Max.Y-5; yy += 3 {
						for xx := rr.Min.X + 5; xx < rr.Max.X-5; xx += 3 {
							p := im.RGBAAt(xx, yy)
							diff := func(v, w uint8) int {
								d := int(v) - int(w)
								if d < 0 {
									return -d
								}
								return d
							}
							if diff(p.R, want.R) < 65 && diff(p.G, want.G) < 65 && diff(p.B, want.B) < 65 {
								hits++
							}
						}
					}
					if hits < 30 {
						t.Fatalf("neighbor %d has no real cover pixels: %d", delta, hits)
					}
				}
				checkArt(-1)
				checkArt(1)
				beforeImages, _ := tt.SceneImages()
				tt.Advance(300 * time.Millisecond)
				tt.Frame()
				afterImages, _ := tt.SceneImages()
				knownImage := map[uint64]uint64{}
				for _, r := range beforeImages {
					knownImage[r.ID] = r.Version
				}
				for _, r := range afterImages {
					if r.Width >= 96 && r.Height >= 96 && !r.Canvas {
						if v, ok := knownImage[r.ID]; !ok || v != r.Version {
							t.Fatal("steady bridge uploaded new artwork resource")
						}
					}
				}
				tt.Advance(3 * time.Second)
				f.update(f.album, "phone", target, "wrong")
				tt.Frame()
				title()
				if len(a.pl.Queue()) != 84 {
					t.Fatalf("visual bridge altered wrong-order provider queue: %d", len(a.pl.Queue()))
				}
				checkArt(-1)
				checkArt(1)
				// A correct target occurrence with a normalized source
				// still does not prove a malformed incidental suffix.
				f.update(f.album, "phone", target, "wrong-exact")
				a.connect.mu.Lock()
				a.connect.clusterCollection, a.connect.clusterCollectionKnown = f.scope, true
				a.connect.mu.Unlock()
				tt.Frame()
				title()
				if !a.coverCarousel.visualReadOnly {
					t.Fatal("normalized title incorrectly unlocked a wrong-order projection")
				}
				left, _ := tt.Find(f.q[target-1].Name)
				jobs := len(a.connect.jobs)
				tt.ClickAt(left.X+left.W*.2, left.Y+left.H*.5)
				tt.Press(home.X+home.W*.5, y)
				tt.Move(home.X+home.W*.5-200*dir, y)
				tt.Release(home.X+home.W*.5-200*dir, y)
				if len(a.connect.jobs) != jobs || a.pl.Current().ID != f.q[target].ID || len(a.pl.Queue()) != 84 {
					t.Fatal("read-only projection allowed stale playback navigation")
				}
				tt.Advance(3 * time.Second)
				tt.Frame()
				title()
				// The actual source, exact UID and neighboring order recover, with
				// artwork metadata briefly absent on the right. Reuse only exact prior
				// track art, never append the retained preview to the live queue.
				f.update(f.scope, "phone", target, "coverless")
				tt.Frame()
				tt.Advance(500 * time.Millisecond)
				tt.Frame()
				title()
				if a.coverCarousel.visualReadOnly || !slices.EqualFunc(a.pl.Queue(), f.q[target:], previousOccurrence) {
					t.Fatalf("coherent actual queue did not replace bridge: readOnly=%v, q=%d", a.coverCarousel.visualReadOnly, len(a.pl.Queue()))
				}
				checkArt(-1)
				checkArt(1)
				if a.coverCarousel.visual == nil || a.coverCarousel.visual.verified.n > carouselBridgeSlots || a.coverCarousel.visual.intent.n != 0 {
					t.Fatal("retained projection not bounded, or pending intent leaked")
				}
				// Genuine different device/context must never borrow old playlist scope.
				f.update("", "other", target, "empty")
				tt.Frame()
				if _, ok := tt.Find("Verified eighty-one song queue"); ok || a.coverCarousel.visualReadOnly {
					t.Fatal("another device inherited prior visual context")
				}
			})
		}
	}
}
