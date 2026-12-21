package app

import (
	"errors"
	"github.com/egoist/mygo/ui"
	"os"
	"path/filepath"
	"testing"
	"time"
	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

func TestBroadcastWidgetPickerInHome(t *testing.T) {
	oldPreview := PrivatePreview
	PrivatePreview = true
	t.Cleanup(func() { PrivatePreview = oldPreview })
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			a := newTestApp()
			a.settings.AppTheme, a.settings.CarbonHome = carbonThemeID, carbonGridHome
			a.settings.Language = lang
			a.settings.path = filepath.Join(t.TempDir(), "settings.json")
			a.homeSections = matrixProofShelves(a, false)
			a.route = route{page: pageHome}
			a.played = []spotify.Track{{ID: "history", Name: "History widget fixture"}}
			a.pl.Cue([]spotify.Track{{ID: "current", Name: "Queue current fixture"}, {ID: "next", Name: "Queue next fixture"}})
			a.playlists[spotify.LikedURI] = &spotify.Playlist{ID: spotify.LikedURI, Tracks: []spotify.Track{{ID: "liked", Name: "Liked widget fixture"}}}
			if got := a.broadcastWidgetRows(broadcastWidgetRecent); len(got) != 1 || got[0].ID != "history" {
				t.Fatal("history is wrong")
			}
			if got := a.broadcastWidgetRows(broadcastWidgetLiked); len(got) != 1 || got[0].ID != "liked" {
				t.Fatal("liked songs are wrong")
			}
			v := ui.NewTesterWith(a.view, 1440, 880, ui.TesterOptions{Dark: true, Preferences: ui.Preferences{ReduceMotion: true}})
			if lang == "ar" {
				v.SetDirection(ui.RightToLeft)
			}
			v.Frame()
			v.Advance(300 * time.Millisecond)
			label := l10n.T("Choose a widget")
			if v.HasText(label) {
				t.Fatal("picker outside Edit Home")
			}
			edit, save, cancel := l10n.T("Edit Home"), l10n.T("Save"), l10n.T("Cancel")
			click(t, v, edit)
			path := homeLayoutPath(a.settings.path, a.profile.UserID)
			orig := a.homeLayout.draft.broadcast()
			if !v.HasText(label) || orig.Widget != broadcastWidgetFolders {
				t.Fatal("missing picker or migrated default")
			}
			choose := func(w broadcastWidget) {
				title := l10n.T(w.spec().title)
				el, ok := v.AccessByRole(ui.RoleToggleButton, title)
				if !ok || el.Offscreen {
					t.Fatalf("missing choice: %q", title)
				}
				v.ClickAt(el.Bounds.X+el.Bounds.W/2, el.Bounds.Y+el.Bounds.H/2)
				v.Frame()
				next := a.homeLayout.draft.broadcast()
				selected, ok := v.AccessByRole(ui.RoleToggleButton, title)
				if !ok || !selected.Checked || next.Widget != w || next.Order != orig.Order || next.Weights != orig.Weights {
					t.Fatalf("selection failed: %+v", next)
				}
				if _, ok := v.AccessByRole(ui.RoleButton, l10n.T(w.spec().open)); w.spec().open != "" && ok {
					t.Fatal("draft can execute widget actions")
				}
			}
			for _, w := range []broadcastWidget{broadcastWidgetRecent, broadcastWidgetLiked, broadcastWidgetClock, broadcastWidgetWeather, broadcastWidgetQuickLook, broadcastWidgetQueue} {
				choose(w)
			}
			if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("draft wrote layout: %v", err)
			}
			click(t, v, cancel)
			if a.homeLayout.saved.broadcast() != orig {
				t.Fatal("Cancel changed saved widget")
			}
			click(t, v, edit)
			choose(broadcastWidgetQueue)
			click(t, v, save)
			saved, err := readHomeLayout(path)
			if err != nil || saved.broadcast().Widget != broadcastWidgetQueue {
				t.Fatalf("saved widget: %+v, %v", saved, err)
			}
			a.homeLayout = homeLayoutPanel{}
			v.Frame()
			if !v.HasText("Queue next fixture") {
				t.Fatal("saved widget lacks next track")
			}
			click(t, v, l10n.T("Open queue"))
			if !a.nowPlaying || a.npPane != paneQueue || a.pl.Current() == nil || a.pl.Current().ID != "current" || a.pl.Playing() {
				t.Fatal("queue opening changed playback")
			}
		})
	}
}
