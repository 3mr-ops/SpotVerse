package app

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// The exact production stage, real queue identity, and a synthetic pointer
// clock. A long drag traverses the old seven-card window while the stage
// retains capture. Both directions must follow the pointer, move across
// multiple songs, and ease from the released pose to the actual selection.
func TestCoverCarouselLongSwipeContinuity(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		for _, step := range []int{1, -1} {
			t.Run(fmt.Sprintf("%s/%d", lang, step), func(t *testing.T) {
				a, q := carouselFixture(lang == "ar")
				d := deepGlassColors(ui.Hex("#262f45"), ui.Preferences{})
				builds := 0
				tt := ui.NewTesterWith(func(c *ui.Context) {
					builds++
					order, at := a.pl.PlayOrder()
					a.coverCarouselStage(c, a.pl.Current(), a.nowPlayingCover(a.pl.Current().Album.PicURL), d, 680, 160, a.pl.Queue(), order, at, true)
				}, 680, 200, ui.TesterOptions{RefreshHz: 180, Now: time.Unix(1000, 0)})
				dir := float32(1)
				if lang == "ar" {
					tt.SetDirection(ui.RightToLeft)
					dir = -1
				}
				tt.Frame()
				const x, y = float32(340), float32(95)
				dx := -dir * float32(step) * 230
				tt.Press(x, y)
				prev := float32(3)
				for i := 1; i <= 5; i++ {
					tt.Advance(16 * time.Millisecond)
					tt.Move(x+float32(i)*dx/5, y)
					got := a.coverCarousel.center
					want := float32(3) + float32(step)*float32(i)*230/5/(160*.7)
					if carouselAbs(got-want) > .06 || (got-prev)*float32(step) < 0 {
						t.Fatalf("drag not following stable stage: got %.3f want %.3f prev %.3f", got, want, prev)
					}
					prev = got
				}
				// No early playback while the finger is down.
				if a.pl.Current().ID != q[3].ID {
					t.Fatal("selected while dragging")
				}
				tt.Release(x+dx, y)
				target := 3 + step*5
				selected := carouselWrap(target, len(q))
				if a.pl.Current().ID != q[selected].ID {
					t.Fatalf("flick chose %s, want slot %d", a.pl.Current().ID, target)
				}
				if carouselAbs(a.coverCarousel.center-prev) > .15 {
					t.Fatalf("released pose snapped %.3f -> %.3f", prev, a.coverCarousel.center)
				}
				start := builds
				prev = a.coverCarousel.center
				for range 40 {
					tt.Advance(10 * time.Millisecond)
					now := a.coverCarousel.center
					if (now-prev)*float32(step) < -.001 || (now-float32(target))*float32(step) > .001 {
						t.Fatalf("release reversed or overshot %.3f -> %.3f goal %d", prev, now, target)
					}
					prev = now
				}
				if builds-start > 40 {
					t.Fatalf("settle rebuilt faster than target cadence: %d", builds-start)
				}
				tt.Advance(300 * time.Millisecond)
				box, ok := tt.Find(q[selected].Name)
				if !ok || carouselAbs(a.coverCarousel.center-float32(target)) > .002 || carouselAbs(box.X+box.W/2-340) > 3 {
					t.Fatalf("did not settle at actual song: %+v pos %.3f", box, a.coverCarousel.center)
				}
				n := builds
				tt.Advance(time.Second)
				if tt.FramePending() || builds != n {
					t.Fatal("gesture kept scheduling after settle")
				}
			})
		}
	}
}

// A slow one-slot drag and a horizontal trackpad gesture share the same
// position/velocity path. The Idle packet discovers the single selected song,
// with no endless skipping from lingering OS momentum.
func TestCoverCarouselTouchpadAndReducedSwipe(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		t.Run(fmt.Sprint(rtl), func(t *testing.T) {
			a, q := carouselFixture(rtl)
			d := deepGlassColors(ui.Hex("#262f45"), ui.Preferences{})
			tt := ui.NewTesterWith(func(c *ui.Context) {
				order, at := a.pl.PlayOrder()
				a.coverCarouselStage(c, a.pl.Current(), a.nowPlayingCover(a.pl.Current().Album.PicURL), d, 680, 160, a.pl.Queue(), order, at, true)
			}, 680, 200, ui.TesterOptions{RefreshHz: 180, Now: time.Unix(1000, 0)})
			dir := float32(1)
			if rtl {
				tt.SetDirection(ui.RightToLeft)
				dir = -1
			}
			tt.Frame()
			for range 6 {
				tt.Advance(16 * time.Millisecond)
				tt.Scroll(340, 95, dir*22, 0)
			}
			if a.pl.Current().ID != q[3].ID || a.coverCarousel.center < 4 {
				t.Fatalf("scroll didn't track before commit: %.2f", a.coverCarousel.center)
			}
			tt.Advance(900 * time.Millisecond)
			if a.pl.Current().ID != q[6].ID || carouselAbs(a.coverCarousel.center-6) > .01 {
				t.Fatalf("scroll selected %s, center %.3f", a.pl.Current().ID, a.coverCarousel.center)
			}
			tt.SetPreferences(ui.Preferences{ReduceMotion: true})
			tt.Press(340, 95)
			tt.Advance(16 * time.Millisecond)
			tt.Move(340+dir*90, 95)
			if carouselAbs(a.coverCarousel.center-6) > .001 {
				t.Fatal("reduced motion dragged the visuals")
			}
			tt.Release(340+dir*90, 95)
			tt.Frame()
			if a.pl.Current().ID != q[5].ID || carouselAbs(a.coverCarousel.center-5) > .001 {
				t.Fatal("reduced motion did not choose exactly one slot")
			}
			tt.Advance(time.Second)
			if tt.FramePending() {
				t.Fatal("reduced motion scheduled lingering animation")
			}
		})
	}
}
