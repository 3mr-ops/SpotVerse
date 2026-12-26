package app

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

var photoTransportProofIDs = [...]IconID{
	iconIDPause, iconIDPrev, iconIDNext, iconIDShuffle, iconIDSmartShuffle,
	iconIDRepeat, iconIDRepeat1, iconIDVolume, iconIDVolumeLow, iconIDMute, iconIDHeart, iconIDHeartFill,
}

func TestPhotographicTransportCutoutsAndSafety(t *testing.T) {
	if len(photoTransportAtlasPNG) == 0 || len(photoTransportAtlasPNG) > 72<<10 ||
		len(photoTransportSlots) != len(photoTransportProofIDs) {
		t.Fatalf("transport atlas exceeds its size or role budget: %d bytes, %d roles",
			len(photoTransportAtlasPNG), len(photoTransportSlots))
	}
	images := photoTransportImages()
	if images == nil || images != photoTransportImages() || photoTransportBitmaps() != photoTransportBitmaps() {
		t.Fatal("could not cache the transport cutouts")
	}
	for i, id := range photoTransportProofIDs {
		slot, ok := photoTransportSlots[id]
		if !ok || slot != i {
			t.Fatalf("wrong sequence for %s: %d / %d", id, slot, i)
		}
		img := images[slot]
		rect := photoTransportRect(slot)
		if img == nil || img.Bounds() != rect {
			t.Fatalf("wrong bounds for %s", id)
		}
		visible := 0
		for point := rect.Min; point.Y < rect.Max.Y; point.Y++ {
			for point.X = rect.Min.X; point.X < rect.Max.X; point.X++ {
				_, _, _, a := img.At(point.X, point.Y).RGBA()
				if (point.X-rect.Min.X < 3 || point.Y-rect.Min.Y < 3 || rect.Max.X-point.X <= 3 || rect.Max.Y-point.Y <= 3) && a != 0 {
					t.Fatalf("%s bleed outside its cell", id)
				}
				if a >= 32768 {
					visible++
				}
			}
		}
		if visible < 750 {
			t.Fatalf("%s loses its major shape in a small cell", id)
		}
		glyph := resolveAppIcon(photographicIconPack, id, iconUse{})
		native := resolveAppIcon(photographicIconPack, id, iconUse{native: true})
		if glyph.bitmap == nil || glyph.fallback != iconNoFallback || native.raster != img || native.fallback != iconNoFallback {
			t.Fatalf("%s is not correctly routed to both view and native host", id)
		}
		if w, h := glyph.bitmap.Size(); w != photoTransportSide || h != photoTransportSide {
			t.Fatalf("%s bitmap size changed: %d×%d", id, w, h)
		}
		for _, protected := range []struct {
			use  iconUse
			want iconFallback
		}{
			{iconUse{highContrast: true}, iconFallbackContrast},
			{iconUse{highContrast: true, native: true}, iconFallbackContrast},
			{iconUse{tiny: true}, iconFallbackTiny},
		} {
			r := resolveAppIcon(photographicIconPack, id, protected.use)
			if r.svg != iconDefaultsByID[id] || r.bitmap != nil || r.raster != nil || r.fallback != protected.want {
				t.Fatalf("%s lost monochrome fallback reason %v", id, protected.want)
			}
		}
	}
}

func TestPhotographicTransportAt17And40DIPs(t *testing.T) {
	for _, skin := range []struct {
		name      string
		base      *ui.Theme
		fill, ink ui.Color
	}{
		{"light", ui.LightTheme(), ui.Hex("#f4efe5"), ui.Hex("#131313")},
		{"dark", ui.DarkTheme(), ui.Hex("#161b26"), white},
	} {
		t.Run(skin.name, func(t *testing.T) {
			const cell, w, h = 48, 48 * len(photoTransportProofIDs), 84
			v := ui.NewTesterWith(func(c *ui.Context) {
				theme := *skin.base
				theme.IconPack = photographicIconPack
				c.SetTheme(&theme)
				ui.Column(c).Size(float32(w), h).Background(skin.fill).Children(func() {
					for _, dip := range []float32{17, 40} {
						ui.Row(c.Key(dip)).Direction(ui.LeftToRight).Width(float32(w)).Height(dip + 8).Children(func() {
							for _, id := range photoTransportProofIDs {
								ui.Box(c.Key(id)).Size(cell, dip+8).Center().Children(func() {
									identityIconAt(c, iconDefaultsByID[id], dip).TextColor(skin.ink)
								})
							}
						})
					}
				})
			}, w, h, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			pixels := v.Image()
			bg := pixels.RGBAAt(0, 0)
			for i, id := range photoTransportProofIDs {
				strong := 0
				for y := 0; y < 25; y++ {
					for x := i * cell; x < (i+1)*cell; x++ {
						c := pixels.RGBAAt(x, y)
						delta := absPhotoDelta(int(bg.R)-int(c.R)) + absPhotoDelta(int(bg.G)-int(c.G)) + absPhotoDelta(int(bg.B)-int(c.B))
						if delta > 90 {
							strong++
						}
					}
				}
				if strong < 30 {
					t.Errorf("%s reads as washed out at 17 DIPs: %d visible pixels", id, strong)
				}
			}
			saveTestFrame(t, v, "photographic-transport-"+skin.name+".png")
		})
	}
}

func absPhotoDelta(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
