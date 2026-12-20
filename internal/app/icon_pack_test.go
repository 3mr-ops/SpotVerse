package app

import (
	"bytes"
	"testing"
	"time"

	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
)

func TestStudioLineIconPackKeepsControlsStable(t *testing.T) {
	for _, glyph := range []*ui.SVG{iconHome, iconSearch, iconPlay, iconPause, iconPrev, iconNext, iconVolume, iconMute} {
		studio := iconForPack("studio-line", glyph)
		if studio == glyph || studio == iconForPack("rounded", glyph) {
			t.Fatal("covered glyph is not drawn independently")
		}
	}
	if rounded := iconForPack("rounded", iconTrash); rounded == nil || rounded == iconTrash || rounded != roundedExtraGlyphs[iconIDTrash] {
		t.Fatal("Rounded did not use its authored Trash role")
	}
	for _, pack := range []string{"", "rounded", "studio-line", "invalid"} {
		if iconForPack(pack, artistInstagramIcon) != artistInstagramIcon {
			t.Fatalf("%q changed a fixed external brand mark", pack)
		}
	}
	for _, locale := range []string{"en", "ar"} {
		t.Run(locale, func(t *testing.T) {
			old := i18n.Locale()
			i18n.SetLocaleFunc(func() string { return locale })
			t.Cleanup(func() { i18n.SetLocaleFunc(func() string { return old }) })
			if locale == "ar" && l10n.T("Studio Line") == "Studio Line" {
				t.Fatal("missing Arabic translation")
			}
			var pack string
			playing := false
			builds := 0
			view := ui.NewTesterWith(func(c *ui.Context) {
				builds++
				theme := *c.Theme()
				theme.IconPack = pack
				c.SetTheme(&theme)
				ui.Column(c).Width(240).Background(ui.Hex("#101010")).Children(func() {
					playPausePill(c.Key("play"), playing, ui.Hex("#eeeeee"), ui.Hex("#101010")).
						OnClick(func() { playing = !playing })
				})
			}, 240, 56, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			if locale == "ar" {
				view.SetDirection(ui.RightToLeft)
			}
			before, ok := view.Find(l10n.T("Play"))
			if !ok {
				t.Fatal("missing Play label")
			}
			pixels := bytes.Clone(view.Image().Pix)
			pack = "studio-line"
			view.Frame()
			if got, ok := view.Find(l10n.T("Play")); !ok || got != before {
				t.Fatalf("icon selection moved or hid Play label: %v vs %v", got, before)
			}
			if bytes.Equal(pixels, view.Image().Pix) {
				t.Fatal("selected outline glyph did not visibly change")
			}
			if err := view.Click(l10n.T("Play")); err != nil {
				t.Fatal(err)
			}
			if !playing {
				t.Fatal("new icon intercepted the playback click")
			}
			if _, ok := view.Find(l10n.T("Pause")); !ok {
				t.Fatal("playback did not show Pause")
			}
			idleBuilds := func(packName string) int {
				pack = packName
				view.Move(235, 53) // Away from the pill's shared hover feedback.
				view.Frame()
				view.Advance(time.Second) // Let shared button/theme work settle.
				start := builds
				view.Advance(3 * time.Second)
				return builds - start
			}
			if standard, studio := idleBuilds(""), idleBuilds("studio-line"); standard != 0 || studio != standard {
				t.Fatalf("idle view rebuilt frames: standard=%d, Studio Line=%d", standard, studio)
			}
		})
	}
}
