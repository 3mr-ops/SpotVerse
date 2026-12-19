package app

import (
	"github.com/egoist/mygo/ui"
	"testing"
	"vinyl/internal/l10n"
)

func TestQuickActionsKeyboard(t *testing.T) {
	for _, tc := range []struct{ lang, query string }{{"en", "setting"}, {"ar", "إعداد"}} {
		t.Run(tc.lang, func(t *testing.T) {
			testLanguage(t, tc.lang)
			a := newTestApp()
			v := ui.NewTester(a.view, 740, 670)
			v.Frame()
			v.Key(ui.Cmd, ui.KeyK)
			v.Frame()
			if a.quickActions.open {
				t.Fatal("existing search shortcut was stolen")
			}
			v.Key(quickActionsMods, ui.KeyK)
			v.Frame()
			if !a.quickActions.open || !v.HasText(l10n.T("Quick actions")) || len(a.quickActionMatches("")) != 3 {
				t.Fatal("localized command list did not open")
			}
			v.Type("xxxx")
			v.Frame()
			v.Key(0, ui.KeyEnter)
			v.Frame()
			if !a.quickActions.open || !v.HasText(l10n.T("No matching actions")) {
				t.Fatal("no-match Enter should not run an action")
			}
			v.Key(0, ui.KeyEscape)
			v.Frame()
			if a.quickActions.open {
				t.Fatal("Escape did not dismiss")
			}
			v.Key(quickActionsMods, ui.KeyK)
			v.Frame()
			v.Type(tc.query)
			v.Frame()
			if a.quickActions.query != tc.query || len(a.quickActionMatches(tc.query)) != 1 {
				t.Fatalf("search did not narrow to Settings: %q", a.quickActions.query)
			}
			v.Key(0, ui.KeyEnter)
			v.Frame()
			if a.quickActions.open || a.route.page != pageSettings || a.pl.Playing() {
				t.Fatal("Enter should navigate to Settings without playing")
			}
		})
	}
}

func TestQuickActionsCustomBinding(t *testing.T) {
	a := newTestApp()
	a.settings.Hotkeys = map[string]string{"play": accelerator(ui.InputEvent{Mods: quickActionsMods, Key: ui.KeyK})}
	v := ui.NewTester(a.view, 740, 670)
	v.Frame()
	v.Key(quickActionsMods, ui.KeyK)
	v.Frame()
	if a.quickActions.open {
		t.Fatal("palette stole a custom shortcut binding")
	}
}

func TestQuickActionsDoesNotOpenAboveVisualizerGallery(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			a := newTestApp()
			view := ui.NewTester(func(c *ui.Context) {
				a.shortcuts(c)
				ui.Row(c).FillWidth().Center().Padding(15).Children(func() { a.visualizerSelector(c) })
				a.quickActionsView(c)
			}, 600, 580)
			view.SetPreferences(ui.Preferences{ReduceMotion: true})
			view.Frame()
			click(t, view, l10n.T("Visualizer"))
			view.Frame()
			view.Key(quickActionsMods, ui.KeyK)
			view.Frame()
			if !a.visualizerOpen || a.quickActions.open {
				t.Fatal("Quick Actions stole focus from the active visualizer gallery")
			}
			view.Key(0, ui.KeyEscape)
			view.Frame()
			view.Key(quickActionsMods, ui.KeyK)
			view.Frame()
			if a.visualizerOpen || !a.quickActions.open {
				t.Fatal("Quick Actions did not become available after closing the gallery")
			}
		})
	}
}
