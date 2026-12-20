package app

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"testing"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
)

func TestDotMatrixThemeIconsPreservesItsOriginalsAndCompletesTheRegistry(t *testing.T) {
	const pack = dotMatrixTheme
	if len(matrixGlyphs) != 8 || len(matrixLEDExtraGlyphs) != 85 || len(iconRegistry) != 93 {
		t.Fatalf("Dot Matrix Theme icons coverage: %d originals + %d additions for %d roles",
			len(matrixGlyphs), len(matrixLEDExtraGlyphs), len(iconRegistry))
	}
	seen := make(map[*ui.SVG]IconID, len(iconRegistry))
	for _, def := range iconRegistry {
		id := def.id
		want := matrixGlyphs[def.mark]
		extra := matrixLEDExtraGlyphs[id]
		if want == nil {
			want = extra
		} else if extra != nil {
			t.Fatalf("%s attempts to replace an original Theme icon", id)
		}
		if want == nil || want == def.mark || len(want.Unsupported()) != 0 {
			t.Fatalf("%s lost its independent, supported mark", id)
		}
		if prior, ok := seen[want]; ok {
			t.Fatalf("%s shares the mark for %s", id, prior)
		}
		seen[want] = id
		for _, mode := range []iconUse{{}, {tiny: true}, {native: true}, {native: true, highContrast: true}} {
			actual := resolveAppIcon(pack, id, mode)
			if actual.svg != want || actual.bitmap != nil || actual.raster != nil || actual.fallback != iconNoFallback {
				t.Fatalf("%s did not resolve to the chosen mark in %+v", id, mode)
			}
		}
		if extra == nil {
			continue
		}
		const size = 40
		ink := color.NRGBA{255, 255, 255, 255}
		pixels := roundedRasterMask(want, size, ink)
		for _, other := range []string{"", "rounded", "instrument", presscutIconPack, lensIconPack, pinpointIconPack, "studio-line"} {
			comparison := resolveAppIcon(other, id, iconUse{}).svg
			if comparison != nil && bytes.Equal(pixels, roundedRasterMask(comparison, size, ink)) {
				t.Errorf("%s reused %q artwork", id, other)
			}
		}
	}
	for _, mark := range []*ui.SVG{artistInstagramIcon, artistXIcon, artistFacebookIcon, artistWikipediaIcon} {
		if iconForPack(pack, mark) != mark {
			t.Fatal("Dot Matrix Theme icons changed an external brand mark")
		}
	}
	if got := testing.AllocsPerRun(30, func() {
		_ = resolveAppIcon(pack, iconIDReorderGrip, iconUse{})
	}); got != 0 {
		t.Fatalf("steady-state Dot Matrix Theme icons lookup allocated: %v", got)
	}
}


func TestDotMatrixThemeIconsRemainImplicitAndIndependent(t *testing.T) {
	s := defaultSettings()
	s.AppTheme = dotMatrixTheme
	s.IconPack = ""
	options, selected := iconPackChoices(&s)
	if effectiveIconPack(&s) != dotMatrixTheme || selected != 0 || options[0].id != "" {
		t.Fatal("Theme icons stopped following the current theme's default")
	}
	for _, entry := range options {
		if entry.id == dotMatrixTheme {
			t.Fatal("the theme-only pack gained an explicit picker option")
		}
	}
	s.IconPack = pinpointIconPack
	if effectiveIconPack(&s) != pinpointIconPack {
		t.Fatal("Dot Matrix overrode an explicitly selected pack")
	}
	s.IconPack = ""
	s.AppTheme = studioPaperTheme
	if effectiveIconPack(&s) != "" || resolveAppIcon("", iconIDReorderGrip, iconUse{}).svg != iconReorderGrip {
		t.Fatal("implicit theme icons leaked outside Dot Matrix")
	}
}

func TestDotMatrixThemeIconsAllNativeDIPSilhouettes(t *testing.T) {
	const cols = 12
	const rows = (len(iconRegistry) + cols - 1) / cols
	cases := []struct {
		dip                int
		dark, highContrast bool
	}{{14, true, true}, {17, true, false}, {17, false, false}, {40, false, true}}
	for _, tc := range cases {
		bg, ink, mode := ui.RGB(255, 255, 255), ui.RGB(0, 0, 0), "light"
		if tc.dark {
			bg, ink, mode = ink, bg, "dark"
		}
		t.Run(fmt.Sprintf("%d-%s", tc.dip, mode), func(t *testing.T) {
			cell := tc.dip + 8
			w, h := cols*cell, rows*cell
			panel := ui.NewTesterWith(func(c *ui.Context) {
				theme := *c.Theme()
				theme.IconPack = dotMatrixTheme
				c.SetTheme(&theme)
				ui.Column(c).Size(float32(w), float32(h)).Background(bg).Children(func() {
					for y := range rows {
						ui.Row(c.Key(y)).Size(float32(w), float32(cell)).Direction(ui.LeftToRight).Children(func() {
							begin, end := y*cols, min((y+1)*cols, len(iconRegistry))
							for _, def := range iconRegistry[begin:end] {
								ui.Box(c.Key(def.id)).Size(float32(cell), float32(cell)).Center().Children(func() {
									identityIcon(c.Key("mark"), def.mark).Size(float32(tc.dip), float32(tc.dip)).TextColor(ink)
								})
							}
						})
					}
				})
			}, w, h, ui.TesterOptions{Dark: tc.dark, Preferences: ui.Preferences{ReduceMotion: true, HighContrast: tc.highContrast}})
			pixels := panel.Image()
			seen := make(map[string]IconID, len(iconRegistry))
			for i, def := range iconRegistry {
				mask := make([]byte, cell*cell)
				left, top, count := (i%cols)*cell, (i/cols)*cell, 0
				for y := range cell {
					for x := range cell {
						r, _, _, _ := pixels.At(left+x, top+y).RGBA()
						if !tc.dark {
							r = 65535 - r
						}
						if r > 6200 {
							mask[y*cell+x] = 1
							count++
						}
					}
				}
				if count < 4 || count > tc.dip*tc.dip*3/4 {
					t.Errorf("%s did not retain both ink and open space: %d pixels at %d DIPs", def.id, count, tc.dip)
				}
				if prior, ok := seen[string(mask)]; ok {
					t.Errorf("%s and %s share a silhouette at %d DIPs", prior, def.id, tc.dip)
				}
				seen[string(mask)] = def.id
			}
			saveTestFrame(t, panel, fmt.Sprintf("dot-matrix-theme-icons-all-%d-dip-%s.png", tc.dip, mode))
		})
	}
}

func TestDotMatrixThemeIconsUpdatesRealShellAndCompactControlsENAR(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			a := iconRouteFixture()
			a.route = route{page: pageSettings}
			a.settingsSection = settingsAppearance
			a.settings.AppTheme = dotMatrixTheme
			verify := func(t *testing.T, draw func(*ui.Context), w, h int, highContrast bool, name string, labels ...string) {
				t.Helper()
				view := ui.NewTesterWith(draw, w, h, ui.TesterOptions{
					Dark: lang == "en", Preferences: ui.Preferences{ReduceMotion: true, HighContrast: highContrast},
				})
				if lang == "ar" {
					view.SetDirection(ui.RightToLeft)
				}
				a.settings.IconPack = "rounded"
				view.Frame()
				view.Frame()
				base := view.Image()
				before := image.NewRGBA(base.Bounds())
				copy(before.Pix, base.Pix)
				bounds := make([]ui.Rect, len(labels))
				for i, label := range labels {
					var ok bool
					bounds[i], ok = view.Find(l10n.T(label))
					if !ok || bounds[i].W <= 0 || bounds[i].H <= 0 {
						t.Fatalf("explicit-pack %q control missing at %+v", label, bounds[i])
					}
				}
				a.settings.IconPack = ""
				view.Frame()
				view.Frame()
				after := view.Image()
				for i, label := range labels {
					got, ok := view.Find(l10n.T(label))
					if !ok || got != bounds[i] {
						t.Fatalf("Dot Matrix Theme icons moved %q from %+v to %+v", label, bounds[i], got)
					}
					r := image.Rect(int(got.X), int(got.Y), int(got.X+got.W), int(got.Y+got.H)).Intersect(before.Bounds())
					if n := iconRouteChangedPixels(before, after, r); n < 4 {
						t.Errorf("Dot Matrix Theme icons did not redraw %q: %d pixels", label, n)
					}
				}
				saveTestFrame(t, view, "dot-matrix-theme-icons-"+name+"-"+lang+".png")
			}
			t.Run("shell", func(t *testing.T) {
				verify(t, a.view, 1200, 850, false, "shell", "Previous", "Play/Pause", "Next", "Daily picks", "Charts", "Browse", "Recently played")
			})
			t.Run("compact", func(t *testing.T) {
				verify(t, a.miniView, 418, 125, true, "mini", "Previous", "Play/Pause", "Next", "Volume")
			})
		})
	}
}
