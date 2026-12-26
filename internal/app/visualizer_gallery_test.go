package app

import (
	"testing"
	"time"

	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
	"vinyl/internal/l10n"
)

// The gallery keeps every choice accessible when mirrored and applies it with
// keyboard confirmation, without running a spectrum in the thumbnails.
func TestVisualizerGalleryKeyboardAndRTL(t *testing.T) {
	previous := i18n.Locale()
	t.Cleanup(func() { i18n.SetLocaleFunc(func() string { return previous }) })
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			i18n.SetLocaleFunc(func() string { return lang })
			a := newTestApp()
			a.settings = defaultSettings()
			view := ui.NewTester(func(c *ui.Context) {
				ui.Row(c).FillWidth().Center().Padding(15).Children(func() { a.visualizerSelector(c) })
			}, 350, 460)
			if lang == "ar" {
				view.SetDirection(ui.RightToLeft)
			}
			view.SetPreferences(ui.Preferences{ReduceMotion: true})
			view.Frame()
			click(t, view, l10n.T("Visualizer"))
			view.Frame()
			view.Move(4, 440)
			view.Advance(time.Second)
			album, ok := view.Find(l10n.T("Album cover"))
			table, ok2 := view.Find(l10n.T("Turntable"))
			if !ok || !ok2 || album.X < 0 || table.X < 0 || album.X+album.W > 351 || table.X+table.W > 351 || album.Y != table.Y {
				t.Fatalf("first row out of view: %v %v", album, table)
			}
			if (album.X > table.X) != (lang == "ar") {
				t.Fatalf("option order not mirrored: %v %v", album, table)
			}
			if selected, ok := view.AccessByRole(ui.RoleOption, l10n.T("Album cover")); !ok || !selected.Selected {
				t.Fatalf("current choice not exposed as selected: %+v", selected)
			}
			saveTestFrame(t, view, "visualizer-gallery-"+lang+".png")
			if !view.Focused(l10n.T("Album cover")) {
				t.Fatal("the current tile did not get focus")
			}
			if a.spectrum != nil || view.FramePending() {
				t.Fatal("static tile requested ongoing work")
			}
			arrow := ui.KeyRight
			if lang == "ar" {
				arrow = ui.KeyLeft
			}
			view.Key(0, arrow)
			view.Frame()
			if !view.Focused(l10n.T("Turntable")) || a.settings.LyricsVisualizer != "" {
				t.Fatal("navigation skipped the next option or prematurely selected it")
			}
			view.Key(0, ui.KeySpace)
			view.Frame()
			if a.settings.LyricsVisualizer != "turntable" || a.visualizerOpen {
				t.Fatal("key did not apply focused visualizer and close the gallery")
			}
			if !view.Focused(l10n.T("Visualizer")) {
				t.Fatal("selection did not restore trigger focus")
			}
			click(t, view, l10n.T("Visualizer"))
			view.Frame()
			view.Key(0, ui.KeyEscape)
			view.Frame()
			if a.visualizerOpen || !view.Focused(l10n.T("Visualizer")) {
				t.Fatal("Escape did not close the gallery and restore focus")
			}
		})
	}
}
