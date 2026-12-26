package app

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/player"
	"vinyl/internal/spotify"
)

func smartFixtureTrack(id, artist, album string) spotify.Track {
	tr := spotify.Track{ID: id, Name: "Fixture " + id, Duration: 180000}
	if artist != "" {
		tr.Artists = []spotify.Artist{{ID: artist, Name: "Fixture artist " + artist}}
	}
	if album != "" {
		tr.Album.ID = "spotify:album:" + album
	}
	return tr
}

func smartFixtureApp(t *testing.T) *app {
	t.Helper()
	a := portraitTestApp(false)
	a.pl.Cue([]spotify.Track{smartFixtureTrack("seed", "artist", "original")})
	a.pl.SetLyrics(nil)
	a.pl.Seek(13 * time.Second)
	a.playlists["spotify:playlist:fixture"] = &spotify.Playlist{ID: "spotify:playlist:fixture", Tracks: []spotify.Track{
		smartFixtureTrack("seed", "artist", "original"),
		smartFixtureTrack("candidate", "artist", "different"),
		smartFixtureTrack("unrelated", "other", "other"),
	}}
	return a
}

func smartIDs(tracks []spotify.Track) []string {
	var ids []string
	for _, track := range tracks {
		ids = append(ids, track.ID)
	}
	return ids
}

func TestSmartShuffleLocalCatalogRankingDedupAndScope(t *testing.T) {
	a := newTestApp()
	seed := smartFixtureTrack("seed", "spotify:artist:artist", "one")
	next := smartFixtureTrack("next", "context", "two")
	next.LinkedFrom = "old-next"
	a.pl.Cue([]spotify.Track{seed, next})
	alias := smartFixtureTrack("a1", "artist", "")
	alias.LinkedFrom = "alias"
	alias.UID, alias.AddedAt, alias.AddedBy = "source-entry", "2026", &spotify.PlaylistContributor{Username: "not copied"}
	relinked := smartFixtureTrack("different", "artist", "")
	relinked.LinkedFrom = "old-next"
	blocked := smartFixtureTrack("blocked", "artist", "one")
	blocked.Unplayable = true
	episode := smartFixtureTrack("episode", "artist", "one")
	episode.Episode = true
	otherNamed := smartFixtureTrack("other-named", "unrelated", "")
	otherNamed.Artists[0].Name = seed.Artists[0].Name // known distinct artist
	missing := smartFixtureTrack("missing", "artist", "")
	missing.Duration = 0
	a.artists["spotify:artist:artist"] = &spotify.ArtistPage{TopTracks: []spotify.Track{
		smartFixtureTrack("same-album", "", "one"), alias, smartFixtureTrack("alias", "artist", ""),
		otherNamed, missing, relinked,
	}}
	a.daily = []spotify.Track{smartFixtureTrack("same-artist", "artist", "different"), blocked, episode, smartFixtureTrack("next", "artist", "one")}
	a.playlists["spotify:playlist:loaded"] = &spotify.Playlist{Tracks: []spotify.Track{
		smartFixtureTrack("context-album", "", "two"), smartFixtureTrack("context-artist", "context", ""),
		smartFixtureTrack("unrelated", "no", "unrelated"), smartFixtureTrack("same-artist", "artist", "different"),
	}}
	// Neither stale search results, histories, nor cached private-provider
	// RelatedTracks responses are a suggestion source.
	a.results = []spotify.Track{smartFixtureTrack("search-only", "artist", "one")}
	a.played = []spotify.Track{smartFixtureTrack("played-only", "artist", "one")}
	a.tracks = map[string]*spotify.TrackPage{"seed": {Recommended: []spotify.Track{smartFixtureTrack("private-related", "artist", "one")}}}
	got := a.localSmartShuffleCandidates()
	want := []string{"same-album", "a1", "same-artist", "context-album", "context-artist"}
	if !slices.Equal(smartIDs(got), want) {
		t.Fatalf("wrong local candidates: %v, want %v", smartIDs(got), want)
	}
	if got[1].UID != "" || got[1].AddedBy != nil || got[1].AddedAt != "" {
		t.Fatal("local suggestion copied a playlist occurrence/contributor")
	}
	if !slices.Equal(smartIDs(a.pl.Queue()), []string{"seed", "next"}) || alias.UID == "" {
		t.Fatal("ranking mutated the current queue or source")
	}
}

func TestSmartShuffleArtistNameOnlyWhenIDMissing(t *testing.T) {
	set := newSmartArtistSet()
	set.add(spotify.Track{Artists: []spotify.Artist{{ID: "spotify:artist:id", Name: "  Identity "}, {Name: "No ID"}}})
	cases := []struct {
		artist spotify.Artist
		want   bool
	}{
		{spotify.Artist{ID: "id", Name: "Different"}, true},
		{spotify.Artist{Name: "IDENTITY"}, true},
		{spotify.Artist{ID: "other", Name: "Identity"}, false},
		{spotify.Artist{ID: "other", Name: "no id"}, true},
		{spotify.Artist{}, false},
	}
	for _, tc := range cases {
		if got := set.artist(&spotify.Track{Artists: []spotify.Artist{tc.artist}}); got != tc.want {
			t.Fatalf("artist %v got %v, want %v", tc.artist, got, tc.want)
		}
	}
}

func TestSmartShuffleCapAndMissingCatalogFeedback(t *testing.T) {
	a := newTestApp()
	a.pl.Cue([]spotify.Track{smartFixtureTrack("seed", "artist", "")})
	a.smartShuffle()
	if a.toast != l10n.T(smartNoMatches) || a.pl.SmartShuffleActive() || a.pl.Shuffle() || len(a.pl.Queue()) != 1 {
		t.Fatal("empty catalog silently changed ordinary shuffle or queue")
	}
	for i := range 12 {
		a.daily = append(a.daily, smartFixtureTrack(fmt.Sprintf("song-%02d", i), "artist", ""))
	}
	a.smartShuffle()
	if a.toast != l10n.T(smartAdded) || !a.pl.SmartShuffleActive() || len(a.pl.Queue()) != 6 {
		t.Fatal("local candidates did not start or exceeded cap")
	}
	for i := 1; i < len(a.pl.Queue()); i++ {
		if a.pl.QueueSourceAt(i) != player.QueueSourceSmartShuffle {
			t.Fatal("unmarked recommendation")
		}
	}
	a.smartShuffle()
	if a.toast != l10n.T(smartStopped) || a.pl.SmartShuffleActive() || len(a.pl.Queue()) != 1 || a.pl.Shuffle() {
		t.Fatal("turning off recommendations failed to restore queue")
	}
}

func TestSmartShuffleDockButtonRunsCurrentTrack(t *testing.T) {
	testLanguage(t, "en")
	a := smartFixtureApp(t)
	a.nowPlaying = false
	a.route = route{page: pageHome}
	a.homeSections = matrixProofShelves(a, false)
	v := ui.NewTester(a.view, 1440, 880)
	v.SetPreferences(ui.Preferences{ReduceMotion: true})
	v.Frame()
	label := l10n.T("Smart Shuffle")
	if button, ok := v.AccessByRole(ui.RoleToggleButton, label); !ok || button.Disabled || button.Checked {
		t.Fatal("dock action unavailable or prechecked")
	}
	click(t, v, label)
	v.Frame()
	if button, ok := v.AccessByRole(ui.RoleToggleButton, label); !ok || !button.Checked ||
		!slices.Equal(smartIDs(a.pl.Queue()), []string{"seed", "candidate"}) ||
		a.pl.Current().ID != "seed" || a.pl.Position() != 13*time.Second {
		t.Fatal("dock did not insert the actual local suggestion in place")
	}
	click(t, v, label)
	v.Frame()
	if button, ok := v.AccessByRole(ui.RoleToggleButton, label); !ok || button.Checked ||
		len(a.pl.Queue()) != 1 || a.pl.Shuffle() {
		t.Fatal("dock second click did not remove the suggestion")
	}
}

func TestSmartShuffleQueueActionWorksOnSingleTrack(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			a := smartFixtureApp(t)
			a.npPane = paneQueue
			v := ui.NewTester(a.queuePane, 340, 600)
			if lang == "ar" {
				v.SetDirection(ui.RightToLeft)
			}
			v.Frame()
			label := l10n.T("Smart Shuffle")
			if button, ok := v.AccessByRole(ui.RoleToggleButton, label); !ok || button.Disabled || button.Checked {
				t.Fatal("single-track queue has no usable Smart Shuffle action")
			}
			click(t, v, label)
			v.Frame()
			if button, ok := v.AccessByRole(ui.RoleToggleButton, label); !ok || !button.Checked ||
				len(a.pl.Queue()) != 2 || !v.HasText(l10n.T("Smart Shuffle suggestions")) ||
				a.toast != l10n.T(smartAdded) {
				t.Fatal("Smart Shuffle did not update queue, provenance, toggle or feedback")
			}
			click(t, v, label)
			v.Frame()
			if button, ok := v.AccessByRole(ui.RoleToggleButton, label); !ok || button.Checked ||
				len(a.pl.Queue()) != 1 || a.pl.Shuffle() {
				t.Fatal("second click fetched more suggestions or failed to turn off")
			}
		})
	}
}

func TestSmartShuffleKeyboardAndTransportMenu(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			a := smartFixtureApp(t)
			// A focused Smart Shuffle button must own Space over the app's
			// ordinary global playback shortcut, as it does in a.view.
			globalSpace := 0
			v := ui.NewTester(func(c *ui.Context) {
				root := ui.Column(c).Fill()
				if !a.smartShuffleOwnsSpace(c) {
					root.OnShortcut(0, ui.KeySpace, func() { globalSpace++ })
				}
				root.Children(func() {
					a.smartShuffleButton(c.Key("test"), white, a.pal.accent, 26, true)
					a.transport(c.Key("transport"), white, white, a.pal.accent, 28)
				})
			}, 440, 150)
			if lang == "ar" {
				v.SetDirection(ui.RightToLeft)
			}
			v.Frame()
			label := l10n.T("Smart Shuffle")
			for range 12 {
				if v.Focused(label) {
					break
				}
				v.Key(0, ui.KeyTab)
				v.Frame()
			}
			if !v.Focused(label) {
				t.Fatal("Smart Shuffle keyboard focus unavailable")
			}
			v.Key(0, ui.KeySpace)
			v.Frame()
			if globalSpace != 0 || !a.pl.SmartShuffleActive() {
				t.Fatal("Space toggled playback or did not activate focused Smart Shuffle")
			}
			v.Key(0, ui.KeyEnter)
			v.Frame()
			if a.pl.SmartShuffleActive() {
				t.Fatal("Enter did not deactivate focused control")
			}
			// Preserve ordinary shuffle when coming to Smart Shuffle via
			// the normal transport's context menu.
			a.pl.ToggleShuffle()
			v.Frame()
			if err := v.RightClick(l10n.T("Shuffle")); err != nil {
				t.Fatal(err)
			}
			if err := v.ChooseMenuItem(label); err != nil {
				t.Fatal(err)
			}
			v.Frame()
			if !a.pl.SmartShuffleActive() || !a.pl.Shuffle() {
				t.Fatal("transport menu did not activate Smart Shuffle")
			}
			a.toggleTransportShuffle()
			v.Frame()
			if a.pl.SmartShuffleActive() || !a.pl.Shuffle() || len(a.pl.Queue()) != 1 {
				t.Fatal("transport off lost prior ordinary shuffle")
			}
		})
	}
}

func TestSmartShuffleProviderQueueFeedbackAndLocalDistinction(t *testing.T) {
	for _, mode := range []string{"self-owned-by-spotify", "other-device", "self-local"} {
		t.Run(mode, func(t *testing.T) {
			testLanguage(t, "en")
			a := smartFixtureApp(t)
			a.npPane = paneQueue
			a.connect = &connectState{client: &spotify.Connect{ID: "self"}}
			a.connect.cluster.Active = "self"
			switch mode {
			case "self-owned-by-spotify":
				a.connect.ref = &spotify.ConnectRef{}
			case "other-device":
				a.connect.cluster.Active = "other"
			}
			calls := 0
			a.pl.Control = func(action string, arg any) bool { calls++; return true }
			v := ui.NewTester(a.queuePane, 340, 600)
			v.Frame()
			label := l10n.T("Smart Shuffle")
			if button, ok := v.AccessByRole(ui.RoleToggleButton, label); !ok || button.Disabled || button.Checked {
				t.Fatal("action cannot explain availability or falsely checked")
			}
			click(t, v, label)
			v.Frame()
			if mode == "self-local" {
				if !a.pl.SmartShuffleActive() || len(a.pl.Queue()) != 2 || a.toast != l10n.T(smartAdded) {
					t.Fatal("a genuinely local queue was wrongly treated as provider-owned")
				}
			} else if a.pl.SmartShuffleActive() || a.pl.Shuffle() || len(a.pl.Queue()) != 1 ||
				a.toast != l10n.T(smartConnectTip) || a.smartShuffleTip() != l10n.T(smartConnectTip) {
				t.Fatal("provider-controlled queue changed or lacked an explicit reason")
			}
			if calls != 0 {
				t.Fatal("Smart Shuffle attempted an unsupported provider transport command")
			}
		})
	}
}

func TestSmartShuffleDoesNotModifyAReplacedOrSpotifyOwnedQueue(t *testing.T) {
	a := smartFixtureApp(t)
	a.smartShuffle()
	if !a.pl.SmartShuffleActive() {
		t.Fatal("fixture did not activate")
	}
	a.pl.Cue([]spotify.Track{smartFixtureTrack("new-seed", "new-artist", "")})
	if a.pl.SmartShuffleActive() || len(a.pl.Queue()) != 1 {
		t.Fatal("generated entries leaked into replaced queue")
	}
	a.smartShuffle()
	if a.pl.SmartShuffleActive() || len(a.pl.Queue()) != 1 || a.toast != l10n.T(smartNoMatches) {
		t.Fatal("new unrelated queue got stale candidates")
	}
	a.profile = nil
	a.smartShuffle()
	if a.toast != l10n.T(smartNoTrackTip) || a.pl.SmartShuffleActive() {
		t.Fatal("signed-out queue reused prior account's loaded catalog")
	}
}

func TestSmartShufflePrioritizesTheOpenedCollection(t *testing.T) {
	a := newTestApp()
	a.pl.Cue([]spotify.Track{smartFixtureTrack("seed", "artist", "")})
	a.playlists["spotify:album:aaa-large"] = &spotify.Playlist{Tracks: make([]spotify.Track, localSmartScanLimit)}
	key := "spotify:playlist:zzz-open"
	a.playlists[key] = &spotify.Playlist{Tracks: []spotify.Track{smartFixtureTrack("matching", "artist", "different")}}
	a.route = route{page: pagePlaylist, playlist: key}
	if got := smartIDs(a.localSmartShuffleCandidates()); !slices.Equal(got, []string{"matching"}) {
		t.Fatalf("scan bound crowded out the deliberately opened collection: %v", got)
	}
}

func TestSmartShuffleRadioDoesNotAlterQueue(t *testing.T) {
	a := smartFixtureApp(t)
	a.pl.AttachRadio("fixture", func(got func([]spotify.Track)) {})
	a.smartShuffle()
	if a.toast != l10n.T(smartRadioTip) || a.pl.Radio() != "fixture" || a.pl.SmartShuffleActive() || len(a.pl.Queue()) != 1 {
		t.Fatal("radio queue changed or no reason given")
	}
}
