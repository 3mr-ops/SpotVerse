package app

import (
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

// The listener's playlists in the tests.
const (
	pl10 = "spotify:playlist:10"
	pl11 = "spotify:playlist:11"
	pl12 = "spotify:playlist:12"
	pl20 = "spotify:playlist:20"
)

// editTestApp is signed in, with liked songs, two playlists of their own
// and one saved, and shows their playlist 10.
func editTestApp() *app {
	a := newTestApp()
	a.settings = defaultSettings()
	a.profile = &spotify.Profile{UserID: "1", Nickname: "小明"}
	a.mine = []spotify.Playlist{
		{ID: spotify.LikedURI, Name: "Liked Songs"},
		{ID: pl10, Name: "通勤"},
		{ID: pl11, Name: "睡前"},
	}
	a.saved = []spotify.Playlist{{ID: pl20, Name: "飙升榜"}}
	a.playlists[pl10] = &spotify.Playlist{ID: pl10, Name: "通勤", Tracks: []spotify.Track{
		{ID: "1", UID: "u1", Name: "一张相片", Artists: []spotify.Artist{{Name: "林宥嘉"}}, Duration: 200000},
		{ID: "2", UID: "u2", Name: "宝船", Artists: []spotify.Artist{{Name: "DOUDOU"}}, Duration: 200000},
	}}
	a.route = route{page: pagePlaylist, playlist: pl10}
	return a
}

// Choosing one of the listener's playlists from a song's menu adds the
// song to it, and the menu offers neither the liked songs nor the
// playlist the song is listed in.
func TestAddSongToPlaylist(t *testing.T) {
	type add struct{ pid, song string }
	calls := make(chan add, 1)
	addToPlaylist = func(pid string, songs ...string) error { calls <- add{pid, songs[0]}; return nil }
	defer func() { addToPlaylist = spotify.AddToPlaylist }()

	a := editTestApp()
	tt := ui.NewTester(a.view, 1200, 800)
	tt.Frame()
	if err := tt.RightClick("宝船"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("Add to playlist", "通勤"); err == nil {
		t.Error("offered to add the song to the playlist it is in")
	}
	if err := tt.ChooseMenuItem("Add to playlist", "Liked Songs"); err == nil {
		t.Error("offered to add the song to the liked songs")
	}
	if err := tt.ChooseMenuItem("Add to playlist", "睡前"); err != nil {
		t.Fatalf("%v; the menu shows %q", err, tt.Menu())
	}
	tt.Frame()
	if got := <-calls; got != (add{pl11, "2"}) {
		t.Errorf("added %+v, want song 2 to playlist 11", got)
	}
}

// Removing a song from the listener's playlist takes its row away at once,
// and asks Spotify to take out its place in the list.
func TestRemoveSongFromPlaylist(t *testing.T) {
	type del struct{ pid, uid string }
	calls := make(chan del, 1)
	removeFromPlaylist = func(pid string, uids ...string) error { calls <- del{pid, uids[0]}; return nil }
	defer func() { removeFromPlaylist = spotify.RemoveFromPlaylist }()

	a := editTestApp()
	// Playing the playlist: the queue keeps the song.
	a.pl.Cue(a.playlists[pl10].Tracks)
	tt := ui.NewTester(a.view, 1200, 800)
	tt.Frame()
	if err := tt.RightClick("宝船"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("Remove from playlist"); err != nil {
		t.Fatalf("%v; the menu shows %q", err, tt.Menu())
	}
	tt.Frame()
	if got := <-calls; got != (del{pl10, "u2"}) {
		t.Errorf("removed %+v, want song 2 (u2) from playlist 10", got)
	}
	if _, ok := tt.Find("宝船"); ok {
		t.Error("the song's row is still listed")
	}
	if q := a.pl.Queue(); len(q) != 2 || q[1].ID != "2" {
		t.Errorf("removing the song changed the queue playing: %v", q)
	}
}

// Undo on the toast after removing a song puts it back where it was, and
// asks Spotify to add it after the song that was above it (#73).
func TestUndoRemovingSong(t *testing.T) {
	a, _ := moveApp(t)
	removeFromPlaylist = func(string, ...string) error { return nil }
	type put struct {
		ids   []string
		after string
	}
	puts := make(chan put, 1)
	putInPlaylist = func(pid string, ids []string, after string) error { puts <- put{ids, after}; return nil }
	defer func() { removeFromPlaylist, putInPlaylist = spotify.RemoveFromPlaylist, spotify.PutInPlaylist }()
	tt := ui.NewTester(a.view, 1200, 800)
	tt.Frame()
	if err := tt.RightClick("宝船"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("Remove from playlist"); err != nil {
		t.Fatalf("%v; the menu shows %q", err, tt.Menu())
	}
	tt.Frame()
	if err := tt.Click("Undo"); err != nil {
		t.Fatalf("no Undo after removing: %v", err)
	}
	tt.Frame()
	if got, want := listed(a), []string{"一张相片", "宝船", "晴天"}; !slices.Equal(got, want) {
		t.Errorf("after undoing the playlist lists %v, want %v", got, want)
	}
	if got := <-puts; !slices.Equal(got.ids, []string{"2"}) || got.after != "u1" {
		t.Errorf("asked Spotify to put back %+v, want song 2 after u1", got)
	}
}

// A playlist the listener saved, not made, offers no removing.
func TestNoRemovingFromSavedPlaylist(t *testing.T) {
	a := editTestApp()
	a.playlists[pl20] = &spotify.Playlist{ID: pl20, Name: "飙升榜", Tracks: a.playlists[pl10].Tracks}
	a.route = route{page: pagePlaylist, playlist: pl20}
	tt := ui.NewTester(a.view, 1200, 800)
	tt.Frame()
	if err := tt.RightClick("宝船"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("Remove from playlist"); err == nil {
		t.Error("offered to remove a song from a saved playlist")
	}
}

// The sidebar's plus asks for a name, and Enter makes the playlist so
// named.
func TestCreatePlaylist(t *testing.T) {
	names := make(chan string, 1)
	createPlaylist = func(user, name string) (*spotify.Playlist, error) {
		names <- user + ":" + name
		return &spotify.Playlist{ID: pl12, Name: name}, nil
	}
	defer func() { createPlaylist = spotify.CreatePlaylist }()

	a := editTestApp()
	tt := ui.NewTester(a.view, 1200, 800)
	tt.Frame()
	if err := tt.Click("New Playlist"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	tt.Type("  周末  ")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if got := <-names; got != "1:周末" {
		t.Errorf("made %q, want listener 1's 周末", got)
	}
}

// Choosing 新建歌单… from a song's menu makes the playlist, then adds the
// song to it.
func TestCreatePlaylistForSong(t *testing.T) {
	a := editTestApp()
	tt := ui.NewTester(a.view, 1200, 800)
	tt.Frame()
	if err := tt.RightClick("宝船"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("Add to playlist", "New Playlist…"); err != nil {
		t.Fatalf("%v; the menu shows %q", err, tt.Menu())
	}
	tt.Frame()
	if !a.naming.open || len(a.naming.add) != 1 || a.naming.add[0].ID != "2" {
		t.Fatalf("the dialog is %+v, want it open to add song 2", a.naming)
	}
}

// Renaming a playlist from the sidebar's menu shows its new name at once,
// and asks Spotify to rename it.
func TestRenamePlaylist(t *testing.T) {
	testLanguage(t, "en")
	type rename struct{ id, name string }
	calls := make(chan rename, 1)
	renamePlaylist = func(id, name string) error { calls <- rename{id, name}; return nil }
	defer func() { renamePlaylist = spotify.RenamePlaylist }()

	a := editTestApp()
	a.route = route{page: pageHome}
	a.homeLoading = true
	tt := ui.NewTester(a.view, 1200, 800)
	tt.Frame()
	if err := tt.RightClick("睡前"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("Rename…"); err != nil {
		t.Fatalf("%v; the menu shows %q", err, tt.Menu())
	}
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("助眠")
	if err := tt.Click("Save"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if got := <-calls; got != (rename{pl11, "助眠"}) {
		t.Errorf("renamed %+v, want playlist 11 to 助眠", got)
	}
	if a.mine[2].Name != "助眠" {
		t.Errorf("the sidebar names it %q", a.mine[2].Name)
	}
	if _, ok := tt.Find("助眠"); !ok {
		t.Error("the new name does not show")
	}
}

// In the grid the sidebar's lists act as its rows do: a click opens one, the
// right button offers its menu, and a long name stays in its column.
func TestSidebarGrid(t *testing.T) {
	a := editTestApp()
	a.settings.MyPlaylistGrid = true
	a.route = route{page: pageHome}
	a.homeLoading = true
	long := "一个名字特别特别特别特别特别特别特别特别特别长的歌单"
	a.mine[1].Name = long
	tt := ui.NewTester(a.view, 1200, 800)
	tt.Frame()
	liked, _ := tt.Find(l10n.T("Liked Songs"))
	card, ok := tt.Find(long)
	if !ok || card.W != liked.W || card.X <= liked.X || card.X+card.W > sidebarWidth {
		t.Fatalf("the long name's card at %v, beside the liked songs' at %v", card, liked)
	}
	if err := tt.Click(long); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.route != (route{page: pagePlaylist, playlist: pl10}) {
		t.Errorf("the click opened %+v", a.route)
	}
	if err := tt.RightClick("睡前"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem(l10n.T("Rename…")); err != nil {
		t.Fatalf("%v; the menu shows %q", err, tt.Menu())
	}
	if a.naming.rename != pl11 {
		t.Errorf("renaming %q", a.naming.rename)
	}
}

// The liked songs can't be renamed: they offer no menu.
func TestNoRenamingLikedSongs(t *testing.T) {
	a := editTestApp()
	a.route = route{page: pageHome}
	a.homeLoading = true
	tt := ui.NewTester(a.view, 1200, 800)
	tt.Frame()
	tt.RightClick("Liked Songs")
	if err := tt.ChooseMenuItem("Rename…"); err == nil {
		t.Error("offered to rename the liked songs")
	}
}

// Deleting the playlist shown, once confirmed, takes it from the sidebar
// and goes back to the page before, with no way forward to it.
func TestDeletePlaylist(t *testing.T) {
	ids := make(chan string, 1)
	deletePlaylist = func(user, id string) error { ids <- id; return nil }
	defer func() { deletePlaylist = spotify.DeletePlaylist }()

	a := editTestApp()
	a.homeLoading = true
	a.route = route{page: pageCharts}
	a.open(route{page: pagePlaylist, playlist: pl10})
	tt := ui.NewTester(a.view, 1200, 800)
	tt.Frame()
	if err := tt.Click("More"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("Delete Playlist…"); err != nil {
		t.Fatalf("%v; the menu shows %q", err, tt.Menu())
	}
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	select {
	case <-ids:
		t.Fatal("deleted before it was confirmed")
	default:
	}
	if err := tt.Click("Delete"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if got := <-ids; got != pl10 {
		t.Errorf("deleted playlist %s, want 10", got)
	}
	if a.editable(pl10) != nil {
		t.Error("the sidebar still lists it")
	}
	if a.route.page != pageCharts || len(a.history) != 0 || len(a.forward) != 0 {
		t.Errorf("on %+v, history %v, forward %v; want the charts with nowhere to go", a.route, a.history, a.forward)
	}
}

// Cancelling the confirmation deletes nothing.
func TestCancelDeletingPlaylist(t *testing.T) {
	deletePlaylist = func(string, string) error { t.Error("deleted the playlist"); return nil }
	defer func() { deletePlaylist = spotify.DeletePlaylist }()

	a := editTestApp()
	a.route = route{page: pageHome}
	a.homeLoading = true
	tt := ui.NewTester(a.view, 1200, 800)
	tt.Frame()
	if err := tt.RightClick("睡前"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("Delete Playlist…"); err != nil {
		t.Fatalf("%v; the menu shows %q", err, tt.Menu())
	}
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	if err := tt.Click("Cancel"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	if a.editable(pl11) == nil {
		t.Error("the playlist left the sidebar")
	}
}

// With NM_FRAMES set, saves the listener's playlist with its sidebar, and
// the dialogs that name and delete playlists, to look at.
func TestPlaylistEditFrames(t *testing.T) {
	dir := os.Getenv("NM_FRAMES")
	if dir == "" {
		t.Skip()
	}
	a := editTestApp()
	tt := ui.NewTester(a.view, 1200, 800)
	save := func(name string) {
		tt.Advance(400 * time.Millisecond)
		tt.Frame()
		f, _ := os.Create(filepath.Join(dir, name+".png"))
		defer f.Close()
		png.Encode(f, tt.Image())
	}
	for _, dark := range []bool{false, true} {
		suffix := "-light"
		if dark {
			suffix = "-dark"
		}
		tt.SetDark(dark)
		save("playlist" + suffix)
		a.newPlaylist(nil)
		save("create" + suffix)
		a.naming.open = false
		a.startRename(a.editable(pl11))
		save("rename" + suffix)
		a.naming.open = false
		a.confirmDelete(a.editable(pl11))
		save("delete" + suffix)
		a.deleting.open = false
	}
}

// An album, or a playlist someone else made, is saved from its page and
// shows in the sidebar at once; saved, it is taken out again from its page
// or from the sidebar's menu.
func TestSaveAlbumAndPlaylist(t *testing.T) {
	type call struct {
		uri  string
		save bool
	}
	calls := make(chan call, 4)
	saveToLibrary = func(uri string, save bool) error { calls <- call{uri, save}; return nil }
	followPlaylist = func(user, uri string, follow bool) error { calls <- call{user + ":" + uri, follow}; return nil }
	defer func() { saveToLibrary, followPlaylist = spotify.Save, spotify.FollowPlaylist }()
	next := func() call {
		select {
		case c := <-calls:
			return c
		case <-time.After(2 * time.Second):
			t.Fatal("Spotify not asked")
			return call{}
		}
	}

	const album = "spotify:album:9"
	a := editTestApp()
	a.playlists[album] = &spotify.Playlist{ID: album, Name: "大小说家", Tracks: a.playlists[pl10].Tracks}
	a.route = route{page: pagePlaylist, playlist: album}
	tt := ui.NewTester(a.view, 1200, 800)
	tt.Frame()
	if err := tt.Click("Save"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if got := next(); got != (call{album, true}) || !a.isSaved(album) {
		t.Fatalf("saved %+v, in the sidebar %v", got, a.isSaved(album))
	}
	if err := tt.Click("Saved"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if got := next(); got != (call{album, false}) || a.isSaved(album) {
		t.Fatalf("unsaved %+v, in the sidebar %v", got, a.isSaved(album))
	}

	// The listener's own playlist offers no saving.
	a.route = route{page: pagePlaylist, playlist: pl10}
	tt.Frame()
	if _, ok := tt.Find("Save"); ok {
		t.Error("offered to save the listener's own playlist")
	}
	if err := tt.RightClick("飙升榜"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("Remove from Library"); err != nil {
		t.Fatalf("%v; the menu shows %q", err, tt.Menu())
	}
	tt.Frame()
	if got := next(); got != (call{"1:" + pl20, false}) || a.isSaved(pl20) {
		t.Fatalf("from the sidebar %+v, still listed %v", got, a.isSaved(pl20))
	}
}

// The same More menu copies share links on albums and on playlists we don't own.
func TestCollectionCopyLink(t *testing.T) {
	for _, language := range languageOptions {
		t.Run(language.tag, func(t *testing.T) {
			testLanguage(t, language.tag)
			old := copyText
			defer func() { copyText = old }()
			for _, kind := range []string{"playlist", "album"} {
				t.Run(kind, func(t *testing.T) {
					var copied string
					copyText = func(s string) error { copied = s; return nil }
					a := newTestApp()
					id := "spotify:" + kind + ":example"
					a.playlists[id] = &spotify.Playlist{ID: id, Name: "Collection"}
					a.open(route{page: pagePlaylist, playlist: id})
					view := ui.NewTester(a.view, 1200, 800)
					if language.tag == "ar" {
						view.SetDirection(ui.RightToLeft)
					}
					view.Frame()
					click(t, view, l10n.T("More"))
					path := []string{l10n.T("Copy link")}
					if kind == "album" {
						path = append([]string{l10n.T("Share")}, path...)
					}
					if err := view.ChooseMenuItem(path...); err != nil {
						t.Fatal(err)
					}
					if want := "https://open.spotify.com/" + kind + "/example"; copied != want {
						t.Errorf("copied %q, want %q", copied, want)
					}
				})
			}
		})
	}
}

// Counts arriving after paint must not shift the album column; the playlist menu can hide dates.
func TestPlaylistColumnsStayAligned(t *testing.T) {
	for _, language := range languageOptions {
		t.Run(language.tag, func(t *testing.T) {
			testLanguage(t, language.tag)
			a := newTestApp()
			a.settings.path = filepath.Join(t.TempDir(), "settings.json")
			id := "spotify:playlist:collab"
			a.playlists[id] = &spotify.Playlist{ID: id, Name: "Shared mix", Tracks: []spotify.Track{
				{ID: "one", Name: "First song", Album: spotify.Album{Name: "First record"}, AddedAt: "2026-10-10T12:00:00Z", AddedBy: &spotify.PlaylistContributor{Name: "Alex"}},
				{ID: "two", Name: "Second song", Album: spotify.Album{Name: "Second record"}},
			}}
			a.open(route{page: pagePlaylist, playlist: id})
			view := ui.NewTester(a.view, 1400, 900)
			if language.tag == "ar" {
				view.SetDirection(ui.RightToLeft)
			}
			view.Frame()
			if !view.HasText(l10n.T("Date added")) || !view.HasText(l10n.T("Added by")) {
				t.Fatal("localized contributor or date column missing")
			}
			before, ok := view.Find("First record")
			if !ok {
				t.Fatal("album column missing")
			}
			a.streamDetails = map[string]spotify.TrackRowInfo{"one": {Plays: 12345}}
			view.Frame()
			after, ok := view.Find("First record")
			other, otherOK := view.Find("Second record")
			start := func(r ui.Rect) float32 {
				if language.tag == "ar" {
					return r.X + r.W
				}
				return r.X
			}
			if !ok || !otherOK || max(start(after)-start(before), start(before)-start(after)) > 0.1 || max(start(after)-start(other), start(other)-start(after)) > 0.1 {
				t.Fatalf("album column shifted: before %v, after %v, next row %v", before, after, other)
			}
			click(t, view, l10n.T("More"))
			if err := view.ChooseMenuItem(l10n.T("Show date added")); err != nil {
				t.Fatal(err)
			}
			view.Frame()
			if !a.settings.HidePlaylistDates[id] || view.HasText(l10n.T("Date added")) || !view.HasText("Alex") {
				t.Fatal("date toggle should hide the date and keep the contributor")
			}
		})
	}
}

// Clicking the Duration header sorts the playlist and reverses the order on a second click.
func TestPlaylistDurationHeaderSorts(t *testing.T) {
	for _, language := range languageOptions {
		t.Run(language.tag, func(t *testing.T) {
			testLanguage(t, language.tag)
			a := newTestApp()
			id := "spotify:playlist:duration"
			a.playlists[id] = &spotify.Playlist{ID: id, Name: "Duration mix", Tracks: []spotify.Track{
				{ID: "long", Name: "Long track", Duration: 300000},
				{ID: "short", Name: "Short track", Duration: 60000},
			}}
			a.open(route{page: pagePlaylist, playlist: id})
			view := ui.NewTester(a.view, 1200, 850)
			if language.tag == "ar" {
				view.SetDirection(ui.RightToLeft)
			}
			view.Frame()
			for _, descending := range []bool{false, true} {
				click(t, view, l10n.T("Duration"))
				view.Frame()
				short, hasShort := view.Find("Short track")
				long, hasLong := view.Find("Long track")
				if !hasShort || !hasLong || a.plSort != sortLength || a.plDesc != descending || (short.Y > long.Y) != descending {
					t.Fatalf("duration order descending=%t: short %v, long %v", descending, short, long)
				}
			}
		})
	}
}

// All four library modes can be selected in the sidebar, including in RTL.
func TestSidebarLibraryViewChooser(t *testing.T) {
	for _, tag := range []string{"en", "ar"} {
		t.Run(tag, func(t *testing.T) {
			testLanguage(t, tag)
			a := editTestApp()
			view := ui.NewTester(a.view, 1200, 850)
			if tag == "ar" {
				view.SetDirection(ui.RightToLeft)
			}
			view.Frame()
			for _, layout := range libraryViews {
				click(t, view, l10n.T("Library layout"))
				click(t, view, l10n.T(layout.title))
				view.Frame()
				if a.libraryView() != layout.mode {
					t.Fatalf("selected %q, want %q", a.libraryView(), layout.mode)
				}
			}
		})
	}
}

// Library filtering and sort orders leave the original collection slices intact.
func TestSidebarLibrarySortAndFilter(t *testing.T) {
	a := newTestApp()
	z := spotify.Playlist{ID: "z", Name: "Zulu"}
	z.Creator.Nickname = "A creator"
	x := spotify.Playlist{ID: "a", Name: "Álpha"}
	x.Creator.Nickname = "Z creator"
	rows := []spotify.Playlist{z, x}
	a.playedFrom = []spotify.HomeItem{{List: &x}}
	a.libraryAdded = map[string]string{"z": "2026-10-12", "a": "2026-10-11"}
	for _, item := range []struct{ mode, want string }{{"", "a"}, {"added", "z"}, {"name", "a"}, {"creator", "z"}} {
		a.settings.SidebarLibrarySort = item.mode
		if got := a.sidebarPlaylists(rows); len(got) != 2 || got[0].ID != item.want {
			t.Fatalf("sort %q: got %v, want %q first", item.mode, got, item.want)
		}
	}
	a.libraryFilter = "alpha"
	if got := a.sidebarPlaylists(rows); len(got) != 1 || got[0].ID != "a" || rows[0].ID != "z" {
		t.Fatalf("filter changed source or returned the wrong rows: %v", got)
	}
}
