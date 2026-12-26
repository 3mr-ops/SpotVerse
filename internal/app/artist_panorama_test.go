package app

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

// The portrait must be naturally proportioned, occupy most of the height,
// and mirror the focal position without mirroring the photograph pixels.
func TestArtistPortraitFocalGeometry(t *testing.T) {
	for _, sz := range [][2]float32{{1417, 314}, {710, 318}, {410, 255}} {
		for _, dims := range [][2]int{{600, 600}, {440, 600}, {700, 550}} {
			w, h := sz[0], sz[1]
			one := artistPortraitFocal(w, h, dims[0], dims[1], false)
			two := artistPortraitFocal(w, h, dims[0], dims[1], true)
			if math.Abs(float64(one.W/one.H-float32(dims[0])/float32(dims[1]))) > .001 || one.H < h*.72 || one.W > w || one.X < 0 || two.X < 0 || math.Abs(float64(one.X+one.W+two.X-w)) > .01 {
				t.Fatalf("photo stretched, reduced to thumbnail, or not mirrored: %+v %+v", one, two)
			}
		}
	}
}

// Stylized, fictional editorial portrait; no photographs or music are
// obtained from a provider. The blur is the production cache's small image.
func artistPortraitFixture() *artwork {
	const n = 360
	im := image.NewRGBA(image.Rect(0, 0, n, n))
	for y := range n {
		for x := range n {
			u, v := float64(x)/n, float64(y)/n
			t := math.Max(0, 1.15-math.Hypot(u-.62, (v-.32)*.85))
			noise := float64((x*217+y*131+(x*y)%113)%31-15) * .27
			r, g, b := 35+t*39+noise, 72+t*72+noise, 84+t*73+noise
			dx, dy := u-.56, v-.31
			// Abstract person in profile against a cool teal backdrop.
			if math.Pow(dx/.22, 2)+math.Pow(dy/.265, 2) < 1 {
				r, g, b = 33+noise, 24+noise, 35+noise
			}
			if math.Pow((dx-.065)/.145, 2)+math.Pow((dy-.025)/.19, 2) < 1 {
				r, g, b = 187+noise+25*t, 120+noise+25*t, 94+noise+25*t
			}
			if v > .39 && math.Pow((u-.56)/.17, 2)+math.Pow((v-.52)/.13, 2) < 1 {
				r, g, b = 177+noise, 112+noise, 85+noise
			}
			if math.Pow((u-.53)/.41, 2)+math.Pow((v-.95)/.4, 2) < 1 {
				r, g, b = 41+noise, 39+noise, 59+noise
			}
			im.SetRGBA(x, y, color.RGBA{uint8(r), uint8(g), uint8(b), 255})
		}
	}
	pal := paletteOf(im)
	return &artwork{bmp: ui.NewBitmap(im), backdrop: ui.NewBitmap(blurImage(im)), tint: pal.c1, pal: &pal}
}

// On an actual artist route the earlier tiny rounded fallback left
// most of the hero empty. Verify art-derived coverage across the header,
// a delayed banner's replacement, and no movement of controls/title.
func TestArtistPortraitPanoramaRoute(t *testing.T) {
	for _, tc := range []struct {
		lang, theme     string
		w, h            int
		delayed, placed bool
	}{
		{"en", "midnight", 1647, 641, true, true},
		{"ar", "midnight", 860, 900, false, true},
		{"en", "material-light", 1180, 800, false, false},
		{"ar", "signal", 1180, 850, true, false},
	} {
		t.Run(fmt.Sprintf("%s-%s-%d", tc.lang, tc.theme, tc.w), func(t *testing.T) {
			testLanguage(t, tc.lang)
			a, pg := spotlightTestApp(tc.lang)
			a.settings.AppTheme = tc.theme
			banner := pg.Banner
			if !tc.delayed {
				pg.Banner = ""
			} else {
				for _, px := range []int{48, 64, 96, 128, 192, 256, 320, 400, 480, 600, 640, 800, 1024, 1400} {
					delete(a.art.art, spotify.Sized(banner, px))
					a.art.busy[spotify.Sized(banner, px)] = true
				}
			}
			pg.Avatar = "fixture://portrait-panorama"
			portrait := artistPortraitFixture()
			a.art.art[spotify.Sized(pg.Avatar, 600)+"#backdrop"] = portrait
			title := pg.Name
			if tc.placed {
				// Preserve the saved wordmark position while using only provider
				// photography (the screenshot reported this exact scenario).
				a.settings.path = appearanceTestPath(t)
				logo, err := normalizeChosenWordmark(wordmarkFixture(t, true))
				if err != nil {
					t.Fatal(err)
				}
				key := appearanceKey(a.profile.UserID, pg.ID)
				placement := artistPlacement{Set: true, X: .03, Y: .08, Scale: 1.55}
				if err = a.saveAppearanceImages(key, collectionAppearance{TitleLayout: placement}, nil, logo); err != nil {
					t.Fatal(err)
				}
				o := a.appearanceFor(pg.ID)
				src := appearanceWordmarkPrefix + o.Wordmark
				bmp, img, err := loadAppearanceArt(appearanceDir(a.settings.path), spotify.Sized(src, 1400), "")
				if err != nil {
					t.Fatal(err)
				}
				ink, inkBounds, _ := wordmarkDetails(img)
				for _, px := range []int{48, 64, 96, 128, 192, 256, 320, 400, 480, 600, 640, 800, 1024, 1400} {
					a.art.art[spotify.Sized(src, px)] = &artwork{bmp: bmp, wordmarkInk: ink, wordmarkBounds: inkBounds}
				}
			}
			tt := ui.NewTester(a.view, tc.w, tc.h)
			rtl := tc.lang == "ar"
			if rtl {
				tt.SetDirection(ui.RightToLeft)
			}
			tt.SetPreferences(ui.Preferences{ReduceMotion: true})
			tt.Frame()
			heading, ok := tt.AccessByRole(ui.RoleHeading, title)
			if !ok {
				t.Fatal("artist title unavailable")
			}
			play, ok := tt.AccessByRole(ui.RoleButton, l10n.T("Play"))
			if !ok {
				t.Fatal("Play unavailable")
			}
			follow, ok := tt.AccessByRole(ui.RoleButton, l10n.T("Follow"))
			if !ok {
				t.Fatal("Follow unavailable")
			}
			for _, box := range []ui.Rect{heading.Bounds, play.Bounds, follow.Bounds} {
				if box.X < 0 || box.Y < 0 || box.W < 12 || box.H < 14 || box.X+box.W > float32(tc.w)+1 || box.Y+box.H > float32(tc.h) {
					t.Fatalf("unreachable hero control %+v", box)
				}
			}
			before := tt.Image()
			heroX := float32(0)
			if !rtl {
				heroX = a.sidebarSize()
			}
			heroW := float32(tc.w) - a.sidebarSize() - a.materialCompanion.width
			// Interior of the backdrop well away from text, focal portrait
			// and the titlebar becomes art-derived, not the untouched page bg.
			x := heroX + heroW*.37
			if rtl {
				x = heroX + heroW*.63
			}
			h := artistHeaderHeight(heroW, float32(tc.h), true)
			p := before.RGBAAt(int(x), int(h*.36))
			if absColorDifference(p, a.pal.bg) < 16 {
				t.Fatalf("empty untouched hero: %v vs %v", p, a.pal.bg)
			}
			saveTestFrame(t, tt, fmt.Sprintf("artist-provider-portrait-%s-%d-fixture.png", tc.lang, tc.w))
			if tc.delayed {
				wide := spotlightTestImage(1200, 480, 2)
				for _, px := range []int{48, 64, 96, 128, 192, 256, 320, 400, 480, 600, 640, 800, 1024, 1400} {
					u := spotify.Sized(banner, px)
					delete(a.art.busy, u)
					a.art.art[u] = wide
				}
				tt.Frame()
				next, ok := tt.AccessByRole(ui.RoleHeading, title)
				np, playOK := tt.AccessByRole(ui.RoleButton, l10n.T("Play"))
				if !ok || !playOK || next.Bounds != heading.Bounds || np.Bounds != play.Bounds {
					t.Fatalf("banner shifted artist composition: %+v -> %+v; %+v -> %+v", heading.Bounds, next.Bounds, play.Bounds, np.Bounds)
				}
				q := tt.Image().RGBAAt(int(x), int(h*.36))
				if p == q {
					t.Fatal("completed panorama did not replace portrait")
				}
				saveTestFrame(t, tt, fmt.Sprintf("artist-provider-wide-arrived-%s-%d-fixture.png", tc.lang, tc.w))
			}
		})
	}
}

func absColorDifference(a color.RGBA, b ui.Color) int {
	return int(math.Abs(float64(int(a.R)-int(b.R))) + math.Abs(float64(int(a.G)-int(b.G))) + math.Abs(float64(int(a.B)-int(b.B))))
}
