package app

import (
	"fmt"
	"image"
	"testing"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
)

func TestPinpointFullOriginalRegistry(t *testing.T) {
	if len(pinpointGlyphs) != 20 || len(pinpointExtraGlyphs) != 73 || len(iconRegistry) != 93 {
		t.Fatalf("Pinpoint must keep its original 20 and fill the remaining roles: %d + %d / %d", len(pinpointGlyphs), len(pinpointExtraGlyphs), len(iconRegistry))
	}
	seen := map[*ui.SVG]IconID{}
	for _, def := range iconRegistry {
		r := resolveAppIcon(pinpointIconPack, def.id, iconUse{})
		if r.svg == nil || r.svg == def.mark || r.fallback != iconNoFallback || len(r.svg.Unsupported()) != 0 {
			t.Errorf("%s is not a supported, original Pinpoint mark", def.id)
			continue
		}
		if previous, found := seen[r.svg]; found {
			t.Errorf("%s shares the mark for %s", def.id, previous)
		}
		seen[r.svg] = def.id
		if original := pinpointGlyphs[def.mark]; original != nil && r.svg != original {
			t.Errorf("%s replaces an original packed mark", def.id)
		}
		for _, use := range []iconUse{{highContrast: true}, {tiny: true}, {native: true}} {
			other := resolveAppIcon(pinpointIconPack, def.id, use)
			if other.svg != r.svg || other.fallback != iconNoFallback || other.bitmap != nil || other.raster != nil {
				t.Errorf("%s changes Pinpoint identity at %+v", def.id, use)
			}
		}
	}
	for _, mark := range []*ui.SVG{artistInstagramIcon, artistXIcon, artistFacebookIcon, artistWikipediaIcon} {
		if iconForPack(pinpointIconPack, mark) != mark {
			t.Fatal("Pinpoint replaced a fixed external trademark")
		}
	}
}

func TestPinpointAllNativeSilhouettesAtControlSize(t *testing.T) {
	const cols = 12
	const rows = (len(iconRegistry) + cols - 1) / cols
	cases := []struct {
		dip  int
		dark bool
	}{{14, true}, {17, true}, {17, false}, {40, true}}
	for _, tc := range cases {
		bg, ink, polarity := ui.RGB(255, 255, 255), ui.RGB(0, 0, 0), "light"
		if tc.dark {
			bg, ink, polarity = ink, bg, "dark"
		}
		t.Run(fmt.Sprintf("%d-%s", tc.dip, polarity), func(t *testing.T) {
			cell := tc.dip + 8
			w, h := cols*cell, rows*cell
			panel := ui.NewTesterWith(func(c *ui.Context) {
				theme := *c.Theme()
				theme.IconPack = pinpointIconPack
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
			}, w, h, ui.TesterOptions{Dark: tc.dark, Preferences: ui.Preferences{ReduceMotion: true, HighContrast: true}})
			pixels := panel.Image()
			seen := map[string]IconID{}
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
				if count < 4 {
					t.Errorf("%s has too little visible ink at %d DIPs: %d", def.id, tc.dip, count)
				}
				if previous, found := seen[string(mask)]; found {
					t.Errorf("%s and %s share a silhouette at %d DIPs", previous, def.id, tc.dip)
				}
				seen[string(mask)] = def.id
			}
			saveTestFrame(t, panel, fmt.Sprintf("pinpoint-all-%d-dip-%s.png", tc.dip, polarity))
		})
	}
}

func TestPinpointCompactMiniKeepsRealControls(t *testing.T) {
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
			defaultView := view.Image()
			before := image.NewRGBA(defaultView.Bounds())
			copy(before.Pix, defaultView.Pix)
			labels := [...]string{"Previous", "Play/Pause", "Next", "Volume", "Settings"}
			var bounds [len(labels)]ui.Rect
			for i, label := range labels {
				var ok bool
				bounds[i], ok = view.Find(l10n.T(label))
				if !ok || bounds[i].W <= 0 || bounds[i].H <= 0 {
					t.Fatalf("missing standard %q control: %+v", label, bounds[i])
				}
			}

			a.settings.IconPack = pinpointIconPack
			view.Frame()
			view.Frame()
			pinpoint := view.Image()
			for i, label := range labels {
				b, ok := view.Find(l10n.T(label))
				if !ok || b != bounds[i] {
					t.Errorf("Pinpoint moved or lost %q: %+v vs %+v", label, b, bounds[i])
					continue
				}
				crop := image.Rect(int(b.X), int(b.Y), int(b.X+b.W), int(b.Y+b.H)).Intersect(before.Bounds())
				if changed := iconRouteChangedPixels(before, pinpoint, crop); changed < 4 {
					t.Errorf("Pinpoint did not redraw the %q icon (%d pixels changed)", label, changed)
				}
			}
			saveTestFrame(t, view, "pinpoint-compact-mini-"+lang+".png")
		})
	}
}
