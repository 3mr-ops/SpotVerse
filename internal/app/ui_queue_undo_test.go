package app

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

func TestLocalQueueUndoButton(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			a := newTestApp()
			a.pl.Cue([]spotify.Track{{ID: "first", Name: "First"}, {ID: "second", Name: "Second"}, {ID: "third", Name: "Third"}})
			v := ui.NewTester(func(c *ui.Context) {
				a.pal = paletteFor(c.Theme())
				ui.Column(c).Fill().Children(func() { a.queuePane(c) })
			}, 640, 450)
			if lang == "ar" {
				v.SetDirection(ui.RightToLeft)
			}
			label := l10n.T("Undo last queue move")
			v.Frame()
			if _, ok := v.AccessByRole(ui.RoleButton, label); ok {
				t.Fatal("undo shown with no move")
			}
			if !a.pl.MoveInQueue([]int{2}, 1) {
				t.Fatal("fixture move failed")
			}
			v.Frame()
			if err := v.Click(label); err != nil {
				t.Fatal(err)
			}
			v.Frame()
			order, at := a.pl.PlayOrder()
			if !slices.Equal(order, []int{0, 1, 2}) || at != 0 || a.pl.Playing() {
				t.Fatalf("undo changed playback: %v", order)
			}
			if _, ok := v.AccessByRole(ui.RoleButton, label); ok {
				t.Fatal("used undo still shown")
			}
			a.pl.MoveInQueue([]int{2}, 1)
			a.connect = &connectState{ref: &spotify.ConnectRef{}}
			v.Frame()
			if _, ok := v.AccessByRole(ui.RoleButton, label); ok || a.pl.CanUndoQueueMove() {
				t.Fatal("Spotify Connect must not accept local undo")
			}
		})
	}
}
