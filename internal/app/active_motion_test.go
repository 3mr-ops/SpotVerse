package app

import (
	"crypto/sha256"
	"fmt"
	"image"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/spotify"
)

// The Tester runs the app's real software painter on a simulated display, not
// the Windows compositor. Count changed images in the target region after
// Advance only; forcing Frame in this loop would hide the old rate limits.
func sampleActiveMotion(t *testing.T, v *ui.Tester, hz int, observe time.Duration, roi image.Rectangle, clock func(time.Duration)) {
	t.Helper()
	frame := time.Second / time.Duration(hz)
	n := int(observe * time.Duration(hz) / time.Second)
	hash := func() [32]byte {
		im := v.Image()
		if roi.Empty() {
			return sha256.Sum256(im.Pix)
		}
		r := roi.Intersect(im.Bounds())
		if r != roi {
			t.Fatalf("motion ROI %v outside frame %v", roi, im.Bounds())
		}
		h := sha256.New()
		for y := r.Min.Y; y < r.Max.Y; y++ {
			i := im.PixOffset(r.Min.X, y)
			_, _ = h.Write(im.Pix[i : i+4*r.Dx()])
		}
		var result [32]byte
		copy(result[:], h.Sum(nil))
		return result
	}
	previous := hash()
	changed := 0
	for i := 1; i <= n; i++ {
		if clock != nil {
			clock(time.Duration(i) * frame)
		}
		v.Advance(frame)
		next := hash()
		if next != previous {
			changed++
		}
		previous = next
	}
	// 90/120 Hz use every refresh; 180 Hz can use every other. One sample of
	// slack is for the phase at the start/end of a finite synthetic window,
	// not for a sustained lower rate. The former 60/24Hz limits fail this.
	want := n
	if hz == 180 {
		want = n / 2
	}
	if changed < want-1 || changed > want+1 {
		t.Fatalf("%d changed motion samples in %d refreshes at simulated %dHz; want %d (+/- boundary sample)", changed, n, hz, want)
	}
	t.Logf("%d changed motion samples / %d refreshes at simulated %dHz (not actual display FPS)", changed, n, hz)
}

func TestActivePaintCoverCadence(t *testing.T) {
	for _, style := range []string{"cassette", "turntable", "vinyl", "disc", "pixel-deck"} {
		for _, hz := range []int{90, 120, 180} {
			t.Run(fmt.Sprintf("%s/%dHz", style, hz), func(t *testing.T) {
				a := newTestApp()
				a.settings = defaultSettings()
				a.nowPlaying = true
				a.pl.Cue([]spotify.Track{{ID: "active-motion-fixture", Name: "Synthetic motion", Duration: 180000}})
				out := &momentFixtureOutput{playing: true, at: 12 * time.Second}
				a.pl.AttachFixtureOutput(out)
				art := folderStackSyntheticBitmap(1)
				side := 160
				if style == "pixel-deck" {
					side = 272
				}
				builds := 0
				v := ui.NewTesterWith(func(c *ui.Context) {
					builds++
					c.Root().Background(ui.Hex("#1b1e26"))
					a.pal = paletteFor(c.Theme())
					if style == "pixel-deck" {
						a.pixelDeckPlatter(c, float32(side), art, white, ui.Hex("#999999"))
					} else {
						ui.Box(c).Size(float32(side), float32(side)).Children(func() {
							a.styledCover(c, style, art, float32(side), 1, true)
						})
					}
				}, side, side, ui.TesterOptions{Dark: true, RefreshHz: float32(hz), Now: time.Unix(700, 0)})
				// Warm retained images/tint/tonearm, then change only playback
				// time, not the view or other animations, during the sample.
				v.Advance(650 * time.Millisecond)
				base, before := out.at, builds
				sampleActiveMotion(t, v, hz, 200*time.Millisecond, image.Rectangle{}, func(d time.Duration) { out.at = base + d })
				if builds != before {
					t.Fatalf("active cover rebuilt the view %d times", builds-before)
				}
				if hz == 180 {
					// Existing lifecycle tests cover pause/seek/reduced motion
					// at 60. Recheck the new high-rate painter when hidden.
					v.SetWindowHidden(true)
					v.Advance(50 * time.Millisecond)
					hidden := sha256.Sum256(v.Image().Pix)
					hiddenBuilds := builds
					out.at += 200 * time.Millisecond
					v.Advance(200 * time.Millisecond)
					if builds != hiddenBuilds || sha256.Sum256(v.Image().Pix) != hidden {
						t.Fatal("hidden cover kept changing")
					}
					v.SetWindowHidden(false)
					v.SetPreferences(ui.Preferences{ReduceMotion: true})
					v.Advance(100 * time.Millisecond)
					still := sha256.Sum256(v.Image().Pix)
					out.at += 200 * time.Millisecond
					v.Advance(200 * time.Millisecond)
					if v.FramePending() || sha256.Sum256(v.Image().Pix) != still || !a.pl.Playing() {
						t.Fatal("Reduce Motion kept spinning or changed playback")
					}
				}
			})
		}
	}
}

func TestActivePaintThemeAndShimmerCadence(t *testing.T) {
	for _, hz := range []int{90, 120, 180} {
		t.Run(fmt.Sprintf("theme/%dHz", hz), func(t *testing.T) {
			// Use a wide color difference to make every mid-fade paint
			// observable, while the actual safety gate still approves it.
			from := selectedAppTheme(carbonThemeID).colors()
			from.bg = ui.Hex("#000000")
			from.text, from.muted, from.accent = white, white, white
			to := from
			to.bg = ui.Hex("#46586b")
			current := from
			var m appThemeBackgroundMotion
			builds := 0
			v := ui.NewTesterWith(func(c *ui.Context) {
				builds++
				m.sync(c.Now(), current, appThemeBackgroundMotionAllowed(c.Preferences()))
				box := ui.Box(c).Fill().Background(current.bg)
				if m.running() {
					box.Draw(func(p *ui.Painter, r ui.Rect) { m.paint(p, r, 0) })
				}
			}, 110, 75, ui.TesterOptions{Dark: true, RefreshHz: float32(hz), Now: time.Unix(700, 0)})
			current, m.requested = to, true
			v.Frame()
			if !m.running() {
				t.Fatal("theme did not animate the eligible color change")
			}
			v.Advance(25 * time.Millisecond)
			before := builds
			sampleActiveMotion(t, v, hz, 100*time.Millisecond, image.Rectangle{}, nil)
			v.Advance(200 * time.Millisecond)
			if builds != before || m.running() || v.FramePending() || !backgroundNear(backgroundPixel(v, 42, 48), to.bg) {
				t.Fatal("theme did not paint-only settle to its target")
			}
		})
		t.Run(fmt.Sprintf("shimmer/%dHz", hz), func(t *testing.T) {
			v := ui.NewTesterWith(func(c *ui.Context) {
				s := shimmer{base: ui.Hex("#29343b"), sheen: ui.Hex("#b8c2c9"), span: 300, still: c.Preferences().ReduceMotion}
				ui.Box(c).Fill().Draw(func(p *ui.Painter, r ui.Rect) { s.paint(p, r, 0) })
			}, 300, 32, ui.TesterOptions{Dark: true, RefreshHz: float32(hz), Now: time.Unix(0, 400_000_000)})
			sampleActiveMotion(t, v, hz, 200*time.Millisecond, image.Rectangle{}, nil)
			v.SetPreferences(ui.Preferences{ReduceMotion: true})
			still := sha256.Sum256(v.Image().Pix)
			v.Advance(200 * time.Millisecond)
			if v.FramePending() || sha256.Sum256(v.Image().Pix) != still {
				t.Fatal("reduced shimmer kept moving")
			}
		})
	}
}

func TestActivePaintHomeCadence(t *testing.T) {
	t.Run("playing-bars/180Hz", func(t *testing.T) {
		a := newTestApp()
		a.settings = defaultSettings()
		v := ui.NewTesterWith(func(c *ui.Context) {
			a.pal = paletteFor(c.Theme())
			c.Root().Background(ui.Hex("#101820"))
			a.homePlayingBars(c)
		}, 27, 21, ui.TesterOptions{Dark: true, RefreshHz: 180, Now: time.Unix(700, 0)})
		// Use a high-DPI fixture so the tiny bar height is not hidden by
		// integer device pixels. This is a true app indicator, not a marker.
		v.SetScale(3)
		v.Frame()
		sampleActiveMotion(t, v, 180, 200*time.Millisecond, image.Rectangle{}, nil)
		v.SetPreferences(ui.Preferences{ReduceMotion: true})
		still := sha256.Sum256(v.Image().Pix)
		v.Advance(200 * time.Millisecond)
		if v.FramePending() || sha256.Sum256(v.Image().Pix) != still {
			t.Fatal("reduced playing bars kept moving")
		}
	})
	t.Run("blackout-print-fade/180Hz", func(t *testing.T) {
		a := newTestApp()
		a.settings = defaultSettings()
		a.settings.AppTheme = carbonThemeID
		a.pal = selectedAppTheme(carbonThemeID).colors()
		now := time.Unix(700, 0)
		a.blackoutArtwork = blackoutArtwork{current: 1, prior: 2, at: now.Add(-200 * time.Millisecond), next: now.Add(30 * time.Second)}
		item := spotify.HomeItem{List: &spotify.Playlist{ID: "spotify:playlist:motion-fixture", Name: "Synthetic collection"}}
		v := ui.NewTesterWith(func(c *ui.Context) {
			a.blackoutFeature(c, &item, 620, false)
		}, 620, 280, ui.TesterOptions{Dark: true, RefreshHz: 180, Now: now})
		v.Advance(50 * time.Millisecond)
		// Count changes in the feature artwork alone, not markup or controls.
		sampleActiveMotion(t, v, 180, 200*time.Millisecond, image.Rect(340, 5, 615, 265), nil)
		v.Advance(400 * time.Millisecond)
		still := sha256.Sum256(v.Image().Pix)
		v.Advance(200 * time.Millisecond)
		if v.FramePending() || sha256.Sum256(v.Image().Pix) != still {
			t.Fatal("settled Blackout print still animated before its next scheduled rotation")
		}
	})
}
