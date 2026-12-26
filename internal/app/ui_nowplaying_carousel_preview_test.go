package app

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/lyrics"
	"vinyl/internal/spotify"
)

func TestCoverCarouselUpcomingEnvelope(t *testing.T) {
	reveal, change := 2*time.Second, 7*time.Second
	for i := range 5 {
		alpha := func(pos time.Duration) float32 {
			a, b, c := carouselPreviewEnvelope(pos, reveal, change, i, 5)
			return a * (1 - b) * c
		}
		if alpha(reveal) != 0 || alpha(reveal+2*time.Second) != 1 || alpha(change+450*time.Millisecond) != 0 {
			t.Fatalf("span %d preview does not enter, settle and dissolve", i)
		}
		for _, at := range []time.Duration{reveal, change - deskOutFrom, change, change + 450*time.Millisecond} {
			if delta := carouselAbs(alpha(at+time.Millisecond) - alpha(at-time.Millisecond)); delta > .03 {
				t.Fatalf("span %d alpha jump %v at %v", i, delta, at)
			}
		}
	}
	if moving, _ := carouselPreviewMoving(reveal+2*time.Second, reveal, change); moving {
		t.Fatal("settled preview animates")
	}
	if moving, _ := carouselPreviewMoving(change-500*time.Millisecond, reveal, change); !moving {
		t.Fatal("dissolve not scheduled")
	}
}
func TestCoverCarouselUpcomingThroughView(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			a, _ := carouselFixture(lang == "ar")
			a.settings.LyricsVisualizer = coverCarouselMode
			a.npPane = paneLyrics
			texts := []string{"First calm water", "Second soft orbit", "Third clear sky"}
			if lang == "ar" {
				texts = []string{"ماء هادئ أول", "مدار هادئ ثان", "سماء صافية ثالثة"}
			}
			lines := []lyrics.Line{
				{At: time.Second, End: 6 * time.Second, Text: texts[0]},
				{At: 7 * time.Second, End: 10 * time.Second, Text: texts[1]},
				{At: 11 * time.Second, End: 14 * time.Second, Text: texts[2]},
			}
			a.pl.SetLyrics(lines)
			out := &findTestOutput{position: 1800 * time.Millisecond}
			a.pl.AttachFixtureOutput(out)
			tt := ui.NewTesterWith(a.view, 960, 640, ui.TesterOptions{Dark: true, RefreshHz: 180})
			if lang == "ar" {
				tt.SetDirection(ui.RightToLeft)
			}
			tt.Frame()
			if tt.HasText(texts[1]) || !tt.HasText(texts[0]) {
				t.Fatal("preview exposed prematurely or current missing")
			}
			out.position = 2 * time.Second
			tt.Advance(220 * time.Millisecond)
			tt.Frame()
			if !tt.HasText(texts[1]) {
				t.Fatal("real Carousel did not show next line")
			}
			next := a.carouselLyrics.lines[2]
			if next == nil || len(next.words) < 2 {
				t.Fatal("upcoming plain line not split for smooth dissolve")
			}
			for _, at := range []time.Duration{2500 * time.Millisecond, 4 * time.Second, 6500 * time.Millisecond} {
				out.position = at
				tt.Advance(50 * time.Millisecond)
				if a.carouselLyrics.lines[2] != next {
					t.Fatal("preview reshaped during animation")
				}
			}
			out.position = 7 * time.Second
			tt.Frame()
			if !tt.HasText(texts[1]) || !tt.HasText(texts[2]) || tt.HasText(texts[0]) {
				t.Fatal("current/next semantic promotion lost")
			}
			if a.carouselLyrics.lines[3] != next {
				t.Fatal("promoted preview did not reuse geometry")
			}
			tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
			out.position = 8 * time.Second
			tt.Frame()
			if !tt.HasText(texts[1]) || !tt.HasText(texts[2]) {
				t.Fatal("reduced motion lost accessible text")
			}
		})
	}
}

// A preview enters entirely within the paint-only frame path, not through
// semantic rebuilding; the same path drives its timed departure.
func TestCoverCarouselUpcomingPaintCadence(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			a := newTestApp()
			a.settings = defaultSettings()
			a.pl.Cue([]spotify.Track{{ID: "preview-cadence-fixture", Duration: 90000}})
			a.npPane = paneLyrics
			a.settings.LyricsVisualizer = coverCarouselMode
			a.pl.SetLyrics([]lyrics.Line{{At: time.Second, End: 6 * time.Second, Text: "نور horizon"}, {At: 7 * time.Second, End: 10 * time.Second, Text: "orbit مدار هادئ"}})
			out := &findTestOutput{position: 2 * time.Second}
			a.pl.AttachFixtureOutput(out)
			if a.pl.Loading() || !a.pl.Ready() || !a.pl.Playing() {
				t.Fatal("fixture is not actively playing")
			}
			builds := 0
			tt := ui.NewTesterWith(func(c *ui.Context) {
				builds++
				c.Root().Background(ui.Hex("#151920"))
				a.carouselCenteredLyrics(c, a.pl.Current(), 720, 500)
			}, 720, 500, ui.TesterOptions{Dark: true, RefreshHz: 180})
			if lang == "ar" {
				tt.SetDirection(ui.RightToLeft)
			}
			tt.Frame()
			for _, begin := range []time.Duration{2 * time.Second, 6 * time.Second} {
				out.position = begin
				tt.Frame()
				start := builds
				next := a.carouselLyrics.lines[2]
				before := append([]byte(nil), tt.Image().Pix...)
				changed := 0
				for i := range 160 {
					out.position = begin + time.Duration(i+1)*time.Second/180
					tt.Advance(time.Second / 180)
					if string(tt.Image().Pix) != string(before) {
						changed++
						copy(before, tt.Image().Pix)
					}
				}
				if builds != start || next != a.carouselLyrics.lines[2] || changed < 12 || changed > 85 {
					t.Fatalf("phase %v: semantic builds %d, changed raster frames %d", begin, builds-start, changed)
				}
				t.Logf("phase %v: %d builds, %d changed raster frames", begin, builds-start, changed)
			}
		})
	}
}
