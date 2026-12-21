package app

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
)

func TestPresscutCompleteRegistry(t *testing.T) {
	if len(presscutGlyphs) != 32 || len(presscutExtraGlyphs) != 61 || len(iconRegistry) != 93 {
		t.Fatalf("unexpected original / companion / registered role counts: %d / %d / %d", len(presscutGlyphs), len(presscutExtraGlyphs), len(iconRegistry))
	}
	seen := map[*ui.SVG]IconID{}
	for _, def := range iconRegistry {
		old, extra := presscutGlyphs[def.mark], presscutExtraGlyphs[def.id]
		if (old == nil) == (extra == nil) {
			t.Fatalf("%s must be in exactly one Presscut collection", def.id)
		}
		want := old
		if want == nil {
			want = extra
		}
		if owner, ok := seen[want]; ok {
			t.Fatalf("%s and %s share artwork", def.id, owner)
		}
		seen[want] = def.id
		for _, mode := range []iconUse{{}, {tiny: true}, {highContrast: true}, {native: true}, {highContrast: true, native: true, tiny: true}} {
			r := resolveAppIcon(presscutIconPack, def.id, mode)
			if r.svg != want || r.svg == def.mark || r.fallback != iconNoFallback || r.bitmap != nil || r.raster != nil || len(r.svg.Unsupported()) != 0 {
				t.Fatalf("%s failed source identity, SVG support or routing in %+v", def.id, mode)
			}
		}
	}
	for _, mark := range []*ui.SVG{artistInstagramIcon, artistXIcon, artistFacebookIcon, artistWikipediaIcon} {
		if iconForPack(presscutIconPack, mark) != mark {
			t.Fatal("fixed external artwork changed")
		}
	}
	for _, size := range []int{14, 17, 40} {
		seenMasks := make(map[string]IconID, len(iconRegistry))
		for _, def := range iconRegistry {
			art := iconVectorVariant(presscutIconPack, def.id)
			black := roundedRasterMask(art, size, color.NRGBA{A: 255})
			white := roundedRasterMask(art, size, color.NRGBA{255, 255, 255, 255})
			if !bytes.Equal(black, white) {
				t.Fatalf("%s changes shape with ink at %d DIP", def.id, size)
			}
			// Binary masks require recognizable shape differences, not
			// one fractional pixel in an otherwise identical asset.
			mask := make([]byte, len(black))
			ink := 0
			for i, alpha := range black {
				if alpha >= 120 {
					mask[i] = 1
					ink++
				}
			}
			if ink < size*size/32 || ink > size*size*4/5 {
				t.Fatalf("lost silhouette or paper margin: %s (%d solid pixels at %d)", def.id, ink, size)
			}
			if prior, ok := seenMasks[string(mask)]; ok {
				t.Fatalf("%s and %s read identically at %d DIP", prior, def.id, size)
			}
			seenMasks[string(mask)] = def.id
			if presscutExtraGlyphs[def.id] != nil && bytes.Equal(black, roundedRasterMask(def.mark, size, color.NRGBA{A: 255})) {
				t.Fatalf("%s merely reproduces the default at %d DIP", def.id, size)
			}
		}
	}
	var result *ui.SVG
	if n := testing.AllocsPerRun(30, func() {
		result = resolveAppIcon(presscutIconPack, iconIDResizeGrip, iconUse{tiny: true}).svg
	}); n != 0 || result != presscutExtraGlyphs[iconIDResizeGrip] {
		t.Fatalf("static Presscut lookup returned a fallback or allocated: %v", n)
	}
}

// Use the actual saved-friend controls, not a row of samples. Copy and Trash
// are both companion drawings. A pack change must redraw those two controls,
// leave their hit targets alone and keep a local removal local in both locales.
func TestPresscutCompleteFriendControlsENAR(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		for _, small := range []bool{false, true} {
			size := "wide"
			if small {
				size = "compact"
			}
			t.Run(lang+"/"+size, func(t *testing.T) {
				testLanguage(t, lang)
				a := newTestApp()
				a.settings = defaultSettings()
				a.settings.path = filepath.Join(t.TempDir(), "presscut-fixture.json")
				saved := friendShortcut{ID: "presscut-fixture", Alias: "Mira"}
				a.settings.Friends = []friendShortcut{saved}
				a.profile = nil
				a.route = route{page: pageFriends}
				a.settings.AppTheme = "midnight"
				var v *ui.Tester
				if small {
					v = ui.NewTester(func(c *ui.Context) {
						theme := *c.Theme()
						theme.IconPack = a.settings.IconPack
						c.SetTheme(&theme)
						a.pal = paletteFor(c.Theme())
						ui.Column(c).FillWidth().Background(a.pal.bg).Children(func() {
							for _, row := range a.settings.Friends {
								a.friendRow(c.Key(row.ID), row, a.friendIdentity(row, ""))
							}
						})
					}, 375, 210)
				} else {
					v = ui.NewTester(a.view, 1200, 900)
				}
				if lang == "ar" {
					v.SetDirection(ui.RightToLeft)
				}
				v.SetPreferences(ui.Preferences{ReduceMotion: true, HighContrast: true})
				v.Frame()
				v.Frame()
				labels := []string{l10n.T("Copy link") + ": " + saved.Alias, l10n.T("Remove profile") + ": " + saved.Alias}
				bounds := make([]ui.Rect, len(labels))
				for i, label := range labels {
					r, ok := v.Find(label)
					if !ok || r.W <= 0 || r.H <= 0 {
						t.Fatalf("missing standard %q: %+v", label, r)
					}
					bounds[i] = r
				}
				old := v.Image()
				before := image.NewRGBA(old.Bounds())
				copy(before.Pix, old.Pix)
				a.settings.IconPack = presscutIconPack
				v.Frame()
				v.Frame()
				for i, label := range labels {
					b, ok := v.Find(label)
					if !ok || b != bounds[i] {
						t.Fatalf("pack lost or moved %q: %+v vs %+v", label, b, bounds[i])
					}
					box := image.Rect(int(b.X), int(b.Y), int(b.X+b.W), int(b.Y+b.H)).Intersect(before.Bounds())
					if change := iconRouteChangedPixels(before, v.Image(), box); change < 4 {
						t.Fatalf("Presscut not painted in %q: %d pixels", label, change)
					}
				}
				saveTestFrame(t, v, fmt.Sprintf("presscut-friend-controls-%s-%s.png", lang, size))
				click(t, v, labels[1])
				if len(a.settings.Friends) != 0 {
					t.Fatal("the re-skinned remove control no longer removes the fixture")
				}
			})
		}
	}
}
