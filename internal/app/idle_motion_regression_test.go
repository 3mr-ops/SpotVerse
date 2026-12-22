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

func motionRegionHash(v *ui.Tester, r image.Rectangle) [32]byte {
	im := v.Image()
	r = r.Intersect(im.Bounds())
	h := sha256.New()
	for y := r.Min.Y; y < r.Max.Y; y++ {
		off := im.PixOffset(r.Min.X, y)
		_, _ = h.Write(im.Pix[off : off+4*r.Dx()])
	}
	var result [32]byte
	copy(result[:], h.Sum(nil))
	return result
}

func TestShimmerDistantBonesWakeAndKeepPhase(t *testing.T) {
	for _, hz := range []int{60, 90, 120, 180} {
		t.Run(fmt.Sprintf("%dHz", hz), func(t *testing.T) {
			// Two narrow bones in a 900-DIP span leave substantial gaps in
			// which every painted pixel is the base color.
			xs := []int{260, 800}
			span := float32(900)
			const width = 32
			frame := time.Second / time.Duration(hz)
			paintPeriod := frame
			if hz == 180 {
				paintPeriod *= 2
			}
			var elapsed time.Duration
			var paints [2]int
			var times [2][]time.Duration
			now := time.Unix(0, 0)
			v := ui.NewTesterWith(func(c *ui.Context) {
				c.Root().Background(ui.Hex("#18212c"))
				s := shimmer{base: ui.Hex("#29343b"), sheen: ui.Hex("#b8c2c9"), span: span, still: c.Preferences().ReduceMotion}
				for i, x := range xs {
					ui.Box(c.Key(i)).Absolute().Left(float32(x)).Top(0).Size(width, 20).Draw(func(p *ui.Painter, r ui.Rect) {
						paints[i]++
						times[i] = append(times[i], p.Now().Sub(now))
						s.paint(p, r, 0)
					})
				}
			}, 900, 24, ui.TesterOptions{Dark: true, RefreshHz: float32(hz), Now: now})
			roi := func(i int) image.Rectangle { return image.Rect(xs[i], 0, xs[i]+width, 20) }
			bases := [][32]byte{motionRegionHash(v, roi(0)), motionRegionHash(v, roi(1))}
			advance := func(d time.Duration) { v.Advance(d); elapsed += d }
			advanceTo := func(at time.Duration) {
				if at > elapsed {
					advance(at - elapsed)
				}
			}
			firstContact := func(i int, cycle time.Duration) {
				t.Helper()
				entry := cycle + time.Duration(float64(shimmerSweep)*float64(xs[i])/float64(span+shimmerBand))
				advanceTo(entry - 100*time.Millisecond)
				n := paints
				advance(50 * time.Millisecond)
				if paints != n || motionRegionHash(v, roi(i)) != bases[i] {
					t.Fatal("distant bone painted before its wake interval")
				}
				// No forced Frame: timer must wake before contact and the
				// actual software-rendered pixels must start changing at it.
				for elapsed < entry+paintPeriod+2*time.Millisecond && motionRegionHash(v, roi(i)) == bases[i] {
					advance(frame)
				}
				if paints[i] == n[i] {
					t.Fatal("bone never woke")
				}
				if times[i][n[i]] >= entry {
					t.Fatalf("bone %d first wake %v did not precede contact %v", i, times[i][n[i]], entry)
				}
				if motionRegionHash(v, roi(i)) == bases[i] || elapsed < entry || elapsed > entry+paintPeriod+frame+2*time.Millisecond {
					t.Fatalf("bone %d first visible sample %v outside contact %v", i, elapsed, entry)
				}
				firstPaint := time.Duration(-1)
				for _, at := range times[i][n[i]:] {
					if at >= entry {
						firstPaint = at
						break
					}
				}
				if firstPaint < entry || firstPaint > entry+paintPeriod+2*time.Millisecond {
					t.Fatalf("bone %d first actual paint %v missed contact %v by more than one paced interval", i, firstPaint, entry)
				}
				t.Logf("bone %d at %dHz: entry=%v first wake=%v first actual paint=%v first visible sample=%v", i, hz, entry, times[i][n[i]], firstPaint, elapsed)
				sampleActiveMotion(t, v, hz, 100*time.Millisecond, roi(i), nil)
				elapsed += time.Duration(100*time.Millisecond*time.Duration(hz)/time.Second) * frame
			}
			firstContact(0, 0)
			exit := time.Duration(float64(shimmerSweep) * float64(xs[0]+width+shimmerBand) / float64(span+shimmerBand))
			advanceTo(exit + 35*time.Millisecond)
			if motionRegionHash(v, roi(0)) != bases[0] {
				t.Fatal("band did not leave first bone")
			}
			n := paints
			advance(100 * time.Millisecond)
			if paints != n {
				t.Fatal("both bones idle but requested paints between intersections")
			}
			firstContact(1, 0)
			exit = time.Duration(float64(shimmerSweep) * float64(xs[1]+width+shimmerBand) / float64(span+shimmerBand))
			advanceTo(exit + 35*time.Millisecond)
			n = paints
			advance(200 * time.Millisecond)
			if paints != n || motionRegionHash(v, roi(1)) != bases[1] {
				t.Fatal("sweep rest did not sleep until another contact")
			}
			firstContact(0, shimmerPeriod)
			v.SetPreferences(ui.Preferences{ReduceMotion: true})
			n = paints
			advance(time.Second)
			if paints != n || v.FramePending() || motionRegionHash(v, roi(0)) != bases[0] || motionRegionHash(v, roi(1)) != bases[1] {
				t.Fatal("reduced shimmer did not rest")
			}
			v.SetPreferences(ui.Preferences{})
			advanceTo(2 * shimmerPeriod)
			firstContact(0, 2*shimmerPeriod)
		})
	}
}

func TestShimmerImpossibleGeometryRests(t *testing.T) {
	for _, tc := range []struct{ span, x, w, h float32 }{{0, 0, 20, 20}, {-10, 0, 20, 20}, {300, 600, 20, 20}, {300, -300, 20, 20}, {300, 10, 0, 20}, {300, 10, 20, 0}} {
		t.Run(fmt.Sprint(tc), func(t *testing.T) {
			paints := 0
			v := ui.NewTesterWith(func(c *ui.Context) {
				s := shimmer{base: ui.Hex("#29343b"), sheen: ui.Hex("#b8c2c9"), span: tc.span}
				ui.Box(c).Fill().Draw(func(p *ui.Painter, r ui.Rect) { paints++; s.paint(p, ui.Rect{X: tc.x, Y: 0, W: tc.w, H: tc.h}, 0) })
			}, 64, 32, ui.TesterOptions{RefreshHz: 180, Now: time.Unix(0, 200_000_000)})
			before := paints
			v.Advance(2 * shimmerPeriod)
			if paints != before || v.FramePending() {
				t.Fatal("impossible shimmer geometry kept scheduling")
			}
		})
	}
}

func TestDailyReducedMotionFreezesIncidentalPaints(t *testing.T) {
	testLanguage(t, "en")
	a := newTestApp()
	a.settings = defaultSettings()
	a.sidebarWidthRendered = 1 // fit the actual record stack without a huge test window
	const pic = "https://i.scdn.co/image/ab67616d0000b2734cacd8997b3641fca4bbff99"
	track := spotify.Track{ID: "daily-motion-fixture", Name: "Fixture", Duration: 90000}
	track.Album.PicURL = pic
	a.daily = []spotify.Track{track}
	art := &artwork{bmp: folderStackSyntheticBitmap(1), tint: ui.RGB(110, 40, 120)}
	for _, size := range []int{240, 256, 400, 600} {
		a.art.art[spotify.Sized(pic, size)] = art
		a.art.art[regularCoverRequest(pic, size)] = art
		a.art.art[spotify.Sized(pic, size)+"#backdrop"] = art
	}
	a.pl.Cue(a.daily)
	out := &momentFixtureOutput{playing: true, at: 12 * time.Second}
	a.pl.AttachFixtureOutput(out)
	unrelated := false
	siblingPaints, builds := 0, 0
	now := time.Unix(700, 0)
	v := ui.NewTesterWith(func(c *ui.Context) {
		builds++
		a.pal = paletteFor(c.Theme())
		c.Root().Background(ui.Hex("#18212c"))
		ui.Column(c).Fill().AlignItems(ui.Stretch).Children(func() {
			a.dailyCard(c, now)
			ui.Box(c).Size(32, 12).Draw(func(p *ui.Painter, r ui.Rect) {
				siblingPaints++
				if unrelated {
					p.AnimationFrame()
				}
				p.Fill(r, ui.RGB(byte(p.Now().UnixNano()/int64(time.Millisecond)%255), 80, 30), 0)
			})
		})
	}, 720, 230, ui.TesterOptions{Dark: true, RefreshHz: 180, Now: now})
	roi := image.Rect(0, 0, 720, dailyHeight)
	initial := motionRegionHash(v, roi)
	angle0, bars0 := a.dailySpin.angle, a.dailyBars.h
	for range 10 {
		out.at += time.Second / 90
		v.Advance(time.Second / 90)
	}
	if a.dailySpin.angle == angle0 || a.dailyBars.h == bars0 || a.dailySpin.speed <= 0 || motionRegionHash(v, roi) == initial {
		t.Fatal("normal motion did not animate the actual Daily card and playback indicator")
	}
	frozenAngle, frozenBars := a.dailySpin.angle, a.dailyBars.h
	v.SetPreferences(ui.Preferences{ReduceMotion: true})
	unrelated = true
	v.Frame()
	frozen := motionRegionHash(v, roi)
	before := siblingPaints
	for range 4 {
		out.at += 40 * time.Millisecond
		v.Advance(40 * time.Millisecond)
	}
	if siblingPaints <= before {
		t.Fatal("unrelated painter did not exercise incidental paints")
	}
	// Force an unrelated view invalidation too, proving the card remains
	// frozen even when it is rebuilt rather than retained from paint cache.
	v.Frame()
	if a.dailySpin.angle != frozenAngle || a.dailySpin.speed != 0 || a.dailyBars.h != frozenBars || motionRegionHash(v, roi) != frozen || !a.pl.Playing() {
		t.Fatal("reduced motion changed frozen card/indicator or actual playback state")
	}
	t.Logf("reduced Daily record held %.3f degrees and exact bar heights/ROI across %d unrelated paints", frozenAngle, siblingPaints-before)
	unrelated = false
	v.Frame()
	before = siblingPaints
	baseBuilds := builds
	v.Advance(400 * time.Millisecond)
	if siblingPaints != before || builds != baseBuilds || v.FramePending() || motionRegionHash(v, roi) != frozen {
		t.Fatal("reduced Daily card kept repainting after unrelated motion stopped")
	}
	v.SetPreferences(ui.Preferences{})
	if a.dailySpin.angle-frozenAngle > 5 {
		t.Fatal("restoring motion integrated the reduced interval")
	}
	for range 8 {
		out.at += time.Second / 90
		v.Advance(time.Second / 90)
	}
	if a.dailySpin.angle == frozenAngle || a.dailyBars.h == frozenBars || !a.pl.Playing() || motionRegionHash(v, roi) == frozen {
		t.Fatal("normal Daily motion did not resume")
	}
}
