package app

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
)

func TestPixelPaletteUsesConsoleThemeInLightAndDark(t *testing.T) {
	for name, host := range map[string]*ui.Theme{"light": ui.LightTheme(), "dark": ui.DarkTheme()} {
		t.Run(name, func(t *testing.T) {
			testLanguage(t, "ar")
			a := newTestApp()
			a.settings.PixelDeckColor = "redline"
			palette := pixelDeckColors(a.settings.PixelDeckColor, ui.Transparent, false)
			view := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(host)
				ui.Column(c).Padding(12).Children(func() { a.pixelDeckColorPicker(c, palette) })
			}, 260, 205)
			view.SetDirection(ui.RightToLeft)
			view.Frame()
			r, ok := view.Find(l10n.T("Pixel Deck color"))
			if !ok || !view.HasText(l10n.T("Redline")) {
				t.Fatal("styled selector lost its localized value or accessible label")
			}
			cr, cg, cb, _ := view.Image().At(int(r.X+4), int(r.Y+r.H/2)).RGBA()
			if uint8(cr>>8) != palette.stage.R || uint8(cg>>8) != palette.stage.G || uint8(cb>>8) != palette.stage.B {
				t.Fatalf("host %s leaked into console trigger: #%02x%02x%02x", name, cr>>8, cg>>8, cb>>8)
			}
			if err := view.Click(l10n.T("Pixel Deck color")); err != nil {
				t.Fatal(err)
			}
			if err := view.Click(l10n.T("Acid Lime")); err != nil || a.settings.PixelDeckColor != "acid" {
				t.Fatalf("localized scoped selector didn't choose acid: %v", err)
			}
			saveTestFrame(t, view, "astra-pixel-picker-"+name+"-ar.png")
		})
	}
}

func TestNowPlayingDarkPopoversRetainIconPack(t *testing.T) {
	for _, choice := range []string{"instrument", "studio-line", "rounded", ""} {
		if got := nowPlayingDarkTheme(choice).IconPack; got != choice {
			t.Fatalf("dark Connect/song menus changed icon pack %q to %q", choice, got)
		}
	}
}
