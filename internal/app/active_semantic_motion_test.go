package app

import (
	"fmt"
	"image"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/lyrics"
	"vinyl/internal/spotify"
)

func assertSemanticMotionBuilds(t *testing.T, hz, builds int, duration time.Duration) {
	t.Helper()
	want := int(duration * time.Duration(hz) / time.Second)
	if hz == 180 {
		want /= 2
	}
	if builds < want-1 || builds > want+1 {
		t.Fatalf("built %d times at simulated %dHz; want %d (+/- boundary)", builds, hz, want)
	}
	t.Logf("%d semantic builds at simulated %dHz in %v", builds, hz, duration)
}

func TestActiveSemanticCoverPreviewCadence(t *testing.T) {
	testLanguage(t, "en")
	const source = "https://i.scdn.co/image/ab67616d0000b2734cacd8997b3641fca4bbff99"
	for _, hz := range []int{60, 90, 120, 180} {
		t.Run(fmt.Sprint(hz), func(t *testing.T) {
			a := newTestApp()
			a.art.art[spotify.OriginalCover(source, 1400)] = &artwork{bmp: folderStackSyntheticBitmap(1)}
			origin := ui.Rect{X: 18, Y: 40, W: 64, H: 64}
			active := false
			builds := 0
			v := ui.NewTesterWith(func(c *ui.Context) {
				builds++
				c.Root().Background(ui.Hex("#18212c"))
				if active {
					a.coverPreviewLayer(c)
				}
			}, 320, 250, ui.TesterOptions{Dark: true, RefreshHz: float32(hz), Now: time.Unix(700, 0)})
			active = true
			a.openListCoverPreview("Cover", source, origin)
			v.Frame()
			start, ok := v.Find("Cover preview")
			if !ok || start.W != origin.W {
				t.Fatalf("opening did not use physical anchor: %v", start)
			}
			before := builds
			sampleActiveMotion(t, v, hz, 200*time.Millisecond, image.Rect(0, 0, 320, 250), nil)
			assertSemanticMotionBuilds(t, hz, builds-before, 200*time.Millisecond)
			mid, ok := v.Find("Cover preview")
			if !ok || mid.W <= start.W || mid.W >= 198 {
				t.Fatalf("preview accessibility bounds did not track motion: %v", mid)
			}
			// Escape while opening reverses from the current actual geometry, not from its destination.
			v.Key(0, ui.KeyEscape)
			v.Frame()
			if a.coverPreview.closing.IsZero() {
				t.Fatal("escape did not trigger reverse")
			}
			before = builds
			sampleActiveMotion(t, v, hz, 200*time.Millisecond, image.Rect(0, 0, 320, 250), nil)
			assertSemanticMotionBuilds(t, hz, builds-before, 200*time.Millisecond)
			reverse, ok := v.Find("Cover preview")
			if !ok || reverse.W >= mid.W || reverse.W < origin.W {
				t.Fatalf("return accessibility bounds did not track: %v, before %v", reverse, mid)
			}
			v.Advance(200 * time.Millisecond)
			if a.coverPreview.open {
				t.Fatal("preview did not close")
			}
			before = builds
			v.Advance(time.Second)
			if builds != before || v.FramePending() {
				t.Fatal("closed preview did not rest")
			}
			if hz == 180 {
				v.SetPreferences(ui.Preferences{ReduceMotion: true})
				a.openListCoverPreview("Cover", source, origin)
				v.Frame()
				open, ok := v.Find("Cover preview")
				if !ok || open.W != 198 {
					t.Fatalf("reduced motion did not snap open: %v", open)
				}
				v.Key(0, ui.KeyEscape)
				v.Advance(50 * time.Millisecond)
				if a.coverPreview.open {
					t.Fatal("reduced motion did not clean up close")
				}
			}
		})
	}
}

func TestActiveSemanticDesktopWordCadence(t *testing.T) {
	for _, style := range deskStyles {
		for _, rtl := range []bool{false, true} {
			for _, hz := range []int{60, 90, 120, 180} {
				t.Run(fmt.Sprintf("%s/rtl=%t/%d", style.label, rtl, hz), func(t *testing.T) {
					a := newTestApp()
					a.settings = defaultSettings()
					a.settings.DeskStyle = style.id
					a.settings.DeskUnder = "none"
					a.settings.DeskTrackTitle = false
					a.settings.DeskColor = "blue"
					a.pl.Cue([]spotify.Track{{ID: "semantic-lyrics-fixture", Duration: 90000}})
					first, second := "sing ", "again"
					if rtl {
						first, second = "\u0645\u0631\u062d\u0628\u0627 ", "\u0628\u0643"
					}
					a.pl.SetLyrics([]lyrics.Line{{Text: first + second, At: 0, End: 9 * time.Second, Words: []lyrics.Word{{Text: first, Start: 3 * time.Second, End: 3600 * time.Millisecond}, {Text: second, Start: 7 * time.Second, End: 8 * time.Second}}}, {Text: "end", At: 20 * time.Second, End: 22 * time.Second}})
					o := &momentFixtureOutput{playing: true, at: 3050 * time.Millisecond}
					a.pl.AttachFixtureOutput(o)
					d := &desk{a: a}
					builds := 0
					v := ui.NewTesterWith(func(c *ui.Context) {
						builds++
						c.Root().Background(ui.Hex("#171921"))
						d.lyrics(c)
					}, 300, 128, ui.TesterOptions{Dark: true, RefreshHz: float32(hz), Now: time.Unix(700, 0)})
					if rtl {
						v.SetDirection(ui.RightToLeft)
					}
					v.Advance(600 * time.Millisecond)
					before := builds
					base := o.at
					sampleActiveMotion(t, v, hz, 200*time.Millisecond, image.Rect(32, 14, 268, 105), func(dt time.Duration) { o.at = base + dt })
					assertSemanticMotionBuilds(t, hz, builds-before, 200*time.Millisecond)
					// Gap until the next word. Existing line-boundary timer is much later.
					o.at = 4 * time.Second
					v.Frame()
					before = builds
					v.Advance(200 * time.Millisecond)
					if builds != before {
						t.Fatalf("silent words rebuilt %d times", builds-before)
					}
					if hz == 180 {
						o.at = 3100 * time.Millisecond
						v.Frame()
						v.SetWindowHidden(true)
						before = builds
						o.at = 3300 * time.Millisecond
						v.Advance(200 * time.Millisecond)
						if builds != before {
							t.Fatal("hidden lyric rebuilt")
						}
						v.SetWindowHidden(false)
						v.Frame()
						before = builds
						v.Advance(50 * time.Millisecond)
						if builds-before < 3 {
							t.Fatal("restored lyrics did not resume")
						}
						a.pl.TogglePlay()
						v.Frame()
						before = builds
						v.Advance(200 * time.Millisecond)
						if builds != before {
							t.Fatal("paused lyric rebuilt")
						}
					}
				})
			}
		}
	}
}
