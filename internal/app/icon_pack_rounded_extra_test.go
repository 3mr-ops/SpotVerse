package app

import (
	"bytes"
	"image/color"
	"strconv"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
)

func TestRoundedKeepsOriginalsAndCoversEverySemanticRole(t *testing.T) {
	if len(roundedSymbols) != 25 || len(roundedExtraGlyphs) != 68 || len(iconRegistry) != 93 {
		t.Fatalf("Rounded counts: originals=%d additions=%d semantic=%d", len(roundedSymbols), len(roundedExtraGlyphs), len(iconRegistry))
	}
	seen := map[*ui.SVG]IconID{}
	for _, id := range iconRegistry {
		chosen := iconVectorVariant("rounded", id.id)
		if old := roundedSymbols[id.mark]; old != nil {
			if chosen != old || roundedExtraGlyphs[id.id] != nil {
				t.Fatalf("the original %s was replaced", id.id)
			}
		} else if extra := roundedExtraGlyphs[id.id]; extra == nil || chosen != extra {
			t.Fatalf("the added %s fell back", id.id)
		}
		for _, mode := range []iconUse{{}, {tiny: true}, {native: true}, {native: true, highContrast: true}} {
			result := resolveAppIcon("rounded", id.id, mode)
			if result.fallback != iconNoFallback || result.svg == nil || result.svg != chosen || result.svg == id.mark {
				t.Fatalf("%s is not reliably rounded in %+v", id.id, mode)
			}
		}
		if previous, ok := seen[chosen]; ok {
			t.Fatalf("%s reused %s", id.id, previous)
		}
		seen[chosen] = id.id
	}
	if got := iconForPack("rounded", artistInstagramIcon); got != artistInstagramIcon {
		t.Fatal("Rounded changed an external brand mark")
	}
	var chosen *ui.SVG
	if n := testing.AllocsPerRun(30, func() {
		chosen = resolveAppIcon("rounded", iconIDReorderGrip, iconUse{}).svg
	}); n != 0 || chosen != roundedExtraGlyphs[iconIDReorderGrip] {
		t.Fatalf("steady-state resolver allocations = %g", n)
	}
}

func roundedRasterMask(art *ui.SVG, size int, ink color.NRGBA) []byte {
	pixels := art.Image(size, size, ink)
	mask := make([]byte, 0, size*size)
	for y := range size {
		for x := range size {
			mask = append(mask, pixels.RGBAAt(x, y).A)
		}
	}
	return mask
}

func TestRoundedOpticalSizesInOneInk(t *testing.T) {
	for _, size := range []int{14, 17, 40} {
		t.Run(strconv.Itoa(size), func(t *testing.T) {
			white, black := color.NRGBA{255, 255, 255, 255}, color.NRGBA{0, 0, 0, 255}
			seen := make(map[string]IconID, len(iconRegistry))
			for _, id := range iconRegistry {
				art := iconVectorVariant("rounded", id.id)
				if art == nil {
					t.Fatalf("%s has no Rounded rendition", id.id)
				}
				light := roundedRasterMask(art, size, white)
				dark := roundedRasterMask(art, size, black)
				if !bytes.Equal(light, dark) {
					t.Fatalf("%s changed silhouette with ink", id.id)
				}
				var marked, mass int
				for _, alpha := range light {
					mass += int(alpha)
					if alpha >= 120 {
						marked++
					}
				}
				if marked < max(4, size*size/32) || mass >= size*size*255*73/100 {
					t.Fatalf("%s did not retain both positive shape and open space: %d / %d", id.id, marked, mass)
				}
				for _, corner := range []int{0, size - 1, (size - 1) * size, size*size - 1} {
					if light[corner] >= 100 {
						t.Fatalf("%s clips into a canvas corner", id.id)
					}
				}
				if prior, ok := seen[string(light)]; ok {
					t.Fatalf("%s and %s read identically at %d px", id.id, prior, size)
				}
				seen[string(light)] = id.id

				// Full-size paint distinguishes real authoring from a hidden
				// default pass-through or reusing the other packs' artwork.
				if size == 40 && roundedExtraGlyphs[id.id] != nil {
					for _, comparison := range []string{"", lensIconPack, "instrument"} {
						other := resolveAppIcon(comparison, id.id, iconUse{}).svg
						if other != nil && bytes.Equal(light, roundedRasterMask(other, size, white)) {
							t.Fatalf("%s duplicates the %q rendition", id.id, comparison)
						}
					}
				}
			}
		})
	}
}

func TestRoundedControlStillClicksAndStaysQuietENAR(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			pack, clicks, frames := "", 0, 0
			label := l10n.T("Move up")
			v := ui.NewTester(func(c *ui.Context) {
				frames++
				theme := *c.Theme()
				theme.IconPack = pack
				c.SetTheme(&theme)
				ui.Row(c).Padding(12).Children(func() {
					iconButton(c.Key("move"), iconMoveUp, 17, ui.RGB(230, 230, 230), label).OnClick(func() { clicks++ })
				})
			}, 168, 60)
			if lang == "ar" {
				v.SetDirection(ui.RightToLeft)
			}
			v.SetPreferences(ui.Preferences{ReduceMotion: true})
			v.Frame()
			before, ok := v.Find(label)
			if !ok {
				t.Fatal("the labeled original control is missing")
			}
			base := bytes.Clone(v.Image().Pix)
			pack = "rounded"
			v.Frame()
			if after, ok := v.Find(label); !ok || after != before || bytes.Equal(base, v.Image().Pix) {
				t.Fatalf("pack switch changed control geometry or did not change the art: %+v / %+v", before, after)
			}
			click(t, v, label)
			if clicks != 1 {
				t.Fatal("the mark swallowed its action")
			}
			v.Move(82, 57)
			v.Frame()
			v.Advance(time.Second)
			settled := frames
			v.Advance(time.Second)
			if frames != settled {
				t.Fatal("a static Rounded mark requested ongoing frames")
			}
		})
	}
}
