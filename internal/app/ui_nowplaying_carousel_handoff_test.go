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

// The provider renumbers its current occurrence to zero on every confirmed
// skip; replacing that projection must not teleport the incoming card or
// restart its glide on a second snapshot of the same playing occurrence.
func TestCarouselConfirmedSkipHandoff(t *testing.T) {
	for _, scope := range []string{"spotify:album:actual", "spotify:playlist:actual"} {
		for _, rtl := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/RTL=%v", scope, rtl), func(t *testing.T) {
				a := testConnectApp(t)
				update := func(i int) {
					cluster := previousFixtureCluster("phone", scope, i, []int{i - 1})
					cluster.Player.Paused = true
					raw, err := json.Marshal(cluster)
					if err != nil {
						t.Fatal(err)
					}
					a.connectEvent(spotify.ConnectEvent{Kind: "cluster", Data: raw})
				}
				update(3)
				a.settings = defaultSettings()
				a.settings.Fog, a.settings.Smoke = false, false
				a.nowPlaying, a.npPane, a.settings.LyricsVisualizer = true, paneCarousel, coverCarouselMode
				tt := ui.NewTesterWith(a.view, 1200, 768, ui.TesterOptions{RefreshHz: 30, Preferences: ui.Preferences{ReduceMotion: true}, Now: time.Unix(1000, 0)})
				if rtl {
					tt.SetDirection(ui.RightToLeft)
				}
				tt.SetPreferences(ui.Preferences{ReduceMotion: true})
				tt.Advance(npSettle + time.Millisecond)
				tt.Frame()
				tt.SetPreferences(ui.Preferences{})
				tt.Frame()
				x := func(name string) float32 {
					r, ok := tt.Find(name)
					if !ok || r.W < 50 || r.H < 60 {
						t.Fatalf("missing cover %s (%v)", name, r)
					}
					return r.X + r.W*.5
				}
				home, start := x("Song 3"), x("Song 4")
				if carouselAbs(home-start) < 40 {
					t.Fatal("missing neighboring slot")
				}
				if err := tt.Click("Next"); err != nil {
					t.Fatal(err)
				}
				if len(a.connect.jobs) != 1 {
					t.Fatal("Next did not request the provider without replacing the queue")
				}
				update(4)
				tt.Frame()
				if got := x("Song 4"); carouselAbs(got-start) > 2 {
					t.Fatalf("provider skip jumps on first frame: %.2f -> %.2f (target %.2f)", start, got, home)
				}
				tt.Advance(120 * time.Millisecond)
				tt.Frame()
				mid := x("Song 4")
				if (mid-start)*(home-mid) <= 0 {
					t.Fatalf("no in-between pose %.2f -> %.2f -> %.2f", start, mid, home)
				}
				update(4)
				tt.Frame()
				if got := x("Song 4"); carouselAbs(got-mid) > 2 {
					t.Fatalf("repeat snapshot restarted animation at %.2f instead of %.2f", got, mid)
				}
				tt.Advance(440 * time.Millisecond)
				if got := x("Song 4"); carouselAbs(got-home) > 2 || len(a.pl.Queue()) != 6 {
					t.Fatalf("not settled on actual six-song projection: %.2f, target %.2f", got, home)
				}
			})
		}
	}
}

// The cover's lower edge used to have no hover response. The visual rises
// and returns through intermediate pixels, without moving its clickable
// footprint, changing the playing occurrence, or rebuilding at paint rate.
func TestCarouselHoverLiftAndReturn(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		t.Run(fmt.Sprint(rtl), func(t *testing.T) {
			a, q := carouselFixture(rtl)
			d := deepGlassColors(ui.Hex("#222d3b"), ui.Preferences{})
			im := image.NewRGBA(image.Rect(0, 0, 320, 320))
			draw.Draw(im, im.Bounds(), image.NewUniform(color.RGBA{248, 4, 202, 255}), image.Point{}, draw.Src)
			art := &artwork{bmp: ui.NewBitmap(im)}
			builds := 0
			tt := ui.NewTesterWith(func(c *ui.Context) {
				builds++
				order, at := a.pl.PlayOrder()
				a.coverCarouselStage(c, a.pl.Current(), art, d, 680, 250, a.pl.Queue(), order, at, true)
			}, 680, 290, ui.TesterOptions{RefreshHz: 180, Now: time.Unix(1000, 0)})
			if rtl {
				tt.SetDirection(ui.RightToLeft)
			}
			top := func() int {
				im := tt.Image()
				for y := 0; y < 180; y++ {
					p := im.RGBAAt(340, y)
					if p.R > 235 && p.G < 20 && p.B > 185 {
						return y
					}
				}
				t.Fatal("cover pixels missing")
				return -1
			}
			tt.Frame()
			tt.Move(12, 285)
			tt.Advance(time.Second)
			home := top()
			r, ok := tt.Find(q[3].Name)
			if !ok {
				t.Fatal("missing clickable cover")
			}
			tt.Move(r.X+r.W*.5, r.Y+r.H-2)
			first := top()
			if first != home {
				t.Fatalf("hover snapped immediately: %d -> %d", home, first)
			}
			startBuilds := builds
			tt.Advance(50 * time.Millisecond)
			mid := top()
			tt.Advance(420 * time.Millisecond)
			peak := top()
			if !(peak < mid && mid < home && home-peak <= carouselHoverMax+1) {
				t.Fatalf("no eased lift: %d, %d, %d", home, mid, peak)
			}
			if b, _ := tt.Find(q[3].Name); b != r {
				t.Fatalf("hover moved its own hit target: %v vs %v", r, b)
			}
			if builds > startBuilds+2 {
				t.Fatalf("hover rebuilt during animation: %d extra builds", builds-startBuilds)
			}
			tt.Move(12, 285)
			tt.Advance(50 * time.Millisecond)
			down := top()
			tt.Advance(420 * time.Millisecond)
			end := top()
			if !(peak < down && down < end && end == home) {
				t.Fatalf("no eased return: %d, %d, %d (rest %d)", peak, down, end, home)
			}
			tt.SetPreferences(ui.Preferences{ReduceMotion: true})
			tt.Move(r.X+r.W*.5, r.Y+r.H-2)
			tt.Advance(400 * time.Millisecond)
			if top() != home || tt.FramePending() || a.pl.Current().ID != q[3].ID {
				t.Fatal("reduced motion or settled hover changed position/playback or kept requesting work")
			}
		})
	}
}

// A neighbor's known cover should not drop to a music-note placeholder if
// a later track snapshot arrives with its image URL briefly missing.
func TestCarouselLateCoverContinuity(t *testing.T) {
	a, q := carouselFixture(false)
	d := deepGlassColors(ui.Hex("#222d3b"), ui.Preferences{})
	src := q[4].Album.PicURL
	im := image.NewRGBA(image.Rect(0, 0, 192, 192))
	draw.Draw(im, im.Bounds(), image.NewUniform(color.RGBA{250, 3, 200, 255}), image.Point{}, draw.Src)
	for _, n := range []int{320, 480, 640} {
		a.art.art[regularCoverRequest(src, n)] = &artwork{bmp: ui.NewBitmap(im)}
	}
	tt := ui.NewTesterWith(func(c *ui.Context) {
		order, at := a.pl.PlayOrder()
		a.coverCarouselStage(c, a.pl.Current(), nil, d, 680, 160, a.pl.Queue(), order, at, true)
	}, 680, 190, ui.TesterOptions{RefreshHz: 180, Now: time.Unix(1000, 0)})
	count := func() int {
		im := tt.Image()
		n := 0
		for y := 5; y < 183; y += 3 {
			for x := 20; x < 660; x += 3 {
				p := im.RGBAAt(x, y)
				if p.R > 160 && p.G < 55 && p.B > 125 {
					n++
				}
			}
		}
		return n
	}
	tt.Frame()
	before := count()
	if before < 150 {
		t.Fatalf("fixture not exposed before skip: %d", before)
	}
	a.pl.Queue()[4].Album.PicURL = ""
	a.pl.Next()
	tt.Frame()
	if c := count(); c < before/2 {
		t.Fatalf("known incoming artwork disappeared during skip: %d -> %d colored samples", before, c)
	}
	tt.Advance(170 * time.Millisecond)
	if c := count(); c < before/2 {
		t.Fatal("cover went blank during glide")
	}
	a.pl.Queue()[4].Album.PicURL = src
	tt.Frame()
	tt.Advance(time.Second)
	if count() < before || a.pl.Current().ID != q[4].ID {
		t.Fatal("failed to settle with the correct cover")
	}
}
