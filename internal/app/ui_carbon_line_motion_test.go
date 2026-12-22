package app

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"image"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/lyrics"
	"vinyl/internal/spotify"
)

// The effect leaves words sung up to the cue alone and runs both diagonals in the same direction.
func TestCarbonLyricDiagonalMask(t *testing.T) {
	const sec = time.Second
	word := lyrics.Line{At: 0, Words: []lyrics.Word{{Start: sec, End: 1930 * time.Millisecond}}}
	if got := carbonSweepWindow(word, 2*sec, 1); got != 0 {
		t.Fatalf("sweep erased a sung word: %v", got)
	}
	word.Words[0].End = 1740 * time.Millisecond
	if got := carbonSweepWindow(word, 2*sec, 1); got != carbonCueSweep {
		t.Fatalf("available rest did not allow the full sweep: %v", got)
	}
	at := 2*sec - carbonCueSweep
	for _, dt := range []time.Duration{75 * time.Millisecond, 175 * time.Millisecond} {
		if p, ok := carbonMaskAt(at+dt, 0, 2*sec, carbonCueSweep, 1, false); !ok || p.phase != carbonIntoDots || p.progress <= 0 || p.progress >= 1 {
			t.Fatalf("outgoing sweep restarted at %v: %+v", dt, p)
		}
	}
	if p, ok := carbonMaskAt(2*sec, 2*sec, 4*sec, carbonCueSweep, 1, true); !ok || p.phase != carbonIntoSolid || p.progress != 0 {
		t.Fatal("the next lyric did not appear at its cue")
	}
	if carbonCornerCoverage(.9, .9, .45) <= carbonCornerCoverage(.1, .1, .45) {
		t.Fatal("wipe ran from the wrong corner")
	}
	const x, y = 190, 16
	if carbonMaskOpacity(carbonIntoDots, 0, x, y) != 0 || carbonMaskOpacity(carbonIntoDots, 1, x, y) != 255 {
		t.Fatal("outgoing ends are not solid and clear")
	}
	if carbonMaskOpacity(carbonIntoSolid, 0, x, y) < 180 || carbonMaskOpacity(carbonIntoSolid, 1, x, y) != 0 {
		t.Fatal("incoming dots flash or fail to settle")
	}
	var mattes bool
	for step := 1; step < carbonSweepSteps; step++ {
		f := float32(step) / carbonSweepSteps
		if carbonMaskOpacity(carbonIntoDots, f, x+1, y) > 180 && carbonMaskOpacity(carbonIntoDots, f, x, y) < 70 &&
			carbonMaskOpacity(carbonIntoDots, f, 10, 1) < 10 && carbonMaskOpacity(carbonIntoDots, f, 373, 34) > 230 {
			mattes = true
		}
	}
	if !mattes {
		t.Fatal("no frame with white dots between the two moving edges")
	}
}

// Seeks and reduced motion cut straight to the lyric, and a natural adjacent cue starts the new glyph on time.
func TestCarbonLyricCueTransition(t *testing.T) {
	carbonReadyMask.Store(carbonDiagonalMasks())
	for _, hz := range []int{60, 120, 180} {
		for _, lang := range []string{"en", "ar"} {
			t.Run(lang+"-"+strconv.Itoa(hz)+"Hz", func(t *testing.T) {
				testLanguage(t, lang)
				rtl := lang == "ar"
				a := newTestApp()
				a.settings = defaultSettings()
				a.settings.AppTheme = carbonThemeID
				a.pal = a.themePalette(carbonThemeID, true)
				a.pl.Cue([]spotify.Track{{ID: "motion-fixture", Name: "Carbon lyric motion", Duration: 90000}})
				text := []string{"Quiet before the signal", "Let the evening rise", "Where the light comes in", "End of the night"}
				if rtl {
					text = []string{"هدوء قبل الإشارة", "دع المساء يرتفع", "حيث يدخل الضوء", "نهاية الليل"}
				}
				a.pl.SetLyrics([]lyrics.Line{{Text: text[0], At: 0}, {Text: text[1], At: 2 * time.Second}, {Text: text[2], At: 6 * time.Second}, {Text: text[3], At: 10 * time.Second}})
				out := &findTestOutput{position: 1550 * time.Millisecond}
				a.pl.AttachFixtureOutput(out)
				r := ui.NewTesterWith(func(c *ui.Context) { a.carbonFocus(c, a.pl.Current(), 980, 650) }, 980, 650, ui.TesterOptions{Dark: true, RefreshHz: float32(hz)})
				if rtl {
					r.SetDirection(ui.RightToLeft)
				}
				r.Frame()
				saveTestFrame(t, r, "blackout-diagonal-before-"+lang+".png")
				// Count changes in the lyric pixels alone within the outgoing
				// phase, without credit for the moving seek rail or clock.
				seenFrames := map[[32]byte]bool{}
				count := 82 * hz / 120
				for f := 0; f < count; f++ {
					out.position = 1550*time.Millisecond + time.Duration(f)*time.Second/time.Duration(hz)
					r.Advance(time.Second / time.Duration(hz))
					if out.position >= 1760*time.Millisecond && out.position < 2*time.Second {
						img := r.Image()
						x0, x1 := 110, img.Bounds().Dx()-110
						y0, y1 := 270, min(380, img.Bounds().Dy())
						sum := sha256.New()
						for y := y0; y < y1; y++ {
							i := img.PixOffset(x0, y)
							_, _ = sum.Write(img.Pix[i : i+(x1-x0)*4])
						}
						var key [32]byte
						copy(key[:], sum.Sum(nil))
						seenFrames[key] = true
					}
					if os.Getenv("SPOTVERSE_CUE_CLIP") != "" && !rtl {
						saveTestFrame(t, r, fmt.Sprintf("diagonal-%03d.png", f))
					}
					if f == 24 || f == 37 || f == 43 || f == 58 {
						saveTestFrame(t, r, fmt.Sprintf("blackout-diagonal-%02d-%s.png", f, lang))
					}
					if out.position >= 2*time.Second && a.carbonLyricMotion.index != 1 {
						t.Fatalf("late lyric at %v", out.position)
					}
				}
				// Require cadence to scale with the simulated display,
				// rather than passing 120/180Hz with just the 60Hz floor.
				minFrames := int(float64(hz)*carbonCueSweep.Seconds()) - 3
				if len(seenFrames) < minFrames {
					t.Fatalf("outgoing sweep produced fewer than %d distinct lyric frames in %v at simulated %dHz: %d", minFrames, carbonCueSweep, hz, len(seenFrames))
				}
				t.Logf("%d distinct outgoing lyric frames in 240ms at simulated %dHz", len(seenFrames), hz)
				if !a.carbonLyricMotion.reveal || a.carbonLyricMotion.index != 1 {
					t.Fatal("adjacent line did not get a reveal")
				}
				saveTestFrame(t, r, "blackout-diagonal-after-"+lang+".png")
				out.position = 10 * time.Second
				r.Frame()
				if a.carbonLyricMotion.index != 3 || a.carbonLyricMotion.reveal {
					t.Fatal("seek did not cut straight to the right lyric")
				}
				r.SetPreferences(ui.Preferences{ReduceMotion: true})
				out.position = 0
				r.Frame()
				out.position = 2 * time.Second
				r.Frame()
				if a.carbonLyricMotion.index != 1 || a.carbonLyricMotion.reveal {
					t.Fatal("reduced motion did not cut straight to the current lyric")
				}
			})
		}
	}
}

// The mask is carried by the original shaped glyphs, not painted over the
// artwork or on the translation, including for joined right-to-left text.
func TestCarbonLyricMaskKeepsBackdrop(t *testing.T) {
	for _, line := range []string{"Quiet before the signal", "\u0644\u0645\u0627 \u064a\u0637\u0644\u0639 \u0627\u0644\u0642\u0645\u0631", "\u041d\u043e\u0447\u043d\u043e\u0439 \u0441\u0438\u0433\u043d\u0430\u043b"} {
		render := func(mode int) *image.RGBA {
			r := ui.NewTesterWith(func(c *ui.Context) {
				ui.Column(c).Fill().Center().Gradient(ui.RGB(23, 45, 70), ui.RGB(98, 56, 49), 30).Children(func() {
					glyphs := ui.Column(c.Key("glyphs")).FillWidth()
					if mode == 2 {
						glyphs.PaintMask(func(_ *ui.Painter, _ ui.Rect) (*ui.Bitmap, ui.Rect) {
							return carbonDiagonalFrame(carbonMaskPhase{carbonIntoSolid, .31})
						})
					}
					glyphs.Children(func() {
						ink := ui.RGB(245, 242, 235)
						if mode == 0 {
							ink = ui.Transparent
						}
						carbonLyricTypeface(c, ui.Text(c, line).FillWidth().TextAlign(ui.Center).
							Direction(lyricDirection(line)).FontWeight(700).FontSize(42).TextColor(ink), line)
					})
					ui.Text(c, "Translation keeps its contrast").FillWidth().TextAlign(ui.Center).FontSize(20).TextColor(ui.RGB(220, 210, 204))
				})
			}, 810, 260, ui.TesterOptions{Dark: true, RefreshHz: 120})
			r.Frame()
			return r.Image()
		}
		backdrop, solid, dots := render(0), render(1), render(2)
		var changed, visible int
		for i := 0; i < len(solid.Pix); i += 4 {
			bg, full, dot := backdrop.Pix[i:i+4], solid.Pix[i:i+4], dots.Pix[i:i+4]
			if bytes.Equal(bg, full) && !bytes.Equal(bg, dot) {
				t.Fatalf("mask tinted a pixel outside the lyric ink: %q, pixel %d", line, i/4)
			}
			if !bytes.Equal(full, dot) {
				changed++
			}
			if !bytes.Equal(bg, full) && !bytes.Equal(bg, dot) {
				visible++
			}
		}
		if changed < 80 || visible < 80 {
			t.Fatalf("expected a visible dot transition for %q: changed=%d visible=%d", line, changed, visible)
		}
	}
}
