package app

import (
	"bytes"
	"image"
	"image/color"
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

func TestFrostedAppPickerKeepsLegacyIDAndMiniLabel(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			a := newTestApp()
			a.settings = defaultSettings()
			a.settings.Language, a.settings.AppTheme = lang, "liquid-glass"
			a.route = route{page: pageSettings}
			v := ui.NewTester(a.view, 1100, 1000)
			v.SetPreferences(ui.Preferences{ReduceMotion: true})
			if lang == "ar" {
				v.SetDirection(ui.RightToLeft)
			}
			settle(v)
			label, oldLabel := l10n.T("Frosted Glass"), l10n.T("Liquid Glass")
			if !v.HasText(label) || (lang == "ar" && label == "Frosted Glass") {
				t.Fatalf("saved theme failed to display its localized Frosted Glass name: %q", label)
			}
			click(t, v, label)
			settle(v)
			if _, ok := v.AccessByRole(ui.RoleOption, label); !ok {
				t.Fatal("the app picker has no Frosted Glass option")
			}
			if _, ok := v.AccessByRole(ui.RoleOption, oldLabel); ok {
				t.Fatal("the former app theme label is still a second option")
			}
			if a.settings.AppTheme != "liquid-glass" || !a.pal.liquidGlassSelected() || miniThemeLabel(liquidGlassTheme) != oldLabel {
				t.Fatal("renaming the app choice affected a stored ID, rendering, or the Mini picker")
			}
		})
	}
}

func TestFrostedAppGrainSharesOneBoundedTexture(t *testing.T) {
	texture := frostedAppGrain()
	w, h := texture.Size()
	if texture != frostedAppGrain() || w != 256 || h != 256 {
		t.Fatal("frost must reuse one small immutable texture")
	}
	for _, tc := range []struct {
		w, h, scale float32
		cols, rows  int
	}{
		{512, 250, 1, 2, 1},
		{178, 52, 2, 2, 1},
		{900, 200, 1.25, 5, 1},
		{65536, 65536, 4, 8, 8},
		{0, 100, 1, 0, 0},
		{400, 0, 1, 0, 0},
	} {
		stride, cols, rows := frostedGrainGrid(tc.w, tc.h, tc.scale)
		if cols != tc.cols || rows != tc.rows || (cols > 0 && (stride*float32(cols)+.01 < tc.w || stride*float32(rows)+.01 < tc.h)) {
			t.Errorf("grain grid for %+v leaves gaps or exceeds budget: %.2f / %d by %d", tc, stride, cols, rows)
		}
	}
}

// Exact same matte panel over three generic backings. Each is synthetic;
// no album preview, backdrop capture, decorative reference image or logo.
func frostedReferenceFixture() *ui.Tester {
	const panelW, panelH = 270, 286
	fields := []struct {
		title, source, base, mid, light string
	}{
		{"Cool", "Blue light", "#081421", "#102F41", "#41CBD8"},
		{"Warm", "Amber light", "#1A1116", "#382124", "#E97053"},
		{"Neutral", "Soft light", "#16191C", "#34373A", "#7C8189"},
	}
	return ui.NewTesterWith(func(c *ui.Context) {
		ui.Row(c).Direction(ui.LeftToRight).Size(panelW*3, panelH).Children(func() {
			for _, f := range fields {
				ui.Box(c.Key(f.title)).Size(panelW, panelH).Material(frostedWindowField{
					bg: ui.Hex(f.base), sidebar: ui.Hex(f.mid), accent: ui.Hex(f.light), strength: 1,
				}).Children(func() {
					ui.Column(c.Key("reference-face")).Absolute().Top(33).Left(24).Right(24).Bottom(31).
						Padding(17).Radius(25).Material(frostedAppSurface{bed: ui.Hex("#25303B"), role: frostedAppPanel, strength: 1}).
						Children(func() {
							ui.Text(c, f.title).FontSize(21).FontWeight(700).TextColor(white)
							ui.Text(c, f.source).FontSize(13).TextColor(ui.Hex("#D5DFE5"))
							ui.Box(c).Grow(1)
							ui.ButtonBase(c.Key("proof-control")).Label("Continue").Height(32).
								Radius(14).Background(ui.Hex("#2D3C4B")).PaddingX(10).AlignItems(ui.Center).
								Children(func() {
									ui.Text(c, "Continue").FontSize(13).TextColor(white)
								})
						})
				})
			}
		})
	}, panelW*3, panelH, ui.TesterOptions{
		Dark: true, Preferences: ui.Preferences{ReduceMotion: true}, Now: time.Unix(1_700_000_000, 0),
	})
}

func frostedAdjacentInk(im *image.RGBA, x0, y0, size int) (changes int, maxStep float64) {
	for y := y0; y < y0+size; y++ {
		for x := x0; x < x0+size-1; x++ {
			here, next := im.RGBAAt(x, y), im.RGBAAt(x+1, y)
			step := math.Abs(float64(here.G) - float64(next.G))
			if step >= 4 {
				changes++
			}
			maxStep = max(maxStep, step)
		}
	}
	return
}

func TestFrostedAppFacesTransmitColorAndShowClippedStableGrain(t *testing.T) {
	view := frostedReferenceFixture()
	frosted := view.Image()
	cold, warm := frosted.RGBAAt(112, 145), frosted.RGBAAt(382, 145)
	if int(warm.R)-int(cold.R) < 6 || int(cold.B)-int(warm.B) < 6 {
		t.Fatalf("the matte body erased warm/cool transmission: %v vs %v", cold, warm)
	}
	for pane := range 3 {
		x := 270*pane + 90
		n, maxStep := frostedAdjacentInk(frosted, x, 128, 40)
		if n < 135 || maxStep > 31 {
			t.Errorf("the matte grain disappeared or became coarse on backing %d: %d / %f", pane, n, maxStep)
		}
		if n, _ := frostedAdjacentInk(frosted, 270*pane+5, 128, 16); n != 0 {
			t.Errorf("grain escaped the body on backing %d: %d", pane, n)
		}
	}
	if v := (liquidRasterLuma(color.RGBA{R: 243, G: 248, B: 255, A: 255}) + .05) /
		(liquidRasterLuma(warm) + .05); v < 7 {
		t.Errorf("full face no longer looks dark enough to keep text readable: %.2f", v)
	}
	saveTestFrame(t, view, "frosted-app-reference-cool-warm-neutral.png")
	still := bytes.Clone(frosted.Pix)
	view.Advance(3 * time.Second)
	if view.FramePending() || !bytes.Equal(still, view.Image().Pix) {
		t.Fatal("grain was not stable while resting")
	}

	for _, prefs := range []ui.Preferences{
		{ReduceMotion: true, ReduceTransparency: true},
		{ReduceMotion: true, HighContrast: true},
	} {
		view.SetPreferences(prefs)
		view.Frame()
		im := view.Image()
		cold = im.RGBAAt(112, 145)
		if cold != im.RGBAAt(382, 145) || cold != im.RGBAAt(652, 145) || cold.A != 255 {
			t.Errorf("accessible panel still sampled the color field: %+v", prefs)
		}
		if n, _ := frostedAdjacentInk(im, 90, 128, 40); n != 0 {
			t.Errorf("accessible panel still drew grain: %d", n)
		}
		if prefs.HighContrast {
			saveTestFrame(t, view, "frosted-app-reference-high-contrast.png")
		}
	}
}

func TestFrostedAppDockAndDialogMuteSharpContentBehindThem(t *testing.T) {
	for _, spec := range []struct {
		name string
		role frostedAppRole
	}{{"dock", frostedAppDock}, {"dialog", frostedAppDialog}} {
		t.Run(spec.name, func(t *testing.T) {
			backing := ui.RGB(0, 0, 0)
			panel := ui.NewTesterWith(func(c *ui.Context) {
				ui.Box(c).Fill().Background(backing).Children(func() {
					ui.Box(c.Key("overlap")).Absolute().Top(9).Left(12).Right(12).Bottom(9).
						Radius(19).Material(frostedAppSurface{bed: ui.Hex("#203040"), role: spec.role, strength: 1})
				})
			}, 288, 104, ui.TesterOptions{
				Dark: true, Preferences: ui.Preferences{ReduceMotion: true},
			})
			dark := bytes.Clone(panel.Image().Pix)
			backing = white
			panel.Frame()
			lit := panel.Image()
			maxDifference := 0
			for y := 18; y < 85; y++ {
				for x := 31; x < 255; x++ {
					i := lit.PixOffset(x, y)
					for ch := range 3 {
						maxDifference = max(maxDifference, int(lit.Pix[i+ch])-int(dark[i+ch]))
					}
				}
			}
			if maxDifference < 3 || maxDifference > 15 {
				t.Fatalf("dock/dialog transmission must mute a sharp white glyph without becoming opaque: %d / 255", maxDifference)
			}
		})
	}
}

func TestFrostedAppShellStaysIdleAndAlbumPixelsAreUnchanged(t *testing.T) {
	for _, tc := range []struct {
		lang string
		w, h int
	}{{"en", 1120, 770}, {"ar", 850, 710}} {
		t.Run(tc.lang, func(t *testing.T) {
			testLanguage(t, tc.lang)
			a := newTestApp()
			a.settings = defaultSettings()
			a.settings.AppTheme, a.settings.Language = liquidGlassThemeID, tc.lang
			a.route.page = pageHome
			a.homeSections = testSections(2)
			tr := spotify.Track{ID: "frosted-fixture", Name: "Morning static", Duration: 180000,
				Album: spotify.Album{PicURL: "frosted-fixture:cover"}}
			a.pl.Cue([]spotify.Track{tr})
			warm, dark := liquidFrostFixture(true), liquidFrostFixture(false)
			front := &artwork{bmp: folderStackSyntheticBitmap(0), tint: ui.Hex("#9A8B70"), backdrop: warm, used: a.art.now()}
			for _, size := range []int{48, 64, 96, 120, 128, 192, 256, 320, 400, 480, 600, 640} {
				a.art.art[regularCoverRequest(tr.Album.PicURL, size)] = front
			}
			a.art.art[regularCoverRequest(tr.Album.PicURL, 640)+"#backdrop"] = front
			a.art.original = activeOriginalArt{source: tr.Album.PicURL, cover: front, finished: true}

			builds := 0
			view := ui.NewTesterWith(func(c *ui.Context) {
				builds++
				a.view(c)
			}, tc.w, tc.h, ui.TesterOptions{
				Dark: true, Preferences: ui.Preferences{ReduceMotion: true}, Now: time.Unix(1_700_000_000, 0),
			})
			if tc.lang == "ar" {
				view.SetDirection(ui.RightToLeft)
				view.SetTitleBar(ui.TitleBar{Left: 130})
			} else {
				view.SetTitleBar(ui.TitleBar{Right: 130})
			}
			view.Frame()
			view.Advance(300 * time.Millisecond)
			saveTestFrame(t, view, "frosted-app-home-"+tc.lang+".png")
			before := builds
			view.Advance(2 * time.Second)
			if builds != before || view.FramePending() || len(a.art.busy) != 0 {
				t.Fatalf("resting frost did extra work: builds %d, image requests %d", builds-before, len(a.art.busy))
			}

			a.route.page = pageSettings
			a.settingsSection = settingsAudio
			view.Frame()
			view.Advance(300 * time.Millisecond)
			saveTestFrame(t, view, "frosted-app-settings-"+tc.lang+".png")
			still := bytes.Clone(view.Image().Pix)
			fullCover := front.bmp
			front.backdrop = dark
			view.Frame()
			if !bytes.Equal(still, view.Image().Pix) || front.bmp != fullCover {
				t.Fatal("changing the album companion affected the app matte material")
			}
			ink := a.pal.text
			for _, pt := range [...]image.Point{{X: tc.w / 2, Y: 15}, {X: tc.w / 2, Y: tc.h - 15}} {
				body := view.Image().RGBAAt(pt.X, pt.Y)
				if ratio := (liquidRasterLuma(color.RGBA{R: ink.R, G: ink.G, B: ink.B, A: 255}) + .05) /
					(liquidRasterLuma(body) + .05); ratio < 7 {
					t.Errorf("white app chrome contrast at %+v: %.2f", pt, ratio)
				}
			}
			view.Key(quickActionsMods, ui.KeyK)
			view.Frame()
			if !a.quickActions.open || !view.Focused(l10n.T("Find an action")) {
				t.Fatal("the frost dialog lost normal keyboard focus")
			}
			saveTestFrame(t, view, "frosted-app-quick-actions-"+tc.lang+".png")
			view.Key(0, ui.KeyEscape)
			view.Frame()
			if a.quickActions.open || a.route.page != pageSettings {
				t.Fatal("the dialog did not close to the same Settings route")
			}

			view.SetPreferences(ui.Preferences{ReduceMotion: true, ReduceTransparency: true})
			view.Frame()
			saveTestFrame(t, view, "frosted-app-settings-opaque-"+tc.lang+".png")
		})
	}
}
