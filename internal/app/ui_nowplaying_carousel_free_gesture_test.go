package app

import (
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/spotify"
)

// Historical covers may be non-actionable, but their real visible surfaces
// still respond to hover on either physical side. A provider cannot select
// deeper history by recreating its queue.
func TestCarouselHistoricalHoverBothSides(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		t.Run(fmt.Sprint(rtl), func(t *testing.T) {
			a := testConnectApp(t)
			a.art.sem = make(chan struct{})
			cluster := previousFixtureCluster("phone", "spotify:playlist:actual", 4, []int{1, 2, 3})
			cluster.Player.Paused = true
			cluster.Player.Track.Metadata["artist_name"] = "Fixture"
			for i := range cluster.Player.Prev {
				cluster.Player.Prev[i].Metadata["artist_name"] = "Fixture"
			}
			for i := range cluster.Player.Next {
				cluster.Player.Next[i].Metadata["artist_name"] = "Fixture"
			}
			data, _ := json.Marshal(cluster)
			a.connectEvent(spotify.ConnectEvent{Kind: "cluster", Data: data})
			// Each slot has a different solid texture, and an exposed side can be
			// sampled independently of the overlapping nearer cover.
			for i := 1; i <= 9; i++ {
				im := image.NewRGBA(image.Rect(0, 0, 320, 320))
				c := color.RGBA{16, 184, 66, 255}
				if i == 2 || i == 6 {
					c = color.RGBA{246, 2, 220, 255}
				}
				draw.Draw(im, im.Bounds(), image.NewUniform(c), image.Point{}, draw.Src)
				cover := &artwork{bmp: ui.NewBitmap(im)}
				for _, size := range []int{320, 480, 640} {
					a.art.art[regularCoverRequest(fmt.Sprintf("synthetic:prior-%d", i), size)] = cover
				}
			}
			d := deepGlassColors(ui.Hex("#222d3b"), ui.Preferences{})
			builds := 0
			tt := ui.NewTesterWith(func(c *ui.Context) {
				builds++
				order, at := a.pl.PlayOrder()
				a.coverCarouselStage(c, a.pl.Current(), nil, d, 780, 240, a.pl.Queue(), order, at, true)
			}, 780, 280, ui.TesterOptions{RefreshHz: 180, Now: time.Unix(1000, 0)})
			if rtl {
				tt.SetDirection(ui.RightToLeft)
			}
			dir := float32(1)
			if rtl {
				dir = -1
			}
			tt.Frame()
			previous := a.carouselProviderPrevious(a.pl.Current())
			for _, slot := range []int{-2, 2} {
				// Find an exposed pixel geometrically assigned to this near-depth
				// card and sample its actual magenta top edge.
				pose := carouselGeometry(float32(slot)*dir, 240)
				sx := float32(390) + pose.x
				sign := float32(1)
				if sx < 390 {
					sign = -1
				}
				x, y := sx+sign*240*pose.scale*.25, float32(135)
				if v, ok := carouselHit(0, len(a.pl.Queue()), 780, 240, dir, x, y, true, &previous); !ok || v != slot {
					t.Fatalf("fixture point assigned to %d (want %d)", v, slot)
				}
				tt.Move(8, 275)
				tt.Advance(500 * time.Millisecond)
				top := func() int {
					im := tt.Image()
					for yy := 2; yy < 180; yy++ {
						p := im.RGBAAt(int(x), yy)
						if p.R > 130 && p.G < 70 && p.B > 110 {
							return yy
						}
					}
					t.Fatalf("cover %d pixels not exposed", slot)
					return -1
				}
				home := top()
				tt.Move(x, y)
				first := top()
				if first != home {
					t.Fatalf("hover snapped at %d: %d->%d", slot, home, first)
				}
				count := builds
				tt.Advance(70 * time.Millisecond)
				mid := top()
				tt.Advance(450 * time.Millisecond)
				up := top()
				if !(up < mid && mid < home && home-up <= carouselHoverMax+2) {
					t.Fatalf("slot %d did not ease up: %d %d %d", slot, home, mid, up)
				}
				if builds > count+2 {
					t.Fatal("hover caused animation-rate semantic rebuilds")
				}
				tt.Move(8, 275)
				tt.Advance(500 * time.Millisecond)
				if top() != home {
					t.Fatal("hover return drifted")
				}
			}
			// The historical (-2) slot rises visually, but still must not start a
			// blind multi-skip or alter Spotify's queue.
			pose := carouselGeometry(-2*dir, 240)
			x := float32(390) + pose.x - dir*240*pose.scale*.25
			jobs := len(a.connect.jobs)
			tt.ClickAt(x, 135)
			if len(a.connect.jobs) != jobs || a.pl.Current().ID != "s4" {
				t.Fatal("non-actionable history became a playback command")
			}
			tt.SetPreferences(ui.Preferences{ReduceMotion: true})
			tt.Move(x, 135)
			tt.Advance(time.Second)
			if tt.FramePending() {
				t.Fatal("reduced motion left hover work pending")
			}
		})
	}
}

// A provider heartbeat rebuilds the slice even if its real occurrences did
// not change. It must not drop a drag in either direction. A real scope
// change must still invalidate the gesture.
func TestCarouselGestureSurvivesIdenticalProviderSnapshot(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		for _, step := range []int{-1, 1} {
			t.Run(fmt.Sprintf("%v/%d", rtl, step), func(t *testing.T) {
				a := testConnectApp(t)
				a.art.sem = make(chan struct{})
				update := func(scope string) {
					cluster := previousFixtureCluster("phone", scope, 4, []int{1, 2, 3})
					cluster.Player.Paused = true
					cluster.Player.Track.Metadata["artist_name"] = "Fixture"
					for i := range cluster.Player.Prev {
						cluster.Player.Prev[i].Metadata["artist_name"] = "Fixture"
					}
					for i := range cluster.Player.Next {
						cluster.Player.Next[i].Metadata["artist_name"] = "Fixture"
					}
					data, _ := json.Marshal(cluster)
					a.connectEvent(spotify.ConnectEvent{Kind: "cluster", Data: data})
				}
				update("spotify:playlist:actual")
				d := deepGlassColors(ui.Hex("#222d3b"), ui.Preferences{})
				tt := ui.NewTesterWith(func(c *ui.Context) {
					order, at := a.pl.PlayOrder()
					a.coverCarouselStage(c, a.pl.Current(), nil, d, 780, 160, a.pl.Queue(), order, at, true)
				}, 780, 200, ui.TesterOptions{RefreshHz: 180, Now: time.Unix(1000, 0)})
				dir := float32(1)
				if rtl {
					tt.SetDirection(ui.RightToLeft)
					dir = -1
				}
				tt.Frame()
				x := float32(390) + float32(step)*dir*150
				tt.Press(x, 95)
				tt.Advance(40 * time.Millisecond)
				tt.Move(x-float32(step)*dir*105, 95)
				before := a.coverCarousel.center
				if before*float32(step) < .8 {
					t.Fatalf("side-card grab did not move %f", before)
				}
				for i := 1; i <= 3; i++ {
					update("spotify:playlist:actual")
					tt.Frame()
					if !a.coverCarousel.pressed || carouselAbs(a.coverCarousel.center-before) > .01 {
						t.Fatalf("same snapshot lost grab %.3f->%.3f", before, a.coverCarousel.center)
					}
					tt.Advance(25 * time.Millisecond)
					tt.Move(x-float32(step)*dir*(105+float32(i)*48), 95)
					if (a.coverCarousel.center-before)*float32(step) < .2 {
						t.Fatal("drag stopped after heartbeat")
					}
					before = a.coverCarousel.center
				}
				if carouselAbs(before) < 2.1 || len(a.connect.jobs) != 0 {
					t.Fatal("drag did not browse multiple real entries without early changing playback")
				}
				tt.Release(x-float32(step)*dir*249, 95)
				if len(a.connect.jobs) != 1 {
					t.Fatal("expected exactly one actionable provider selection")
				}
				tt.Advance(1600 * time.Millisecond)
				if a.pl.Current().ID != "s4" || carouselAbs(a.coverCarousel.center) > .005 {
					t.Fatal("unconfirmed provider target did not settle back to actual playback")
				}
				tt.Press(390, 95)
				tt.Move(330, 95)
				jobs := len(a.connect.jobs)
				update("spotify:playlist:different")
				tt.Frame()
				tt.Release(250, 95)
				if len(a.connect.jobs) != jobs {
					t.Fatal("source change allowed stale gesture selection")
				}
			})
		}
	}
}

// Long slow dragging traverses four or more distinct real tracks and
// reversing at a boundary responds on the very next sample.
func TestCarouselFreeSlowDragAndReversal(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		for _, step := range []int{-1, 1} {
			t.Run(fmt.Sprintf("%v/%d", rtl, step), func(t *testing.T) {
				a, q := carouselFixture(rtl)
				d := deepGlassColors(ui.Hex("#222d3b"), ui.Preferences{})
				tt := ui.NewTesterWith(func(c *ui.Context) {
					order, at := a.pl.PlayOrder()
					a.coverCarouselStage(c, a.pl.Current(), nil, d, 1000, 120, a.pl.Queue(), order, at, true)
				}, 1000, 160, ui.TesterOptions{RefreshHz: 180, Now: time.Unix(1000, 0)})
				dir := float32(1)
				if rtl {
					tt.SetDirection(ui.RightToLeft)
					dir = -1
				}
				tt.Frame()
				x := float32(500) + float32(step)*dir*95
				dist := float32(step) * dir
				tt.Press(x, 75)
				for i := 1; i <= 5; i++ {
					tt.Advance(70 * time.Millisecond)
					tt.Move(x-dist*float32(i)*72, 75)
				}
				before := a.coverCarousel.center
				if (before-3)*float32(step) < 4.2 {
					t.Fatalf("drag was capped at a few cards: %.3f", before)
				}
				// Pause removes fling velocity; settle at the exact closest real slot.
				tt.Advance(200 * time.Millisecond)
				tt.Release(x-dist*360, 75)
				want := int(float32(3) + float32(step)*4)
				if a.pl.Current().ID != q[carouselWrap(want, len(q))].ID {
					t.Fatalf("slow drag chose %s not real slot %d", a.pl.Current().ID, want)
				}
				tt.Advance(620 * time.Millisecond)
				if carouselAbs(a.coverCarousel.center-float32(want)) > .005 {
					t.Fatal("did not settle at nearest real cover")
				}
				// Sample a reversal immediately after overshooting the physical bound.
				// Keep the pointer within the wider tester window.
				start := float32(870)
				if dist < 0 {
					start = 130
				}
				tt.Press(start, 75)
				tt.Advance(20 * time.Millisecond)
				tt.Move(start-dist*700, 75)
				edge := a.coverCarousel.center
				tt.Advance(10 * time.Millisecond)
				tt.Move(start-dist*685, 75)
				if (edge-a.coverCarousel.center)*float32(step) < .10 {
					t.Fatal("reverse had invisible overscroll debt")
				}
				released := a.coverCarousel.center
				tt.Release(start-dist*685, 75)
				if (float32(a.coverCarousel.releaseGoal)-released)*float32(step) > -.5 {
					t.Fatalf("last reversal ignored: released %.3f, goal %d", released, a.coverCarousel.releaseGoal)
				}
				tt.Advance(700 * time.Millisecond)
				if tt.FramePending() {
					t.Fatal("settled reverse kept requesting animation")
				}
			})
		}
	}
}
