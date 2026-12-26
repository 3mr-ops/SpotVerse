package app

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

func TestFolderMemberPageBounds(t *testing.T) {
	for _, tc := range []struct {
		total, cols, anchor, page, pages, first, last int
	}{
		{0, 0, 36, 0, 1, 0, 0},
		{100, 4, 0, 0, 13, 0, 8},
		{100, 4, 99, 12, 13, 96, 100},
		{100, 2, 99, 24, 25, 96, 100},
		{9, 1, 14, 4, 5, 8, 9},
	} {
		page, pages, first, last := folderMemberBounds(tc.total, tc.cols, tc.anchor)
		if page != tc.page || pages != tc.pages || first != tc.first || last != tc.last {
			t.Fatalf("total/columns/anchor %d/%d/%d => %d/%d [%d:%d]", tc.total, tc.cols, tc.anchor, page, pages, first, last)
		}
	}
}

func TestFolderMemberBrowserResponsiveBackAndCachedArtwork(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			paths := fakePlaylistFolderPaths(t)
			a := newTestApp()
			a.settings = defaultSettings()
			a.settings.Language = lang
			owner := a.profile.UserID
			dir := "Evening rotation"
			if lang == "ar" {
				dir = "مختارات المساء"
			}
			const total = 11
			entries := make([]folderEntry, total)
			for i := range entries {
				uri := fmt.Sprintf("spotify:playlist:folderBrowser%02d", i+1)
				name := fmt.Sprintf("Late session %02d", i+1)
				if lang == "ar" && i%3 != 1 {
					name = fmt.Sprintf("جلسة المساء %02d", i+1)
				}
				source := fmt.Sprintf("fixture:folder-browser-%02d", i+1)
				a.setCachedPlaylist(uri, &spotify.Playlist{ID: uri, Name: name, CoverURL: source})
				if i != 1 {
					a.art.art[regularCoverRequest(source, 192)] = &artwork{bmp: folderStackSyntheticBitmap(i % 3)}
				}
				entries[i] = folderEntry{URI: uri, Name: name}
			}
			path := paths(owner)
			if _, err := changePlaylistFolderStore(path, func(s *playlistFolderStore) error {
				if err := s.makeFolder(dir); err != nil {
					return err
				}
				s.folder(1).ShowOnHome = true
				s.folder(1).Playlists = entries
				return nil
			}); err != nil {
				t.Fatal(err)
			}
			a.show(route{page: pagePlaylistFolders, folderID: 1, folderAccount: owner})
			view := ui.NewTesterWith(a.view, 1150, 790, ui.TesterOptions{
				Dark: true, Preferences: ui.Preferences{ReduceMotion: true},
			})
			if lang == "ar" {
				view.SetDirection(ui.RightToLeft)
			}
			view.Frame()
			openLabel := func(i int) string { return l10n.T("Open playlist") + ": " + entries[i].Name }
			countMounted := func() int {
				n := 0
				for i := range entries {
					if _, ok := view.AccessByRole(ui.RoleButton, openLabel(i)); ok {
						n++
					}
				}
				return n
			}
			if got := countMounted(); got < 6 || got > 8 {
				t.Fatalf("wide folder mounted %d covers; expected only two rows", got)
			}
			hit, ok := view.AccessByRole(ui.RoleButton, openLabel(0))
			if !ok {
				t.Fatal("no first cover")
			}
			x, y := int(hit.Bounds.X+hit.Bounds.W*.50), int(hit.Bounds.Y+hit.Bounds.H*.45)
			r, g, b, aa := view.Image().At(x, y).RGBA()
			if r>>8 != 233 || g>>8 != 140 || b>>8 != 31 || aa>>8 != 255 {
				t.Fatalf("real cached cover was not rendered at its own center: %v %v %v %v", r>>8, g>>8, b>>8, aa>>8)
			}
			saveTestFrame(t, view, "folder-members-full-"+lang+".png")
			click(t, view, l10n.T("Next page"))
			view.Frame()
			chosen := -1
			for i := 6; i < len(entries); i++ {
				if _, ok := view.AccessByRole(ui.RoleButton, openLabel(i)); ok {
					chosen = i
					break
				}
			}
			if chosen < 0 {
				t.Fatal("next page did not show a new member")
			}
			if len(a.art.busy) != 0 {
				t.Fatal("folder art must be cached-only")
			}
			click(t, view, openLabel(chosen))
			if a.route.page != pagePlaylist || a.route.playlist != entries[chosen].URI {
				t.Fatalf("clicked the wrong playlist: %+v", a.route)
			}
			workFromOpenedPlaylist := len(a.art.busy)
			a.back()
			view.Frame()
			view.Frame()
			if a.route.folderID != 1 || !view.Focused(openLabel(chosen)) {
				t.Fatal("back from playlist did not restore the pinned folder and its focused cover")
			}
			view.SetSize(578, 760)
			view.Frame()
			narrow, ok := view.AccessByRole(ui.RoleButton, openLabel(chosen))
			if !ok || countMounted() > 2 || narrow.Bounds.W < 110 || narrow.Bounds.W > folderMemberMax || narrow.Bounds.W != narrow.Bounds.H {
				t.Fatalf("compact reflow lost chosen cover or exceeded its bounded one-column footprint: %+v", narrow.Bounds)
			}
			saveTestFrame(t, view, "folder-members-compact-"+lang+".png")
			if len(a.art.busy) != workFromOpenedPlaylist || len(a.loadingPl) != 0 || a.pl.Current() != nil {
				t.Fatal("browsing a local folder queued unnecessary artwork, playlist or playback work")
			}
			a.profile.UserID = "another-fixture-owner"
			if a.folderMemberAvailable(owner, 1, entries[chosen].URI) {
				t.Fatal("stale menu accepted another Spotify account")
			}
		})
	}
}
