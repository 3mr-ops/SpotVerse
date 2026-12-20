package app

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
)

func TestPhotoSupplementEligibleRegistryAndTransparentCells(t *testing.T) {
	if len(photoTiles) != 9 || len(photoTransportSlots) != 12 || len(photoSupplementByID) != 71 ||
		len(iconRegistry) != 93 || !photoPackIsPartial {
		t.Fatalf("unexpected authored Photo coverage: %d + %d + %d for %d roles",
			len(photoTiles), len(photoTransportSlots), len(photoSupplementByID), len(iconRegistry))
	}
	const side = photoSupplementSide
	seen := make(map[[32]byte]IconID, len(photoSupplementByID))
	legacy, authored := 0, 0
	for _, def := range iconRegistry {
		id := def.id
		slot, added := photoSupplementByID[id]
		isLegacy := legacyPhotoIconAuthored(id)
		if isLegacy {
			legacy++
		}
		if added && isLegacy {
			t.Fatalf("%s would override an original Photo asset", id)
		}
		if photoIconAuthored(id) {
			authored++
		} else if id != iconIDExitFullScreen {
			t.Fatalf("%s unexpectedly lacks authored Photo art", id)
		}
		native := resolveAppIcon(photographicIconPack, id, iconUse{native: true})
		if id == iconIDExitFullScreen {
			if native.fallback != iconFallbackUnmapped || native.svg != def.mark || native.raster != nil {
				t.Fatal("Exit Full Screen should retain its explicit SVG fallback")
			}
			continue
		}
		if native.fallback != iconNoFallback || native.raster == nil || native.bitmap != nil {
			t.Fatalf("%s lacks its eligible native Photo cutout", id)
		}
		if !added {
			continue
		}
		if again := slot.resolve(true); again.raster != native.raster {
			t.Fatalf("%s rebuilt a cached native source", id)
		}
		imageBounds := native.raster.Bounds()
		if imageBounds.Dx() != side || imageBounds.Dy() != side {
			t.Fatalf("wrong bounds for %s: %v", id, imageBounds)
		}
		var pixels [side * side * 4]byte
		opaque, empty := 0, 0
		for y := range side {
			for x := range side {
				r, g, b, a := native.raster.At(imageBounds.Min.X+x, imageBounds.Min.Y+y).RGBA()
				if (x < 3 || y < 3 || x >= side-3 || y >= side-3) && a != 0 {
					t.Fatalf("%s has a nontransparent cell perimeter", id)
				}
				if a >= 32768 {
					opaque++
				} else if a == 0 {
					empty++
				}
				p := 4 * (y*side + x)
				pixels[p], pixels[p+1], pixels[p+2], pixels[p+3] = byte(r>>8), byte(g>>8), byte(b>>8), byte(a>>8)
			}
		}
		if opaque < 128 || empty < 512 {
			t.Fatalf("%s is too faint or opaque: %d visible, %d transparent", id, opaque, empty)
		}
		fingerprint := sha256.Sum256(pixels[:])
		if prior, exists := seen[fingerprint]; exists {
			t.Fatalf("%s duplicates the cutout for %s", id, prior)
		}
		seen[fingerprint] = id
		first := resolveAppIcon(photographicIconPack, id, iconUse{})
		if next := resolveAppIcon(photographicIconPack, id, iconUse{}); first.bitmap == nil || next.bitmap != first.bitmap || first.raster != nil || first.fallback != iconNoFallback {
			t.Fatalf("%s lost its owned cached in-app bitmap", id)
		}
		for _, protected := range []struct {
			use  iconUse
			want iconFallback
		}{
			{iconUse{highContrast: true}, iconFallbackContrast},
			{iconUse{highContrast: true, native: true}, iconFallbackContrast},
			{iconUse{tiny: true}, iconFallbackTiny},
			{iconUse{tiny: true, native: true}, iconFallbackTiny},
		} {
			r := resolveAppIcon(photographicIconPack, id, protected.use)
			if r.svg != def.mark || r.bitmap != nil || r.raster != nil || r.fallback != protected.want {
				t.Fatalf("%s bypassed its safe monochrome fallback for %+v", id, protected.use)
			}
		}
	}
	if authored != 92 || legacy != 21 {
		t.Fatalf("wrong eligible Photo count: %d authored, %d legacy", authored, legacy)
	}
	for _, mark := range []*ui.SVG{artistInstagramIcon, artistXIcon, artistFacebookIcon, artistWikipediaIcon} {
		if _, ok := iconIDForSVG(mark); ok || iconForPack(photographicIconPack, mark) != mark {
			t.Fatal("a fixed external brand was routed through the Photo pack")
		}
	}
	if allocations := testing.AllocsPerRun(30, func() {
		_ = resolveAppIcon(photographicIconPack, iconIDMore, iconUse{})
		_ = resolveAppIcon(photographicIconPack, iconIDMore, iconUse{native: true})
	}); allocations != 0 {
		t.Fatalf("steady-state Photo lookup allocated: %v", allocations)
	}
}

func TestPhotoSupplementMalformedDecodesAreLazyAndBounded(t *testing.T) {
	fresh := photoSupplementSpec{png: []byte("not a PNG"), columns: 3, rows: 1, maxBytes: 24 << 10, ids: []IconID{iconIDExitFullScreen}}
	calls := 0
	index := newPhotoSupplementIndex([]photoSupplementSpec{fresh}, func(spec photoSupplementSpec) []photoSupplementCell {
		calls++
		return decodePhotoSupplement(spec)
	})
	if index[iconIDExitFullScreen].load == nil || calls != 0 {
		t.Fatal("metadata lookup decoded the sheet")
	}
	for _, native := range []bool{false, true, false, true} {
		if got := index[iconIDExitFullScreen].resolve(native); got.fallback != iconFallbackAsset || got.raster != nil || got.bitmap != nil {
			t.Fatalf("corrupt sheet did not preserve the asset fallback: %+v", got)
		}
	}
	if calls != 1 {
		t.Fatalf("corrupt sheet was repeatedly decoded: %d", calls)
	}
	fresh.png = photoNavigationOnePNG
	fresh.columns = 2
	if got := decodePhotoSupplement(fresh); got != nil {
		t.Fatal("mismatched PNG dimensions escaped the header gate")
	}
	fresh.columns, fresh.maxBytes = 3, len(fresh.png)-1
	if got := decodePhotoSupplement(fresh); got != nil {
		t.Fatal("over-budget PNG escaped the encoded-size gate")
	}
}

func photoSupplementRelativeLight(c color.RGBA) float64 {
	linear := func(v uint8) float64 {
		n := float64(v) / 255
		if n <= .04045 {
			return n / 12.92
		}
		return math.Pow((n+.055)/1.055, 2.4)
	}
	return .2126*linear(c.R) + .7152*linear(c.G) + .0722*linear(c.B)
}

func TestPhotoSupplementNativeProofAt17And40DIPs(t *testing.T) {
	ids := make([]IconID, 0, len(photoSupplementByID))
	for _, def := range iconRegistry {
		if _, ok := photoSupplementByID[def.id]; ok {
			ids = append(ids, def.id)
		}
	}
	for _, mode := range []struct {
		name      string
		base      *ui.Theme
		fill, ink ui.Color
	}{
		{"light", ui.LightTheme(), ui.Hex("#f6f6f6"), ui.Hex("#131313")},
		{"dark", ui.DarkTheme(), ui.Hex("#171717"), ui.Hex("#eeeeee")},
	} {
		for _, dip := range []int{17, 40} {
			t.Run(fmt.Sprintf("%d-%s", dip, mode.name), func(t *testing.T) {
				const cols = 12
				rows := (len(ids) + cols - 1) / cols
				cell := dip + 8
				w, h := cols*cell, rows*cell
				v := ui.NewTesterWith(func(c *ui.Context) {
					theme := *mode.base
					theme.IconPack = photographicIconPack
					c.SetTheme(&theme)
					ui.Column(c).Size(float32(w), float32(h)).Background(mode.fill).Children(func() {
						for row := range rows {
							ui.Row(c.Key(row)).Direction(ui.LeftToRight).Size(float32(w), float32(cell)).Children(func() {
								for _, id := range ids[row*cols : min((row+1)*cols, len(ids))] {
									ui.Box(c.Key(id)).Size(float32(cell), float32(cell)).Center().Children(func() {
										identityIconAt(c, iconDefaultsByID[id], float32(dip)).TextColor(mode.ink)
									})
								}
							})
						}
					})
				}, w, h, ui.TesterOptions{Dark: mode.name == "dark", Preferences: ui.Preferences{ReduceMotion: true}})
				pixels := v.Image()
				background := photoSupplementRelativeLight(pixels.RGBAAt(0, 0))
				for i, id := range ids {
					left, top := (i%cols)*cell, (i/cols)*cell
					strong := 0
					for y := top; y < top+cell; y++ {
						for x := left; x < left+cell; x++ {
							value := photoSupplementRelativeLight(pixels.RGBAAt(x, y))
							if (max(value, background)+.05)/(min(value, background)+.05) >= 3 {
								strong++
							}
						}
					}
					if id == iconIDPlayingIndicator || id == iconIDReorderGrip || id == iconIDSidebarRecentDown || id == iconIDSidebarRecentUp || id == iconIDShrink {
						t.Logf("%s at %d DIPs on %s: %d pixels at 3:1 contrast", id, dip, mode.name, strong)
					}
					if strong < max(4, dip*dip/60) {
						t.Errorf("%s reads as washed out at %d DIPs on %s: %d strong pixels", id, dip, mode.name, strong)
					}
				}
				saveTestFrame(t, v, fmt.Sprintf("photographic-supplement-%d-%s.png", dip, mode.name))
			})
		}
	}
}

func TestPhotoSupplementNativeAdaptersKeepAssetAndExitFallback(t *testing.T) {
	ink := color.NRGBA{255, 255, 255, 255}
	style := nativeIconStyle{pack: photographicIconPack}
	for _, id := range []IconID{iconIDMore, iconIDComment, iconIDSparkleSettings, iconIDComputer, iconIDTaskbarPlayer} {
		mark := iconDefaultsByID[id]
		menu := style.menuIcon(mark)
		if menu == nil || menu.PlatformMenuIcon().Template || menu != style.menuIcon(mark) {
			t.Fatalf("%s failed to retain its actual cached Photo menu rendition", id)
		}
		photo := style.thumbnailPNG(id, ink)
		stock := (nativeIconStyle{}).thumbnailPNG(id, ink)
		img, err := png.Decode(bytes.NewReader(photo))
		if err != nil || img.Bounds() != image.Rect(0, 0, 32, 32) || bytes.Equal(photo, stock) {
			t.Fatalf("%s lacks a distinct native 32 px Photo raster: %v", id, err)
		}
		for _, corner := range []image.Point{{0, 0}, {31, 0}, {0, 31}, {31, 31}} {
			if _, _, _, a := img.At(corner.X, corner.Y).RGBA(); a != 0 {
				t.Fatalf("%s rendered a matte on the native thumbnail boundary", id)
			}
		}
	}
	exit := style.menuIcon(iconExitFullScreen)
	if exit == nil || !exit.PlatformMenuIcon().Template ||
		!bytes.Equal(style.thumbnailPNG(iconIDExitFullScreen, ink), (nativeIconStyle{}).thumbnailPNG(iconIDExitFullScreen, ink)) {
		t.Fatal("Exit Full Screen no longer uses the standard native SVG fallback")
	}
}

func TestPhotoSupplementRealShellKeepsENARControls(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			a := iconRouteFixture()
			a.route = route{page: pageSettings}
			a.settingsSection = settingsAppearance
			v := ui.NewTester(a.view, 1200, 850)
			if lang == "ar" {
				v.SetDirection(ui.RightToLeft)
			}
			v.SetPreferences(ui.Preferences{ReduceMotion: true})
			v.Frame()
			v.Frame()
			base := v.Image()
			before := image.NewRGBA(base.Bounds())
			copy(before.Pix, base.Pix)
			labels := [...]string{"Daily picks", "Charts", "Browse", "Recently played"}
			var bounds [len(labels)]ui.Rect
			for i, label := range labels {
				var ok bool
				bounds[i], ok = v.Find(l10n.T(label))
				if !ok || bounds[i].W <= 0 || bounds[i].H <= 0 {
					t.Fatalf("missing standard %q control: %+v", label, bounds[i])
				}
			}
			a.settings.IconPack = photographicIconPack
			v.Frame()
			v.Frame()
			after := v.Image()
			for i, label := range labels {
				got, ok := v.Find(l10n.T(label))
				if !ok || got != bounds[i] {
					t.Fatalf("Photo moved or lost %q: %+v vs %+v", label, got, bounds[i])
				}
				crop := image.Rect(int(got.X), int(got.Y), int(got.X+got.W), int(got.Y+got.H)).Intersect(before.Bounds())
				if n := iconRouteChangedPixels(before, after, crop); n < 4 {
					t.Errorf("Photo did not redraw the actual %q icon: %d pixels changed", label, n)
				}
			}
			v.Advance(2 * time.Second)
			if v.FramePending() {
				t.Fatal("static Photos don't need idle frames")
			}
			saveTestFrame(t, v, "photographic-supplement-shell-"+lang+".png")
		})
	}
}
