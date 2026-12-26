package app

import (
	"fmt"
	"image"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/l10n"
	"vinyl/internal/lyrics"
	"vinyl/internal/player"
	"vinyl/internal/spotify"
)

// Clicking the actual transport within album and playlist playback keeps
// confirmed cases visible while the next renditions are unavailable. Real
// queue edges stay empty. The fixture injects cursor changes, not audio.
func TestJewelCaseTransportDelayedCoverContinuity(t *testing.T) {
	t.Cleanup(player.SetLyricsFetcherForTest(func(spotify.Track) []lyrics.Line { return nil }))
	for _, lang := range []string{"en", "ar"} {
		for _, playlist := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/playlist-%t", lang, playlist), func(t *testing.T) {
				testLanguage(t, lang)
				a, q := jewelFixture(lang == "ar")
				a.npPane, a.settings.LyricsVisualizer = paneQueue, jewelCaseMode
				a.settings.LyricsTheme = "dark" // constant backdrop isolates shell coverage
				q = slices.Clone(q[:7])
				order := make([]int, len(q))
				// Unsupported synthetic URI scheme: the fixture cannot fetch media.
				for i := range q {
					order[i] = i
					q[i].UID = fmt.Sprintf("occurrence-%d", i)
					q[i].Album.PicURL = "fixture:one-album-cover"
					if playlist {
						q[i].Album.PicURL = fmt.Sprintf("fixture:playlist-cover-%d", i)
					}
				}
				id := q[0].Album.ID
				if playlist {
					id = jewelTestPlaylistID
				}
				collection := &spotify.Playlist{ID: id, Name: "Fixture collection", Tracks: q}
				a.playlists[id], a.playingFrom = collection, id
				a.art = newArtCache(func(func()) {})
				a.art.sem = make(chan struct{}) // local hand-controlled load completion
				print := &artwork{bmp: jewelDamageTestArt(), tint: ui.Hex("#6377ac")}
				sizes := []int{48, 64, 96, 128, 160, 192, 240, 256, 320, 400, 480, 600, 640}
				cache := func(url string, ready bool) {
					for _, sz := range sizes {
						k := regularCoverRequest(url, sz)
						if ready {
							a.art.art[k] = print
							delete(a.art.busy, k)
						} else {
							delete(a.art.art, k)
							a.art.busy[k] = true
						}
					}
				}
				at, delta, button := 3, -1, "Previous"
				if playlist {
					at, delta, button = 2, 1, "Next"
				}
				for i := 0; i < len(q); i++ {
					cache(q[i].Album.PicURL, true)
				}
				setCursor := func() { a.pl.Restore(player.Session{Queue: q, Order: order, At: at}) }
				setCursor()
				moves := 0
				a.pl.Control = func(kind string, _ any) bool {
					if kind == "skip_prev" && delta < 0 || kind == "skip_next" && delta > 0 {
						moves++
						for i := range q {
							cache(q[i].Album.PicURL, false)
						}
						at += delta
						setCursor()
					}
					return true
				}
				v := ui.NewTesterWith(a.view, 1440, 840, ui.TesterOptions{Dark: true, RefreshHz: 90, Preferences: ui.Preferences{ReduceMotion: lang == "ar"}})
				if lang == "ar" {
					v.SetDirection(ui.RightToLeft)
				}
				v.Advance(time.Second)
				v.Frame()
				box, ok := v.Find(l10n.T("CD case"))
				if !ok {
					t.Fatal("missing CD case before skip")
				}
				click(t, v, l10n.T(button))
				v.Frame()
				if moves != 1 || a.pl.Current().UID != q[at].UID || a.activeCollectionURI() != id {
					t.Fatal("wrong skip or playing context")
				}
				// Even a slow rendition must not make a confirmed physical case
				// vanish. This includes a brand-new far edge, outside the old five.
				v.Advance(1550 * time.Millisecond)
				v.Frame()
				after, _ := v.Find(l10n.T("CD case"))
				if after != box {
					t.Fatalf("case moved on skip: %v -> %v", box, after)
				}
				expected := v.Image()
				pixels := append([]byte(nil), expected.Pix...)
				near, far := at+delta, at+2*delta
				nearURL, farURL := q[near].Album.PicURL, q[far].Album.PicURL
				q[near].Album.PicURL, q[far].Album.PicURL = "", ""
				v.Frame()
				// The collection can list genuine tracks before their cover URLs
				// arrive. Even then a record must occupy each confirmed slot.
				noMetadata := append([]byte(nil), v.Image().Pix...)
				if delta > 0 {
					a.pl.Restore(player.Session{Queue: q[:at+1], Order: order[:at+1], At: at})
				} else {
					a.pl.Restore(player.Session{Queue: q[at:], Order: order[:len(q)-at], At: 0})
				}
				v.Frame()
				absent := v.Image()
				roi := image.Rect(int(box.X)-80, int(box.Y+box.H)+3, int(box.X+box.W)+70, int(box.Y+box.H)+110)
				if delta < 0 {
					roi = image.Rect(int(box.X)-80, int(box.Y)-120, int(box.X+box.W)+70, int(box.Y)-3)
				}
				roi = roi.Intersect(absent.Bounds())
				changed, pendingMetadata := 0, 0
				for y := roi.Min.Y; y < roi.Max.Y; y++ {
					for x := roi.Min.X; x < roi.Max.X; x++ {
						i := absent.PixOffset(x, y)
						if pixels[i] != absent.Pix[i] || pixels[i+1] != absent.Pix[i+1] || pixels[i+2] != absent.Pix[i+2] {
							changed++
						}
						if noMetadata[i] != absent.Pix[i] || noMetadata[i+1] != absent.Pix[i+1] || noMetadata[i+2] != absent.Pix[i+2] {
							pendingMetadata++
						}
					}
				}
				if changed < 500 {
					t.Fatalf("confirmed neighboring cases disappeared while art loaded: only %d covered pixels vs genuinely empty slots", changed)
				}
				if pendingMetadata < 500 {
					t.Fatalf("confirmed neighboring cases with delayed metadata disappeared: %d covered pixels", pendingMetadata)
				}
				q[near].Album.PicURL, q[far].Album.PicURL = nearURL, farURL
				setCursor()
				for i := range q {
					cache(q[i].Album.PicURL, true)
				}
				v.Frame()
				v.Advance(300 * time.Millisecond)
				v.Frame()
				if got, cur := a.pl.PlayOrder(); !slices.Equal(got, order) || cur != at || len(a.pl.Queue()) != len(q) {
					t.Fatal("visualization modified playback order")
				}
				if a.jewelBook(a.pl.Current()).collection != collection {
					t.Fatal("visualization switched playback collection")
				}
			})
		}
	}
}

// During a real in-flight decode a painted disc doesn't go neutral at the
// short no-request fallback deadline. Failure drops the old print normally.
func TestJewelCaseDelayedDiscCompletion(t *testing.T) {
	a, _ := jewelPerfFixture()
	a.art.sem = make(chan struct{})
	r := ui.Rect{W: 160, H: 160}
	old := &artwork{bmp: jewelDamageTestArt()}
	replacement := &artwork{bmp: jewelDamageTestArt()}
	source := "fixture:first"
	art := old
	var state jewelDiscMotion
	v := ui.NewTesterWith(func(c *ui.Context) {
		ui.Box(c).Fill().Draw(func(p *ui.Painter, _ ui.Rect) {
			a.paintJewelDiscMotion(p, r, source, art, jewelNeutralMaterial, false, &state)
		})
	}, 160, 160, ui.TesterOptions{RefreshHz: 90})
	source, art = "fixture:slow", nil
	key := regularCoverRequest(source, artPixels(r.W, 1))
	a.art.busy[key] = true
	v.Frame()
	v.Advance(1700 * time.Millisecond)
	v.Frame()
	if state.shown != old.bmp {
		t.Fatal("disc print vanished while the exact replacement was still loading")
	}
	delete(a.art.busy, key)
	art = replacement
	v.Frame()
	v.Advance(jewelDissolve + 40*time.Millisecond)
	v.Frame()
	if state.shown != replacement.bmp || state.old != nil {
		t.Fatal("completed replacement did not settle cleanly")
	}
	source, art = "fixture:failed", &artwork{failed: true}
	v.Frame()
	v.Advance(jewelDissolve + 40*time.Millisecond)
	v.Frame()
	if state.shown != nil || state.old != nil {
		t.Fatal("failed art retained the last track indefinitely")
	}
}

// An acknowledged provider skip retains confirmed history before the next
// cluster arrives, but never borrows history from another device, scope or
// occurrence, or inserts those records into the live queue.
func TestJewelCaseLocalConnectHandoffHistory(t *testing.T) {
	a, q := jewelHistoryFixture()
	s := a.connect
	s.localCollection = jewelTestPlaylistID
	s.cluster.Player.ContextURI = jewelTestPlaylistID
	a.pl.Cue(q[3:])
	unchanged := func() {
		order, at := a.pl.PlayOrder()
		if at != 0 || len(order) != 2 || len(a.pl.Queue()) != 2 || a.pl.Current().UID != q[3].UID {
			t.Fatal("visual bridge modified provider queue")
		}
	}
	check := func(prev [2]string) {
		t.Helper()
		got := a.jewelStackCoverURLs(a.pl.Current())
		if got[0] != prev[0] || got[1] != prev[1] {
			t.Fatalf("history %v; want %v", got[:2], prev)
		}
	}
	check([2]string{q[2].Album.PicURL, q[1].Album.PicURL})
	unchanged()
	oldUID := s.cluster.Player.Next[0].UID
	s.cluster.Player.Next[0].UID = "different-repeat"
	check([2]string{})
	s.cluster.Player.Next[0].UID = oldUID
	s.localCollection = "spotify:playlist:another"
	check([2]string{})
	s.localCollection = jewelTestPlaylistID
	s.cluster.Active = "elsewhere"
	check([2]string{})
	s.cluster.Active = s.client.ID
	s.previousCoversBlocked = true
	check([2]string{})
	s.previousCoversBlocked = false
	a.pl.Cue(q[1:])
	check([2]string{q[0].Album.PicURL, ""})
}

// When an image is evicted or requested at a new size, artwork follows
// its exact URL between the center and neighbor slots, not the old slot.
func TestJewelCaseVisiblePrintIdentity(t *testing.T) {
	var visible jewelVisiblePrints
	first, next, far := jewelDamageTestArt(), jewelDamageTestArt(), jewelDamageTestArt()
	stack := jewelStack{urls: [4]string{"", "", "next", "far"}, bitmaps: [4]*ui.Bitmap{nil, nil, next, far}}
	visible.handoff("first", &artwork{bmp: first}, &stack)
	stack = jewelStack{urls: [4]string{"first", "", "far", "unknown"}}
	got := visible.handoff("next", nil, &stack)
	if bitmap(got) != next || stack.bitmaps != [4]*ui.Bitmap{first, nil, far, nil} {
		t.Fatal("swap used the wrong print or lost a visible print")
	}
	stack = jewelStack{}
	if visible.handoff("unrelated", nil, &stack) != nil || visible != (jewelVisiblePrints{}) {
		t.Fatal("unrelated queue retained old artwork")
	}
}

// Extract just the URLs for the existing play-order and provider-history
// tests. Empty URLs are not proof that the occurrence itself is absent.
func jewelStackURLs(q []spotify.Track, order []int, at int, _ string) [4]string {
	return jewelStackQueueSlots(q, order, at).urls
}

func (a *app) jewelStackCoverURLs(tr *spotify.Track) [4]string {
	return a.jewelStackSlots(tr).urls
}
