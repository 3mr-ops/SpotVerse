package app

import (
	"image"
	"image/color"
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestLiquidGlassBoundsOpticalWork(t *testing.T) {
	m := liquidSurface{role: liquidChrome, strength: 1}
	bar := ui.Rect{W: 900, H: 70}
	if !m.refracts(bar, 1) || m.refracts(bar, 2) ||
		m.refracts(ui.Rect{W: 1080, H: 710}, 1) || m.refracts(ui.Rect{}, 1) {
		t.Fatal("only a comfortably bounded physical surface should sample its backdrop")
	}
	for _, role := range []liquidRole{liquidTile, liquidPlate, liquidFolder} {
		m.role = role
		if m.refracts(bar, 1) {
			t.Fatal("repeated tiles and decorative plates must not sample a backdrop")
		}
	}
	m.role, m.strength = liquidDialog, 0
	if m.refracts(bar, 1) {
		t.Fatal("glass intensity zero still uses refraction")
	}
}

// A headless material must still transmit the app colors without GPU
// readback; accessibility modes replace it with a genuinely opaque plate.
func TestLiquidGlassSoftwareTransmissionAndAccessibility(t *testing.T) {
	builds := 0
	tt := ui.NewTesterWith(func(c *ui.Context) {
		builds++
		ui.Box(c).Fill().Children(func() {
			ui.Box(c).Absolute().Top(0).Left(0).Width(160).Bottom(0).Background(ui.Hex("#FF5225"))
			ui.Box(c).Absolute().Top(0).Right(0).Width(160).Bottom(0).Background(ui.Hex("#22A5FF"))
			ui.Box(c).Absolute().Top(20).Left(20).Right(20).Bottom(20).Radius(19).
				Material(liquidSurface{bed: liquidGlassIdentity.raised, role: liquidLens, strength: 1})
		})
	}, 320, 160, ui.TesterOptions{Now: time.Unix(1_700_000_000, 0)})
	image := tt.Image()
	left, right := image.RGBAAt(90, 77), image.RGBAAt(232, 77)
	if int(left.R)-int(right.R) < 14 || int(right.B)-int(left.B) < 14 {
		t.Fatalf("the lens flattened the backing colors: %v / %v", left, right)
	}
	outside, inside := image.RGBAAt(90, 12), image.RGBAAt(90, 77)
	if outside == inside {
		t.Fatal("the lens had no tint of its own")
	}
	tt.Advance(time.Second)
	base := builds
	tt.Advance(3 * time.Second)
	if builds != base || tt.FramePending() {
		t.Fatal("static glass requested another frame")
	}
	for _, prefs := range []ui.Preferences{{HighContrast: true}, {ReduceTransparency: true}} {
		tt.SetPreferences(prefs)
		tt.Frame()
		image := tt.Image()
		if left, right := image.RGBAAt(90, 77), image.RGBAAt(232, 77); left != right || left.A != 255 {
			t.Fatalf("accessible glass remained translucent: %v / %v", left, right)
		}
	}
}

func TestLiquidGlassShellKeepsSettingsAndQuickActionsUsable(t *testing.T) {
	testLanguage(t, "en")
	a := newTestApp()
	a.settings = defaultSettings()
	a.settings.AppTheme = liquidGlassThemeID
	a.route.page = pageSettings
	tt := ui.NewTesterWith(a.view, 1060, 710, ui.TesterOptions{
		Preferences: ui.Preferences{ReduceMotion: true},
		Now:         time.Unix(1_700_000_000, 0),
	})
	if !a.pal.liquidGlassSelected() {
		t.Fatal("the app shell did not select the Liquid Glass identity")
	}
	if err := tt.Click("Playback & controls"); err != nil {
		t.Fatal(err)
	}
	if a.settingsSection != settingsAudio {
		t.Fatal("glass cards covered Settings controls")
	}
	tt.Key(quickActionsMods, ui.KeyK)
	tt.Frame()
	if !a.quickActions.open || !tt.Focused("Find an action") {
		t.Fatal("the glass dialog did not keep its command input focused")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if a.quickActions.open || a.route.page != pageSettings {
		t.Fatal("closing the glass dialog lost the Settings page")
	}
	saveTestFrame(t, tt, "liquid-glass-settings.png")
}

// Deliberately warm/bright and cool/dark already-cached 48px companions.
// No real images, media, accounts or network are needed for the paint proof.
func liquidFrostFixture(light bool) *ui.Bitmap {
	img := image.NewRGBA(image.Rect(0, 0, 48, 48))
	for y := range 48 {
		for x := range 48 {
			var px color.RGBA
			if light {
				px = color.RGBA{R: uint8(247 - y/2), G: uint8(174 + x), B: uint8(122 + x + y), A: 255}
			} else {
				px = color.RGBA{R: uint8(12 + x/3), G: uint8(20 + y/3), B: uint8(37 + (x+y)/3), A: 255}
			}
			img.SetRGBA(x, y, px)
		}
	}
	return ui.NewBitmap(img)
}

func liquidRasterLuma(c color.RGBA) float64 {
	ch := func(x uint8) float64 {
		v := float64(x) / 255
		if v <= .04045 {
			return v / 12.92
		}
		return math.Pow((v+.055)/1.055, 2.4)
	}
	return .2126*ch(c.R) + .7152*ch(c.G) + .0722*ch(c.B)
}

func TestFolderFrostUsesCachedFrontWithoutTouchingTheStack(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			rtl := lang == "ar"
			a := newTestApp()
			a.settings = defaultSettings()
			a.settings.GlassIntensity = 0
			folders, known := folderStackFixtures(a, rtl)
			uri := folders[0].Playlists[0].URI
			front := a.cachedFolderArtwork(known[uri].CoverURL)
			if front == nil {
				t.Fatal("lost synthetic front source")
			}
			warm, dark := liquidFrostFixture(true), liquidFrostFixture(false)
			front.tint, front.backdrop = ui.Hex("#B68C76"), warm
			opened, builds := 0, 0
			behind := ui.Hex("#1B2531")
			v := ui.NewTesterWith(func(c *ui.Context) {
				builds++
				a.settings.AppTheme = liquidGlassThemeID
				a.pal = a.themePalette(liquidGlassThemeID, true)
				c.Root().Background(behind)
				ui.Grid(c).FillWidth().Columns(3).Gap(16).Padding(18).Children(func() {
					for _, f := range folders {
						a.folderCard(c.Key(f.ID), f, known, func() { opened = f.ID })
					}
				})
			}, 860, 460, ui.TesterOptions{Dark: true, Preferences: ui.Preferences{ReduceMotion: true}})
			if rtl {
				v.SetDirection(ui.RightToLeft)
			}
			v.Frame()
			first := func() ui.AccessInfo {
				t.Helper()
				f, ok := v.AccessByRole(ui.RoleButton, folders[0].Name)
				if !ok || f.Bounds.W < 220 || f.Bounds.H <= f.Bounds.W || v.HasText(f.Description) {
					t.Fatalf("sets tile lost its outer caption or accessible name: %+v", f)
				}
				return f
			}
			original := first()
			sample := func(x, y float32) color.RGBA {
				if rtl {
					x = 1 - x
				}
				b := original.Bounds
				return v.Image().RGBAAt(int(b.X+x*b.W), int(b.Y+y*b.W))
			}
			covers := [3]color.RGBA{sample(.50, .45), sample(.16, .47), sample(.83, .45)}
			a.settings.GlassIntensity = 1
			v.Frame()
			if first().Bounds != original.Bounds ||
				covers != [3]color.RGBA{sample(.50, .45), sample(.16, .47), sample(.83, .45)} {
				t.Fatal("frost changed a sleeve pixel or the Sets card geometry")
			}
			lit := sample(.50, .10)
			saveTestFrame(t, v, "liquid-frost-folders-"+lang+"-light.png")
			front.backdrop = dark
			v.Frame()
			if shade := sample(.50, .10); lit.R <= shade.R+7 || covers[0] != sample(.50, .45) {
				t.Fatalf("folder isn't frosted by the existing front companion: light %v, dark %v", lit, shade)
			}
			saveTestFrame(t, v, "liquid-frost-folders-"+lang+"-dark.png")
			before := builds
			v.Advance(2 * time.Second)
			if builds != before || v.FramePending() || len(a.art.busy) != 0 {
				t.Fatal("static folder frost requested another paint or image")
			}
			for _, prefs := range []ui.Preferences{
				{ReduceMotion: true, ReduceTransparency: true},
				{ReduceMotion: true, HighContrast: true},
			} {
				v.SetPreferences(prefs)
				v.Frame()
				opaque := sample(.50, .10)
				behind = ui.Hex("#F6D68A")
				front.backdrop = warm
				v.Frame()
				if sample(.50, .10) != opaque || covers[0] != sample(.50, .45) {
					t.Fatalf("accessible frost sampled its backdrop or altered the cover: %+v, bed %v -> %v, front %v -> %v", prefs, opaque, sample(.50, .10), covers[0], sample(.50, .45))
				}
				if prefs.HighContrast {
					saveTestFrame(t, v, "liquid-frost-folders-"+lang+"-contrast.png")
				}
				behind, front.backdrop = ui.Hex("#1B2531"), dark
			}
			v.Key(0, ui.KeyTab)
			v.Frame()
			if !v.Focused(folders[0].Name) {
				t.Fatal("folder frost interrupted native tab focus")
			}
			v.Key(0, ui.KeyEnter)
			v.Frame()
			if opened != folders[0].ID {
				t.Fatal("folder frost interrupted native activation")
			}
		})
	}
}
