package app

import (
	"bytes"
	"go/ast"
	"go/parser"
	"go/token"
	"image"
	"image/png"
	"os"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

func TestNativeMenuIconUsesSelectedPackAndContrast(t *testing.T) {
	standard := nativeIconStyle{}.menuIcon(iconPlay)
	lens := nativeIconStyle{pack: lensIconPack}.menuIcon(iconPlay)
	photo := nativeIconStyle{pack: photographicIconPack}.menuIcon(iconPlay)
	high := nativeIconStyle{pack: photographicIconPack, highContrast: true}.menuIcon(iconPlay)
	if standard == nil || lens == nil || photo == nil || high == nil {
		t.Fatal("a native menu rendition is missing")
	}
	if !standard.PlatformMenuIcon().Template || !lens.PlatformMenuIcon().Template ||
		photo.PlatformMenuIcon().Template || !high.PlatformMenuIcon().Template {
		t.Fatal("vector, photographic, or high-contrast menu rendition lost its expected tint mode")
	}
	if bytes.Equal(standard.PlatformMenuIcon().PNG, lens.PlatformMenuIcon().PNG) ||
		bytes.Equal(photo.PlatformMenuIcon().PNG, high.PlatformMenuIcon().PNG) {
		t.Fatal("the selected pack did not change the actual menu PNG")
	}
	if repeated := (nativeIconStyle{pack: photographicIconPack}).menuIcon(iconPlay); repeated != photo {
		t.Fatal("a static menu raster was rebuilt")
	}

	fixed := strokeIcon(`<path d="M5 5h14v14H5z"/>`)
	if a, b := (nativeIconStyle{}).menuIcon(fixed), (nativeIconStyle{pack: photographicIconPack}).menuIcon(fixed); a == nil || a != b {
		t.Fatal("a non-registry mark lost its original native identity")
	}
	if (nativeIconStyle{}).menuIcon(nil) != nil {
		t.Fatal("an existing text-only action got an icon")
	}
}

func TestNativeMenuPackSwitchPreservesTrackActionENAR(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			a := newTestApp()
			a.settings = defaultSettings()
			a.settings.AppTheme = dotMatrixTheme
			tr := &spotify.Track{ID: "preview", Name: "Fixture", Duration: 200000}
			if style := a.nativeIcons(); style.pack != dotMatrixTheme {
				t.Fatalf("Theme icons did not use Dot Matrix in native menus: %q", style.pack)
			}
			var copied string
			old := copyText
			copyText = func(text string) error { copied = text; return nil }
			t.Cleanup(func() { copyText = old })
			v := ui.NewTester(func(c *ui.Context) { a.songMenu(c, tr, 18, ui.RGB(200, 200, 200)) }, 400, 300)
			if lang == "ar" {
				v.SetDirection(ui.RightToLeft)
			}
			for _, pack := range []string{lensIconPack, photographicIconPack} {
				a.settings.IconPack = pack
				if style := a.nativeIcons(); style.pack != pack {
					t.Fatalf("explicit native icon pack lost to Theme icons: %q", style.pack)
				}
				v.Frame()
				click(t, v, l10n.T("More"))
				if err := v.ChooseMenuItem(l10n.T("Copy link")); err != nil {
					t.Fatal(err)
				}
				v.Frame()
				if copied != "https://open.spotify.com/track/preview" || a.pl.Current() != nil {
					t.Fatal("pack switch changed or triggered a playback action")
				}
				copied = ""
			}
		})
	}
}

func TestNativeThumbPackSwitchRefreshesWithoutPlaybackChange(t *testing.T) {
	a := newTestApp()
	a.settings = defaultSettings()
	a.pl.Cue([]spotify.Track{{ID: "fixture", Name: "Fixture", Duration: 200000}})
	a.pl.AttachFixtureOutput(thumbTestOutput{})
	a.pl.TogglePlay()
	base := a.thumbButtons()
	sig := a.thumbSignature(a.nativeIcons())

	a.settings.IconPack = pinpointIconPack
	styled := a.thumbButtons()
	if a.thumbSignature(a.nativeIcons()) == sig || a.pl.Playing() {
		t.Fatal("changing pack while paused did not request a real native toolbar refresh")
	}
	for i, button := range styled {
		if button.ToolTip != base[i].ToolTip || button.Disabled != base[i].Disabled ||
			bytes.Equal(button.Icon, base[i].Icon) {
			t.Fatalf("button %d did not keep its action and get the selected pack", i)
		}
		img, err := png.Decode(bytes.NewReader(button.Icon))
		if err != nil || img.Bounds() != image.Rect(0, 0, 32, 32) {
			t.Fatalf("invalid taskbar PNG: %v", err)
		}
	}
	styled[1].Click(&styled[1], nil)
	if !a.pl.Playing() || bytes.Equal(a.thumbButtons()[1].Icon, styled[1].Icon) {
		t.Fatal("pack-aware ThumbBar did not play or update its pause image")
	}
	a.thumbDark = true
	playing := a.thumbButtons()
	if bytes.Equal(playing[0].Icon, styled[0].Icon) {
		t.Fatal("the Windows thumbnail buttons lost their dark-taskbar ink")
	}

	// The actual taskbar route should pick the new Prev/Pause/Next
	// cutouts, not flatten them to the normal ink or disturb playback.
	activeSignature := a.thumbSignature(a.nativeIcons())
	a.settings.IconPack = photographicIconPack
	photos := a.thumbButtons()
	if len(photos) != 3 || a.thumbSignature(a.nativeIcons()) == activeSignature ||
		!a.pl.Playing() || a.pl.Current() == nil || a.pl.Current().ID != "fixture" {
		t.Fatal("Photographic taskbar refresh changed the active playback state")
	}
	for i, b := range photos {
		img, err := png.Decode(bytes.NewReader(b.Icon))
		if err != nil || img.Bounds() != image.Rect(0, 0, 32, 32) ||
			b.ToolTip != playing[i].ToolTip || b.Disabled != playing[i].Disabled {
			t.Fatalf("Photographic taskbar icon %d changed action or PNG bounds: %v", i, err)
		}
		chromatic := 0
		for y := 0; y < 32; y++ {
			for x := 0; x < 32; x++ {
				r, g, b, alpha := img.At(x, y).RGBA()
				if (x < 4 || x >= 28 || y < 4 || y >= 28) && alpha != 0 {
					t.Fatalf("Photographic taskbar icon %d painted into its transparent inset", i)
				}
				if alpha >= 32768 && (r != g || g != b) {
					chromatic++
				}
			}
		}
		if chromatic < 20 {
			t.Fatalf("Photographic taskbar icon %d used ink fallback instead of the new cutout", i)
		}
	}
	if bytes.Equal(photos[0].Icon, photos[2].Icon) || bytes.Equal(photos[0].Icon, photos[1].Icon) ||
		bytes.Equal(photos[1].Icon, photos[2].Icon) {
		t.Fatal("Photographic taskbar reused an image across distinct transport actions")
	}
}

func TestNativeMenuIconProductionCallsStayCentralized(t *testing.T) {
	files, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	set := token.NewFileSet()
	for _, entry := range files {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(set, name, nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(file, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			switch sel.Sel.Name {
			case "NewMenuIcon", "NewMenuIconSVG":
				if owner, ok := sel.X.(*ast.Ident); ok && owner.Name == "mygo" && name != "native_icon_adapters.go" {
					t.Errorf("%s creates a native icon outside the selected-pack adapter", set.Position(call.Pos()))
				}
			case "Icon":
				if len(call.Args) != 1 {
					break // not a native menu's Icon(image) setter
				}
				arg, ok := call.Args[0].(*ast.CallExpr)
				if ok {
					method, ok := arg.Fun.(*ast.SelectorExpr)
					if ok && method.Sel.Name == "menuIcon" {
						break
					}
				}
				t.Errorf("%s bypasses the selected-pack menu adapter", set.Position(call.Pos()))
			}
			return true
		})
	}
}
