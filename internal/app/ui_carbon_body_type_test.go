package app

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"math"
	"os"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"golang.org/x/image/font/sfnt"
)

func TestCarbonBodyGeistAssetAndNativeFallback(t *testing.T) {
	const digest = "7f57c0a648bad24a125960ce59b4e646c9ee9ebcdaf4b36f4eeca32eb54d847a"
	if got := fmt.Sprintf("%x", sha256.Sum256(carbonBodyFont)); got != digest {
		t.Fatalf("embedded Geist Sans differs from the pinned upstream binary: %s", got)
	}
	f, err := sfnt.Parse(carbonBodyFont)
	if err != nil {
		t.Fatal(err)
	}
	for r, covered := range map[rune]bool{'A': true, 'é': true, 'Ł': true, 'Ж': true, 'م': false, 'َ': false, '東': false, 'さ': false} {
		idx, err := f.GlyphIndex(&sfnt.Buffer{}, r)
		if err != nil || (idx != 0) != covered {
			t.Fatalf("unexpected Geist glyph coverage for %U: glyph=%d, error=%v", r, idx, err)
		}
	}
	a := newTestApp()
	a.settings.AppTheme, a.pal.identity = carbonThemeID, &carbonIdentity
	advance := func(text, family, lang string) (float32, bool, bool) {
		var width float32
		var ltr, rtl bool
		for _, glyph := range ui.Shape(text, ui.Font{Family: family, Lang: lang, Size: 28, Weight: 650}) {
			width += glyph.Advance
			if glyph.Advance > 0 {
				ltr, rtl = ltr || !glyph.RTL, rtl || glyph.RTL
			}
		}
		return width, ltr, rtl
	}
	t.Run("Latin uses the actual new face", func(t *testing.T) {
		testLanguage(t, "en")
		body := a.mainWindowTypeface()
		if !strings.HasPrefix(body, carbonLocalHeadlineFamilies+", "+carbonBodyFamily+", ") || strings.Contains(body, carbonDisplayFamily) {
			t.Fatalf("Carbon body does not prefer the installed Headline with Geist fallback: %q", body)
		}
		const sample = "Wavy Wi 0123456789 · Letter spacing"
		geist, _, _ := advance(sample, body, "en")
		stock, _, _ := advance(sample, appFont(), "en")
		if math.Abs(float64(geist-stock)) < .5 {
			t.Fatalf("Geist and the original face measured identically: %.2f / %.2f", geist, stock)
		}

		var dotted bool
		view := ui.NewTester(func(c *ui.Context) {
			theme := *c.Theme()
			theme.Font = body
			c.SetTheme(&theme)
			ui.Column(c).Fill().Padding(15).Background(ui.Hex("#121212")).Children(func() {
				line := ui.Text(c, sample).TextColor(ui.Hex("#F5F2ED")).FontSize(28).FontWeight(700)
				if dotted {
					carbonDisplay(c, line, sample, 28)
				}
			})
		}, 760, 88)
		view.Frame()
		solid := carbonInkIslands(view.Image(), carbonTextBounds(t, view, sample))
		saveTestFrame(t, view, "carbon-geist-solid-body.png")
		dotted = true
		view.Frame()
		dots := carbonInkIslands(view.Image(), carbonTextBounds(t, view, sample))
		if solid < 5 || dots < 2*solid {
			t.Fatalf("native drawing did not separate Doto and Geist: body=%d, display=%d", solid, dots)
		}
		saveTestFrame(t, view, "carbon-doto-display-comparison.png")
		view.SetPreferences(ui.Preferences{ReduceMotion: true, HighContrast: true})
		view.Frame()
		if got := carbonInkIslands(view.Image(), carbonTextBounds(t, view, sample)); got != solid {
			t.Fatalf("high contrast did not keep solid Geist: %d / %d", got, solid)
		}
	})
	for _, tc := range []struct{ lang, text string }{{"ar", "مَرْحَباً بالعالم"}, {"ja", "東京かなカナ"}} {
		t.Run(tc.lang+" falls back per glyph", func(t *testing.T) {
			testLanguage(t, tc.lang)
			actual, _, rtl := advance(tc.text, a.mainWindowTypeface(), tc.lang)
			native, _, _ := advance(tc.text, appFont(), tc.lang)
			if native <= 0 || math.Abs(float64(actual-native)) > .5 || rtl != (tc.lang == "ar") {
				t.Fatalf("native script shaping changed: actual %.2f, native %.2f, RTL=%t", actual, native, rtl)
			}
			if mixed, ltr, rtl := advance("Wave موجة 東京", a.mainWindowTypeface(), tc.lang); mixed <= native || !ltr || !rtl {
				t.Fatalf("mixed text lost visible or directional glyph runs: %.2f, LTR %t / RTL %t", mixed, ltr, rtl)
			}
		})
	}
}

func TestCarbonTypographyKeepsExplicitPlayerAndPopoverScope(t *testing.T) {
	testLanguage(t, "en")
	a, _ := materialExpandedFixture(false)
	a.settings.AppTheme, a.pal.identity = carbonThemeID, &carbonIdentity
	var inside, outside, popup string
	width := float32(1260)
	view := ui.NewTester(func(c *ui.Context) {
		theme := *c.Theme()
		theme.Font = a.mainWindowTypeface()
		theme.IconPack = "rounded"
		c.SetTheme(&theme)
		a.nowPlayingTypography(c.Key("scope"), width).Children(func() {
			inside = c.Theme().Font
			dark := nowPlayingPopupTheme(c.Theme())
			popup = dark.Font
			if !dark.Dark || dark.IconPack != "rounded" {
				t.Fatal("popover lost its existing color or icon context")
			}
			ui.Text(c, "Native metadata")
		})
		outside = c.Theme().Font
	}, int(width), 750)
	expect := func(want string) {
		t.Helper()
		view.Frame()
		if inside != want || popup != want || outside != a.mainWindowTypeface() {
			t.Fatalf("font escaped its player or popover scope: inside=%q popup=%q outside=%q", inside, popup, outside)
		}
	}
	a.settings.LyricsVisualizer, a.npPane = "album", paneLyrics
	expect(a.mainWindowTypeface())
	a.settings.LyricsVisualizer = materialDeckMode
	expect(appFont())
	a.settings.LyricsVisualizer = "album"
	a.npPane = paneStage
	expect(appFont())
	a.npPane, width = paneLyrics, 560
	view.SetSize(560, 750)
	expect(appFont())
	a.settings.AppTheme, width = materialDarkAppID, 1260
	view.SetSize(1260, 750)
	expect(appFont())
}

func TestCarbonLyricLocalHeadlineStack(t *testing.T) {
	fallback := "Native Test"
	plain := quotePlexMonoFamily + ", " + fallback
	for _, line := range []string{"\u041d\u043e\u0447\u044c", "\u0644\u064a\u0644", "\u591c", "Latin \u05e2", "123"} {
		if got := carbonLyricFamily(line, fallback); got != plain {
			t.Fatalf("non-Latin lyrics changed fallback: %q = %s", line, got)
		}
	}
	if got := carbonLyricFamily("A quiet evening", fallback); got != carbonLocalHeadlineFamilies+", "+plain {
		t.Fatalf("Latin lyrics do not try the system headline first: %s", got)
	}
}

// Opt in only on the workstation where Headline is actually installed.
func TestCarbonUsesInstalledHeadline(t *testing.T) {
	if os.Getenv("SPOTVERSE_EXPECT_NTYPE") != "1" {
		t.Skip("local Headline installation not required")
	}
	testLanguage(t, "en")
	a := newTestApp()
	a.settings.AppTheme, a.pal.identity = carbonThemeID, &carbonIdentity
	name := ""
	for _, f := range ui.FontFamilies() {
		for _, candidate := range strings.Split(carbonLocalHeadlineFamilies, ", ") {
			if !f.Registered && strings.EqualFold(f.Name, candidate) {
				name = f.Name
				break
			}
		}
	}
	if name == "" {
		t.Fatal("Windows did not expose an installed Headline family to the text renderer")
	}
	const sample = "Recently played Wide Waves 012345"
	img := func(family string) []byte {
		v := ui.NewTester(func(c *ui.Context) {
			ui.Column(c).Fill().Background(ui.Hex("#111111")).Children(func() {
				ui.Text(c, sample).Font(family).FontSize(28).FontWeight(500).TextColor(ui.Hex("#f5f2ed"))
			})
		}, 760, 70)
		v.Frame()
		return v.Image().Pix
	}
	actual, installed, geist := img(a.mainWindowTypeface()), img(name), img(carbonBodyFamily+", "+appFont())
	if !bytes.Equal(actual, installed) || bytes.Equal(actual, geist) {
		t.Fatal("Carbon rendered a different face instead of installed Headline")
	}
}
