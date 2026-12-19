package app

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

func TestDiscoverCardLibraryCheckmark(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			a := newTestApp()
			item := spotify.Playlist{ID: "spotify:album:owned", Name: "Same title"}
			a.profile = &spotify.Profile{UserID: "fixture-listener"}
			v := ui.NewTester(func(c *ui.Context) {
				a.pal = paletteFor(c.Theme())
				ui.Column(c).Width(140).Children(func() { a.playlistCard(c.Key(item.ID), &item) })
			}, 340, 400)
			if lang == "ar" {
				v.SetDirection(ui.RightToLeft)
			}
			read := func(want string) ui.Rect {
				t.Helper()
				v.Frame()
				node, ok := v.AccessByRole(ui.RoleButton, item.Name)
				if !ok || node.Description != want {
					t.Fatalf("card description %q, want %q (exists %v)", node.Description, want, ok)
				}
				return node.Bounds
			}
			unmarked := read("")
			a.saved = []spotify.Playlist{{ID: "spotify:album:other", Name: item.Name}}
			read("")
			a.saved = append(a.saved, item)
			if marked := read(l10n.T("In your library")); marked != unmarked {
				t.Fatal("checkmark moved or resized the card")
			}
			if err := v.Click(item.Name); err != nil {
				t.Fatal(err)
			}
			if a.next == nil || a.next.playlist != item.ID {
				t.Fatal("checkmark interfered with opening the card")
			}
			a.profile = nil
			read("")
		})
	}
}

func TestLibraryCheckmarkOnlyMarksKnownCollections(t *testing.T) {
	a := newTestApp()
	a.profile = &spotify.Profile{UserID: "fixture-listener"}
	a.mine = []spotify.Playlist{{ID: "spotify:playlist:mine"}, {ID: "spotify:album:not-owned-album"}}
	a.saved = []spotify.Playlist{{ID: "spotify:playlist:kept"}, {ID: "spotify:album:kept"}, {ID: spotify.LikedURI}, {ID: "spotify:track:kept"}, {ID: "spotify:playlist:"}}
	for _, uri := range []string{"spotify:playlist:mine", "spotify:playlist:kept", "spotify:album:kept"} {
		if !a.knownLibraryCollection(uri) {
			t.Fatal("missing checkmark", uri)
		}
	}
	for _, uri := range []string{spotify.LikedURI, "spotify:track:kept", "spotify:playlist:missing", "spotify:playlist:", "spotify:album:not-owned-album"} {
		if a.knownLibraryCollection(uri) {
			t.Fatal("inferred checkmark", uri)
		}
	}
}
