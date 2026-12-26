package app

import (
	"fmt"
	"image"
	"testing"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
)

func TestLensFullOriginalRegistry(t *testing.T) {
	if len(lensGlyphs) != 20 || len(lensExtraGlyphs) != 73 || len(iconRegistry) != 93 {
		t.Fatalf("Lens should preserve its core and fill the remaining registry: %d + %d / %d", len(lensGlyphs), len(lensExtraGlyphs), len(iconRegistry))
	}
	seen := map[*ui.SVG]IconID{}
	for _, def := range iconRegistry {
		r := resolveAppIcon(lensIconPack, def.id, iconUse{})
		if r.svg == nil || r.svg == def.mark || r.fallback != iconNoFallback || len(r.svg.Unsupported()) != 0 {
			t.Errorf("%s is not a supported, original Lens mark", def.id)
			continue
		}
		if previous, found := seen[r.svg]; found {
			t.Errorf("%s shares the mark for %s", def.id, previous)
		}
		seen[r.svg] = def.id
		for _, use := range []iconUse{{highContrast: true}, {tiny: true}, {native: true}} {
			other := resolveAppIcon(lensIconPack, def.id, use)
			if other.svg != r.svg || other.fallback != iconNoFallback || other.bitmap != nil || other.raster != nil {
				t.Errorf("%s does not stay the same one-ink mark at %+v", def.id, use)
			}
		}
	}
	for _, mark := range []*ui.SVG{artistInstagramIcon, artistXIcon, artistFacebookIcon, artistWikipediaIcon} {
		if iconForPack(lensIconPack, mark) != mark {
			t.Fatal("Lens altered a fixed external trademark")
		}
	}
}

func TestLensFamiliesKeepDistinctNativeSilhouettesAtControlSize(t *testing.T) {
	pairs := [][2]IconID{
		{iconIDLock, iconIDUnlock},
		{iconIDBack, iconIDForward},
		{iconIDSidebarArrowLeft, iconIDSidebarArrowRight},
		{iconIDSmartShuffle, iconIDShuffle},
		{iconIDRepeat, iconIDRepeat1},
		{iconIDRecordMode, iconIDDiscMode},
		{iconIDExpand, iconIDShrink},
		{iconIDResizeGrip, iconIDReorderGrip},
	}
	for _, size := range []int{14, 17, 40} {
		t.Run(fmt.Sprint(size), func(t *testing.T) {
			cell := size + 8
			w := cell * len(pairs) * 2
			view := ui.NewTesterWith(func(c *ui.Context) {
				theme := *c.Theme()
				theme.IconPack = lensIconPack
				c.SetTheme(&theme)
				ui.Row(c).Direction(ui.LeftToRight).Size(float32(w), float32(cell)).Background(ui.Hex("#000000")).Children(func() {
					for i, pair := range pairs {
						for j, id := range pair {
							ui.Box(c.Key(i*2+j)).Size(float32(cell), float32(cell)).Center().Children(func() {
								identityIcon(c.Key(id), iconDefaultsByID[id]).Size(float32(size), float32(size)).TextColor(ui.Hex("#ffffff"))
							})
						}
					}
				})
			}, w, cell, ui.TesterOptions{Dark: true, Preferences: ui.Preferences{ReduceMotion: true, HighContrast: true}})
			im := view.Image()
			for i, pair := range pairs {
				var aCount, bCount, union, different int
				for y := range cell {
					for x := range cell {
						a, _, _, _ := im.At((i*2)*cell+x, y).RGBA()
						b, _, _, _ := im.At((i*2+1)*cell+x, y).RGBA()
						if a > 6200 {
							aCount++
						}
						if b > 6200 {
							bCount++
						}
						if max(a, b) > 6200 {
							union++
						}
						if max(a, b)-min(a, b) > 7000 {
							different++
						}
					}
				}
				if aCount < 15 || bCount < 15 || different*100 < union*10 {
					t.Errorf("Lens %s / %s blurred together at %d DIPs: %d/%d ink, %d/%d change", pair[0], pair[1], size, aCount, bCount, different, union)
				}
			}
			saveTestFrame(t, view, fmt.Sprintf("lens-states-%d-dip.png", size))
		})
	}
}

func TestLensCompactMiniUsesOwnArtWithoutMovingControls(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			a := iconRouteFixture()
			view := ui.NewTester(a.miniView, 418, 125)
			if lang == "ar" {
				view.SetDirection(ui.RightToLeft)
			}
			view.SetPreferences(ui.Preferences{ReduceMotion: true, HighContrast: true})
			view.Frame()
			view.Frame()

			standard := view.Image()
			before := image.NewRGBA(standard.Bounds())
			copy(before.Pix, standard.Pix)
			labels := [...]string{"Previous", "Play/Pause", "Next", "Volume", "Settings"}
			var bounds [len(labels)]ui.Rect
			for i, label := range labels {
				var ok bool
				bounds[i], ok = view.Find(l10n.T(label))
				if !ok || bounds[i].W <= 0 || bounds[i].H <= 0 {
					t.Fatalf("standard compact control %q is missing: %+v", label, bounds[i])
				}
			}

			a.settings.IconPack = lensIconPack
			view.Frame()
			view.Frame()
			lens := view.Image()
			for i, label := range labels {
				b, ok := view.Find(l10n.T(label))
				if !ok || b != bounds[i] {
					t.Errorf("Lens moved or lost compact control %q: %+v vs %+v", label, b, bounds[i])
					continue
				}
				crop := image.Rect(int(b.X), int(b.Y), int(b.X+b.W), int(b.Y+b.H)).Intersect(before.Bounds())
				if changed := iconRouteChangedPixels(before, lens, crop); changed < 4 {
					t.Errorf("compact Lens did not redraw the %q icon (%d pixels changed)", label, changed)
				}
			}
			saveTestFrame(t, view, "lens-compact-mini-"+lang+".png")
		})
	}
}
