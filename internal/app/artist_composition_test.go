package app

import (
	"fmt"
	"image/color"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

func TestArtistCompositionGeometry(t *testing.T) {
	for _, wh := range [][2]float32{{1200, 460}, {610, 255}, {280, 255}} {
		for _, rtl := range []bool{false, true} {
			w, h := wh[0], wh[1]
			p := artistPlacement{Set: true, X: .3, Y: .7, Scale: 2.5}
			g := artistPhotoGeometry(w, h, 1800, 300, p, rtl)
			if math.Abs(float64(g.rect.W/g.rect.H-6)) > .001 {
				t.Fatal("photo stretched")
			}
			moved := dragArtistPlacement(p, g, 27, -16, rtl)
			m := artistPhotoGeometry(w, h, 1800, 300, moved, rtl)
			if m.rect.X <= g.rect.X || m.rect.Y >= g.rect.Y {
				t.Fatal("physical drag mirrored incorrectly")
			}
			controls := ui.Rect{X: 0, Y: h - 100, W: min(230, w*.5), H: 100}
			if rtl {
				controls.X = w - controls.W
			}
			ink := ui.Rect{X: .17, Y: .11, W: .66, H: .78}
			for _, x := range []float64{0, .3, 1} {
				for _, y := range []float64{0, .7, 1} {
					titlePose := artistPlacement{Set: true, X: x, Y: y, Scale: 1.75}
					title := artistTitleGeometry(w, h, 46, 900, 300, titlePose, rtl, ink, controls)
					r := title.rect
					if r.X < -0.01 || r.X+r.W > w+.01 || r.Y < 45.99 || r.Y+r.H > h+.01 || math.Abs(float64(title.imageRect.W/title.imageRect.H-3)) > .01 {
						t.Fatalf("title clipped or stretched %+v", title)
					}
					if r.X < controls.X+controls.W && r.X+r.W > controls.X && r.Y+r.H > controls.Y+.01 {
						t.Fatalf("title overlaps controls %+v", r)
					}
					if x == 0 || x == 1 {
						left := (x == 0) != rtl
						if left && math.Abs(float64(r.X)) > .01 || !left && math.Abs(float64(r.X+r.W-w)) > .01 {
							t.Fatalf("ink did not reach actual panorama edge %+v", r)
						}
					}
					if y == 0 && r.Y != 46 {
						t.Fatal("could not reach top edge")
					}
				}
			}
			if !validArtistPlacement(moved) {
				t.Fatal("invalid result")
			}
		}
	}
	if validArtistPlacement(artistPlacement{Set: true, X: .5, Y: .5, Scale: math.Inf(1)}) || validArtistPlacement(artistPlacement{Set: true, X: -.1, Y: .5, Scale: 1}) {
		t.Fatal("invalid layout accepted")
	}
}
func TestArtistCompositionActualUI(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			a, pg := spotlightTestApp(lang)
			a.settings.path = appearanceTestPath(t)
			a.settings.OnboardingTourCompleted = true
			originalName, originalPhoto := pg.Name, pg.Banner
			key := appearanceKey(a.profile.UserID, pg.ID)
			photo, err := normalizeChosenPicture(appearanceTestImage(t))
			if err != nil {
				t.Fatal(err)
			}
			logo, err := normalizeChosenWordmark(wordmarkFixture(t, true))
			if err != nil {
				t.Fatal(err)
			}
			customTitle := "Fixture composition"
			if err = a.saveAppearanceImages(key, collectionAppearance{Title: customTitle}, photo, logo); err != nil {
				t.Fatal(err)
			}
			stored := a.appearanceFor(pg.ID)
			// Seed the exact local decoder's outputs for the visible caches. The
			// picker/persistence path is exercised by the existing appearance tests.
			for _, src := range []string{appearancePrefix + stored.Picture, appearanceWordmarkPrefix + stored.Wordmark} {
				bmp, img, err := loadAppearanceArt(appearanceDir(a.settings.path), spotify.Sized(src, 1400), "")
				if err != nil {
					t.Fatal(err)
				}
				pal := paletteOf(img)
				ink, inkBounds, _ := wordmarkDetails(img)
				art := &artwork{bmp: bmp, tint: pal.c1, pal: &pal, wordmarkInk: ink, wordmarkBounds: inkBounds}
				for _, px := range []int{48, 64, 96, 128, 192, 256, 320, 400, 480, 600, 640, 800, 1024, 1400} {
					a.art.art[spotify.Sized(src, px)] = art
				}
			}
			w, h := 1280, 950
			if lang == "ar" {
				w, h = 930, 830
			}
			tt := ui.NewTester(a.view, w, h)
			if lang == "ar" {
				tt.SetDirection(ui.RightToLeft)
			}
			tt.SetPreferences(ui.Preferences{ReduceMotion: true})
			tt.Frame()
			ctl := func(label string) {
				t.Helper()
				tt.Frame()
				n, ok := tt.AccessByRole(ui.RoleButton, l10n.T(label))
				if !ok {
					t.Fatalf("missing button %s", label)
				}
				tt.ClickAt(n.Bounds.X+n.Bounds.W/2, n.Bounds.Y+n.Bounds.H/2)
				tt.Frame()
			}
			open := func() {
				ctl("Customize appearance")
				tt.Advance(300 * time.Millisecond)
				tt.Frame()
				ctl("Artist layout")
				tt.Advance(100 * time.Millisecond)
				tt.Frame()
				if a.appearanceEditor == nil || !a.appearanceEditor.layout {
					t.Fatal("editor not open")
				}
			}
			slider := func(label string, f float32) {
				t.Helper()
				tt.Frame()
				n, ok := tt.AccessByRole(ui.RoleSlider, l10n.T(label))
				if !ok {
					t.Fatalf("slider missing: %s", label)
				}
				b := n.Bounds
				if lang == "ar" {
					f = 1 - f
				}
				tt.ClickAt(b.X+b.W*f, b.Y+b.H/2)
				tt.Frame()
			}
			drag := func(dx, dy float32) {
				t.Helper()
				tt.Frame()
				b, ok := tt.Find(l10n.T("Artist layout preview"))
				if !ok {
					t.Fatal("drag canvas missing")
				}
				x, y := b.X+b.W*.5, b.Y+b.H*.5
				tt.Press(x, y)
				tt.Move(x+dx, y+dy)
				tt.Frame()
				tt.Move(x+dx*1.3, y+dy*1.3)
				tt.Frame()
				tt.Release(x+dx*1.3, y+dy*1.3)
				tt.Frame()
			}
			open()
			slider("Size", .65)
			before := a.appearanceEditor.photoLayout
			if !before.Set || before.Scale < 1.6 {
				t.Fatalf("photo slider %+v", before)
			}
			drag(24, -19)
			aPhoto := a.appearanceEditor.photoLayout
			if aPhoto.X == before.X || aPhoto.Y == before.Y {
				t.Fatalf("photo drag unchanged %+v vs %+v", aPhoto, before)
			}
			ctl("Move title image")
			slider("Size", .42)
			slider("Horizontal position", .45)
			slider("Vertical position", .55)
			beforeTitle := a.appearanceEditor.titleLayout
			drag(17, 11)
			aTitle := a.appearanceEditor.titleLayout
			if aTitle.X == beforeTitle.X && aTitle.Y == beforeTitle.Y {
				t.Fatalf("title drag unchanged %+v", aTitle)
			}
			if a.appearanceEditor.photoLayout != aPhoto {
				t.Fatal("title edit moved photo")
			}
			if a.appearanceFor(pg.ID) != stored {
				t.Fatal("draft persisted early")
			}
			saveTestFrame(t, tt, "artist-layout-editor-"+lang+".png")
			ctl("Save [2]")
			a.settings.appearances, err = readAppearanceIndex(appearanceDir(a.settings.path))
			if err != nil {
				t.Fatal(err)
			}
			got := a.appearanceFor(pg.ID)
			if got.PhotoLayout != aPhoto || got.TitleLayout != aTitle || got.Picture != stored.Picture || got.Wordmark != stored.Wordmark {
				t.Fatalf("saved composition %+v", got)
			}
			tt.Frame()
			n, ok := tt.AccessByRole(ui.RoleHeading, customTitle)
			if !ok {
				t.Fatal("placed title lost accessibility")
			}
			first := n.Bounds
			saveTestFrame(t, tt, "artist-layout-page-"+lang+".png")
			if pg.Name != originalName || pg.Banner != originalPhoto || a.pl.Current() != nil {
				t.Fatal("provider/playback identity changed")
			}
			tt.SetSize(w-155, h-60)
			tt.Frame()
			n, ok = tt.AccessByRole(ui.RoleHeading, customTitle)
			if !ok || n.Bounds == first || n.Bounds.W < 10 || n.Bounds.X < 0 || n.Bounds.Y < 0 || n.Bounds.X+n.Bounds.W > float32(w-154) {
				t.Fatalf("bad responsive reflow %+v -> %+v", first, n.Bounds)
			}
			tt.SetSize(w, h)
			tt.Frame()
			open()
			ctl("Move title image")
			ctl("Reset placement")
			ctl("Cancel")
			if a.appearanceFor(pg.ID).TitleLayout != aTitle {
				t.Fatal("cancel lost title")
			}
			// Move the same title all the way to each edge using its actual
			// slider and verify the resulting heading's ink is visible.
			for _, x := range []float64{0, 1} {
				open()
				ctl("Move title image")
				slider("Size", .15)
				slider("Vertical position", .01)
				slider("Horizontal position", .50)
				if x == 0 {
					tt.Key(0, ui.KeyHome)
				} else {
					tt.Key(0, ui.KeyEnd)
				}
				tt.Frame()
				if math.Abs(a.appearanceEditor.titleLayout.X-x) > .001 {
					t.Fatalf("slider edge unreachable %+v", a.appearanceEditor.titleLayout)
				}
				ctl("Save [2]")
				tt.Frame()
				n, ok := tt.AccessByRole(ui.RoleHeading, customTitle)
				if !ok {
					t.Fatal("edge title missing")
				}
				pageLeft := float32(0)
				pageRight := float32(w)
				if lang == "ar" {
					pageRight -= a.sidebarSize()
				} else {
					pageLeft = a.sidebarSize()
				}
				if (x == 0) != (lang == "ar") {
					if math.Abs(float64(n.Bounds.X-pageLeft)) > 2 {
						t.Fatalf("did not reach actual left: %+v want %v", n.Bounds, pageLeft)
					}
				} else if math.Abs(float64(n.Bounds.X+n.Bounds.W-pageRight)) > 2 {
					t.Fatalf("did not reach actual right: %+v want %v", n.Bounds, pageRight)
				}
				// Bounds alone missed a title previously hidden underneath
				// the application's top toolbar. Require actual painted white
				// logo pixels in the upper half of the heading on the screen.
				if n.Bounds.Y < 45 {
					t.Fatalf("logo hidden beneath title bar %+v", n.Bounds)
				}
				shot := tt.Image()
				count := 0
				for yy := int(n.Bounds.Y + 3); yy < int(n.Bounds.Y+n.Bounds.H*.5); yy++ {
					for xx := int(n.Bounds.X + 3); xx < int(n.Bounds.X+n.Bounds.W-3); xx++ {
						v := color.NRGBAModel.Convert(shot.At(xx, yy)).(color.NRGBA)
						if v.R > 225 && v.G > 225 && v.B > 220 {
							count++
						}
					}
				}
				if count < 30 {
					t.Fatalf("logo clipped or hidden despite accessible bounds: %d ink pixels", count)
				}
				saveTestFrame(t, tt, "artist-layout-edge-"+lang+fmt.Sprintf("-%g.png", x))
			}
			open()
			ctl("Move title image")
			ctl("Reset placement")
			ctl("Save [2]")
			got = a.appearanceFor(pg.ID)
			if got.TitleLayout.Set || got.PhotoLayout != aPhoto || got.Wordmark != stored.Wordmark || !strings.HasPrefix(a.appearanceArt(pg.ID, originalPhoto), appearancePrefix) {
				t.Fatalf("independent placement reset %+v", got)
			}
		})
	}
}
