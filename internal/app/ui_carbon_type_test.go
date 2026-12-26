package app

import (
	"image"
	"math"
	"testing"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
)

func TestCarbonDottedDisplayGlyphs(t *testing.T) {
	for text, want := range map[string]bool{
		"Your shortcuts": true, "12:04": true, "Écoutes": true,
		"": false, "…": false, "الكلمات": false, "50 أغنية": false,
		"Your كلمات": false, "東京": false,
	} {
		if got := carbonDisplaySupported(text); got != want {
			t.Errorf("dotted display support for %q: got %t, want %t", text, got, want)
		}
	}
	testLanguage(t, "en")
	const label = "NOW PLAYING"
	var useDot bool
	render := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(15).Background(ui.Hex("#121212")).Children(func() {
			line := ui.Text(c, label).TextColor(ui.Hex("#F5F2ED")).FontSize(40).FontWeight(700)
			if useDot {
				carbonDisplay(c, line, label, 40)
			}
		})
	}, 420, 116)
	render.Frame()
	body := carbonInkIslands(render.Image(), carbonTextBounds(t, render, label))
	useDot = true
	render.Frame()
	dots := carbonInkIslands(render.Image(), carbonTextBounds(t, render, label))
	if dots < 24 || dots < 2*body {
		t.Fatalf("the real UI text did not render separated dot glyphs: native=%d dot=%d", body, dots)
	}
	found := false
	for _, family := range ui.FontFamilies() {
		found = found || family.Name == carbonDisplayFamily && family.Registered
	}
	if !found {
		t.Fatal("Doto is not available in the active font registry")
	}
	saveTestFrame(t, render, "carbon-doto-real-glyphs.png")
	render.SetPreferences(ui.Preferences{ReduceMotion: true, HighContrast: true})
	render.Frame()
	if solid := carbonInkIslands(render.Image(), carbonTextBounds(t, render, label)); solid >= dots {
		t.Fatalf("high contrast did not restore filled letters: solid=%d dot=%d", solid, dots)
	}
}

func carbonTextBounds(t *testing.T, render *ui.Tester, label string) ui.Rect {
	t.Helper()
	r, ok := render.Find(label)
	if !ok || r.W <= 0 || r.H <= 0 {
		t.Fatalf("no visible text bounds for %q: %+v", label, r)
	}
	return r
}

// Count bright components of the rendered letters, not the font's nominal
// family name. A fallback can succeed at registration but draw solid letters.
func carbonInkIslands(img image.Image, r ui.Rect) int {
	bounds := img.Bounds().Intersect(image.Rect(int(math.Floor(float64(r.X))), int(math.Floor(float64(r.Y))),
		int(math.Ceil(float64(r.X+r.W))), int(math.Ceil(float64(r.Y+r.H)))))
	seen := map[image.Point]bool{}
	total := 0
	neighbors := [8]image.Point{{X: -1}, {X: 1}, {Y: -1}, {Y: 1}, {X: -1, Y: -1}, {X: -1, Y: 1}, {X: 1, Y: -1}, {X: 1, Y: 1}}
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			seed := image.Pt(x, y)
			if seen[seed] {
				continue
			}
			queue := []image.Point{seed}
			size := 0
			for i := 0; i < len(queue); i++ {
				at := queue[i]
				if seen[at] || !at.In(bounds) {
					continue
				}
				seen[at] = true
				r, g, b, _ := img.At(at.X, at.Y).RGBA()
				if min(r, g, b) < 0xA000 {
					continue
				}
				size++
				for _, d := range neighbors {
					queue = append(queue, at.Add(d))
				}
			}
			// Suppress single antialias noise pixels; each 40dp dot is
			// several bright pixels wide.
			if size >= 2 {
				total++
			}
		}
	}
	return total
}

func TestCarbonAccentInAppearanceENAR(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			a := newTestApp()
			a.settings = defaultSettings()
			a.settings.AppTheme, a.settings.Language = carbonThemeID, lang
			a.route = route{page: pageSettings}
			a.settingsQuery = l10n.T("Theme colors")
			render := ui.NewTester(a.view, 850, 680)
			render.SetPreferences(ui.Preferences{ReduceMotion: true})
			if lang == "ar" {
				render.SetDirection(ui.RightToLeft)
			}
			render.Frame()
			base := a.pal
			red := ui.Hex(carbonAccentHex)
			if base.accent != red || themeColorSwatches[0].color == red {
				t.Fatal("Carbon did not receive its own default red")
			}
			for _, surface := range []ui.Color{base.bg, base.sidebar, base.identity.raised, base.identity.nowPlaying} {
				if surface.R != surface.G || surface.G != surface.B || paletteContrast(red, surface) < 4.5 {
					t.Fatalf("Carbon accent or monochrome contrast lost on %v", surface)
				}
			}
			if paletteContrast(base.onAccent, red) < 4.5 ||
				paletteContrast(base.identity.onSelected, base.identity.selected) < 7 ||
				paletteContrast(red, base.identity.selected) >= 3 {
				t.Fatal("Carbon must use dark ink on the ivory surface, not red")
			}
			click(t, render, l10n.T("Edit"))
			render.Frame()
			primary, ok := render.AccessByRole(ui.RoleColorWell, l10n.T("Primary color"))
			if !ok || primary.Value != carbonAccentHex {
				t.Fatalf("default primary color not exposed in the real Appearance pane: %+v", primary)
			}
			render.ClickAt(primary.Bounds.X+primary.Bounds.W/2, primary.Bounds.Y+primary.Bounds.H/2)
			render.Frame()
			opt, ok := render.AccessByRole(ui.RoleOption, l10n.T("Red"))
			if !ok || !opt.Selected || !opt.Focusable {
				t.Fatalf("the exact signal red preset is not selected or accessible: %+v", opt)
			}
			saveTestFrame(t, render, "carbon-doto-color-picker-"+lang+".png")
			click(t, render, l10n.T("Mint"))
			render.Frame()
			if got := a.settings.ThemeColors[carbonThemeID]; got.Primary != "#49CEAA" || got.Secondary != "" ||
				a.pal.accent != ui.Hex("#49CEAA") || a.pal.identity.selected != base.identity.selected ||
				a.pal.identity.raised != base.identity.raised || a.settings.AppTheme != carbonThemeID {
				t.Fatalf("accent remodelled monochrome surfaces or changed the wrong setting: %#v", got)
			}
			click(t, render, l10n.T("Red"))
			render.Frame()
			if a.pal.accent != red || a.settings.ThemeColors[carbonThemeID].Primary != carbonAccentHex {
				t.Fatal("red swatch did not restore Carbon's exact accent")
			}
			click(t, render, l10n.T("Restore theme colors"))
			render.Frame()
			if a.pal != base || a.settings.ThemeColors[carbonThemeID] != (themeColorSet{}) || len(a.settings.ThemeColors) != 1 {
				t.Fatal("restoring colors changed another theme or missed the exact stock palette")
			}
		})
	}
}
