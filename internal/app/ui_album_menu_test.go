package app

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/player"
	"vinyl/internal/spotify"
)

func albumMenuFixture() (*app, *spotify.Playlist) {
	a := newTestApp()
	a.settings = defaultSettings()
	pl := &spotify.Playlist{ID: "spotify:album:fixture", Name: "Test record", Artists: []spotify.Artist{{ID: "recordArtist", Name: "Record artist"}}, Tracks: []spotify.Track{
		{ID: "zz", Name: "First on disc", Duration: 9000, Artists: []spotify.Artist{{ID: "guest", Name: "Guest artist"}}},
		{ID: "bb", Name: "Second on disc", Duration: 7000},
		{ID: "locked", Name: "Unavailable here", Unplayable: true},
		{ID: "", Name: "Unknown recording"},
		{ID: "aa", Name: "Third on disc", Duration: 8000},
	}}
	a.playlists[pl.ID] = pl
	a.mine = []spotify.Playlist{{ID: "spotify:playlist:mine", Name: "Destination"}}
	a.route = route{page: pagePlaylist, playlist: pl.ID}
	a.pl.Cue([]spotify.Track{{ID: "active", Name: "Now playing", Duration: 200000}, {ID: "existing", Name: "Already queued", Duration: 180000}})
	a.pl.Seek(8 * time.Second)
	return a, pl
}

func chooseAlbumItem(t *testing.T, view *ui.Tester, path ...string) {
	t.Helper()
	view.Frame()
	click(t, view, l10n.T("More"))
	if err := view.ChooseMenuItem(path...); err != nil {
		t.Fatalf("%v; menu %q", err, view.Menu())
	}
}

func albumMenuWait[T any](t *testing.T, ch <-chan T) T {
	t.Helper()
	select {
	case got := <-ch:
		return got
	case <-time.After(3 * time.Second):
		t.Fatal("menu action wasn't invoked")
	}
	var zero T
	return zero
}

// The album ellipsis mutates only the chosen destination and queues the record
// in canonical order, not the filtered rows or the currently playing context.
func TestAlbumHeaderMenuActions(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			a, album := albumMenuFixture()
			a.plFilter = "Third on disc"
			a.filterOpen = true
			view := ui.NewTester(a.view, 1200, 820)
			if lang == "ar" {
				view.SetDirection(ui.RightToLeft)
			}
			type savedCall struct {
				uri  string
				keep bool
			}
			saved := make(chan savedCall, 3)
			oldSave := saveToLibrary
			saveToLibrary = func(uri string, keep bool) error { saved <- savedCall{uri, keep}; return nil }
			defer func() { saveToLibrary = oldSave }()
			chooseAlbumItem(t, view, l10n.T("Save to Library"))
			if got := albumMenuWait(t, saved); got != (savedCall{album.ID, true}) || !a.isSaved(album.ID) {
				t.Fatalf("save: %+v", got)
			}
			chooseAlbumItem(t, view, l10n.T("Remove from Library"))
			if got := albumMenuWait(t, saved); got != (savedCall{album.ID, false}) || a.isSaved(album.ID) {
				t.Fatalf("unsave: %+v", got)
			}
			before := a.pl.Position()
			chooseAlbumItem(t, view, l10n.T("Add to queue"))
			want := []string{"active", "existing", "zz", "bb", "aa"}
			if got := smartIDs(a.pl.Queue()); !slices.Equal(got, want) || a.pl.Current().ID != "active" || a.pl.Position() != before || a.pl.QueueSourceAt(2) != player.QueueSourceManual {
				t.Fatalf("queue %v; current/position %s/%v", got, a.pl.Current().ID, a.pl.Position())
			}
			chooseAlbumItem(t, view, l10n.T("Add to queue"))
			if !slices.Equal(smartIDs(a.pl.Queue()), want) || !view.HasText(l10n.T("These songs are already in the queue")) {
				t.Fatalf("repeat misreported/duplicated: %q, %v", a.toast, a.pl.Queue())
			}
			type playlistCall struct {
				to  string
				ids []string
			}
			added := make(chan playlistCall, 1)
			oldAdd := addToPlaylist
			addToPlaylist = func(to string, ids ...string) error { added <- playlistCall{to, ids}; return nil }
			defer func() { addToPlaylist = oldAdd }()
			chooseAlbumItem(t, view, l10n.T("Add to playlist"), "Destination")
			if got := albumMenuWait(t, added); got.to != "spotify:playlist:mine" || !slices.Equal(got.ids, []string{"zz", "bb", "locked", "aa"}) {
				t.Fatalf("playlist addition %v", got)
			}
			radioID := "spotify:playlist:station"
			a.playlists[radioID] = &spotify.Playlist{ID: radioID, Name: "Fixture radio"}
			oldRadio := lookupAlbumRadio
			defer func() { lookupAlbumRadio = oldRadio }()
			var request string
			lookupAlbumRadio = func(a *app, seed string, got func(string, error)) { request = seed; got(radioID, nil) }
			chooseAlbumItem(t, view, l10n.T("Go to artist radio"))
			view.Frame()
			if request != "spotify:artist:recordArtist" || a.route.playlist != radioID || !slices.Equal(smartIDs(a.pl.Queue()), want) || a.pl.Position() != before {
				t.Fatalf("station %s => %+v; playback %v", request, a.route, a.pl.Queue())
			}
		})
	}
}

// A slow or failed station lookup cannot take the listener back to the
// album or start playback, and a clipboard write error is not a success.
func TestAlbumHeaderMenuFailure(t *testing.T) {
	testLanguage(t, "en")
	a, pl := albumMenuFixture()
	view := ui.NewTester(a.view, 1200, 820)
	old := copyText
	copyText = func(string) error { return errors.New("unavailable") }
	defer func() { copyText = old }()
	chooseAlbumItem(t, view, "Share", "Copy link")
	if !view.HasText(l10n.T("Could not copy link")) {
		t.Fatal("clipboard failure was not surfaced")
	}
	oldRadio := lookupAlbumRadio
	defer func() { lookupAlbumRadio = oldRadio }()
	var ready func(string, error)
	lookupAlbumRadio = func(a *app, seed string, got func(string, error)) { ready = got }
	chooseAlbumItem(t, view, "Go to artist radio")
	ready("", errors.New("not available"))
	if a.toast != l10n.T("Could not open artist radio") || a.route.playlist != pl.ID {
		t.Fatal("failed station lookup navigated away or error was hidden")
	}
	chooseAlbumItem(t, view, "Go to artist radio")
	a.route = route{page: pageHome}
	ready("spotify:playlist:late", nil)
	if a.next != nil || a.route.page != pageHome {
		t.Fatal("late station result hijacked navigation")
	}
}

// Provider-owned albums enqueue sequentially with one bounded worker job;
// a refusal stops the batch and never rewrites the observed queue locally.
func TestAlbumHeaderConnectAppend(t *testing.T) {
	testLanguage(t, "en")
	a, pl := albumMenuFixture()
	for i := 0; i < 36; i++ {
		pl.Tracks = append(pl.Tracks, spotify.Track{ID: "reprise", Name: "Repeated occurrence", Duration: 30000})
	}
	state := &connectState{client: &spotify.Connect{ID: "local"}, observer: true, receiver: true, ref: &spotify.ConnectRef{}, jobs: make(chan func() error, 1), done: make(chan struct{})}
	state.cluster.Active = "remote"
	a.connect = state
	old := connectCommand
	defer func() { connectCommand = old }()
	var sent []string
	var failAfter int
	connectCommand = func(c *spotify.Connect, target, action string, body map[string]any) error {
		if target != "remote" || action != "add_to_queue" {
			t.Fatalf("unexpected replacement/target %s, %s", action, target)
		}
		track := body["track"].(map[string]any)
		sent = append(sent, track["uri"].(string))
		if failAfter > 0 && len(sent) >= failAfter {
			return errors.New("rejected")
		}
		return nil
	}
	view := ui.NewTester(func(c *ui.Context) { a.playlistActions(c, pl, nil) }, 900, 130)
	chooseAlbumItem(t, view, "Add to queue")
	job := albumMenuWait(t, state.jobs)
	if err := job(); err != nil || len(sent) != 39 || !slices.Equal(sent[:3], []string{"spotify:track:zz", "spotify:track:bb", "spotify:track:aa"}) || sent[38] != "spotify:track:reprise" {
		t.Fatalf("sent %v; err %v", sent, err)
	}
	failAfter = 2
	sent = nil
	chooseAlbumItem(t, view, "Add to queue")
	if err := albumMenuWait(t, state.jobs)(); err == nil || len(sent) != 2 {
		t.Fatalf("continued after refusal: %v, %v", sent, err)
	}
	state.receiver = false
	chooseAlbumItem(t, view, "Add to queue")
	if len(state.jobs) != 0 || a.toast != l10n.T("Connect is reconnecting. Please wait.") || !slices.Equal(smartIDs(a.pl.Queue()), []string{"active", "existing"}) {
		t.Fatalf("reconnecting provider queue changed: %v", a.pl.Queue())
	}
}

// A shared playlist's header can save the list, append songs, copy it
// into an owned list or local folder, and open the credited owner's profile.
func TestPlaylistHeaderExtraActions(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			a, record := albumMenuFixture()
			const id = "spotify:playlist:sharedFixture"
			const person = "actual-owner"
			pl := &spotify.Playlist{ID: id, Name: "Fixture mix", Owner: person, Tracks: record.Tracks}
			a.playlists[id] = pl
			a.users = map[string]*spotify.UserPage{person: {ID: person, Name: "Fixture owner"}}
			a.route = route{page: pagePlaylist, playlist: id}
			a.plFilter = "Third on disc"
			a.filterOpen = true
			paths := fakePlaylistFolderPaths(t)
			path := paths(a.profile.UserID)
			const folder = "Fixture folder"
			if _, err := changePlaylistFolderStore(path, func(s *playlistFolderStore) error { return s.makeFolder(folder) }); err != nil {
				t.Fatal(err)
			}
			v := ui.NewTester(a.view, 1200, 820)
			if lang == "ar" {
				v.SetDirection(ui.RightToLeft)
			}
			type followCall struct {
				user, uri string
				keep      bool
			}
			follows := make(chan followCall, 2)
			oldFollow := followPlaylist
			defer func() { followPlaylist = oldFollow }()
			followPlaylist = func(user, uri string, keep bool) error { follows <- followCall{user, uri, keep}; return nil }
			chooseAlbumItem(t, v, l10n.T("Save to Library"))
			if got := albumMenuWait(t, follows); got != (followCall{a.profile.UserID, id, true}) || !a.isSaved(id) {
				t.Fatalf("save: %+v", got)
			}
			chooseAlbumItem(t, v, l10n.T("Remove from Library"))
			if got := albumMenuWait(t, follows); got != (followCall{a.profile.UserID, id, false}) || a.isSaved(id) {
				t.Fatalf("unsave: %+v", got)
			}
			chooseAlbumItem(t, v, l10n.T("Add to queue"))
			if !slices.Equal(smartIDs(a.pl.Queue()), []string{"active", "existing", "zz", "bb", "aa"}) || a.pl.Current().ID != "active" {
				t.Fatalf("queue changed out of order: %v", a.pl.Queue())
			}
			type destination struct {
				uri    string
				tracks []string
			}
			adds := make(chan destination, 1)
			oldAdd := addToPlaylist
			defer func() { addToPlaylist = oldAdd }()
			addToPlaylist = func(uri string, ids ...string) error { adds <- destination{uri, ids}; return nil }
			chooseAlbumItem(t, v, l10n.T("Add to playlist"), "Destination")
			if got := albumMenuWait(t, adds); got.uri != a.mine[0].ID || !slices.Equal(got.tracks, []string{"zz", "bb", "locked", "aa"}) {
				t.Fatalf("added to wrong destination: %+v", got)
			}
			chooseAlbumItem(t, v, l10n.T("Add to folder"), folder)
			store, err := readPlaylistFolderStore(path)
			if err != nil || len(store.Folders) != 1 || !folderHasMember(&store.Folders[0], id) || a.isSaved(id) {
				t.Fatalf("local folder not saved independently: %+v, %v", store, err)
			}
			chooseAlbumItem(t, v, l10n.T("Go to playlist creator"))
			if a.route != (route{page: pageUser, user: person}) || a.pl.Current().ID != "active" {
				t.Fatalf("creator navigation changed playback or went to %+v", a.route)
			}
		})
	}
}

// An owned collection can be copied to another list, never to itself or
// stripped of all tracks; its existing Rename command remains operable.
func TestOwnedPlaylistHeaderNeverRemovesAll(t *testing.T) {
	testLanguage(t, "en")
	fakePlaylistFolderPaths(t)
	a := editTestApp()
	v := ui.NewTester(a.view, 1200, 820)
	v.Frame()
	click(t, v, "More")
	for _, path := range [][]string{{"Remove from playlist"}, {"Remove from Library"}, {"Save to Library"}, {"Add to playlist", a.mine[1].Name}} {
		if err := v.ChooseMenuItem(path...); err == nil {
			t.Fatalf("unsafe menu operation %v", path)
		}
	}
	if err := v.ChooseMenuItem("Rename…"); err != nil || !a.naming.open || a.naming.rename != pl10 {
		t.Fatalf("owner control missing: %+v, %v", a.naming, err)
	}
	a.naming = nameDialog{}
	a.playlists[pl10].Owner = a.profile.UserID
	a.mine = nil // cached owner metadata arrived before the listener's library
	v.Frame()
	click(t, v, "More")
	if err := v.ChooseMenuItem("Save to Library"); err == nil {
		t.Fatal("offered to follow the listener's own playlist before library load")
	}
}
