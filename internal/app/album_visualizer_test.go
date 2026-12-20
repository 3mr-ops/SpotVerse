package app

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

const (
	albumFixtureA = "spotify:album:123456789012345678901A"
	albumFixtureB = "spotify:album:123456789012345678901B"
)

func TestAlbumVisualizerStoresOnlyVerifiedAlbumChoices(t *testing.T) {
	path := filepath.Join(t.TempDir(), "visualizer", "fixture.json")
	if _, err := updateAlbumVisualizer(path, "spotify:show:123456789012345678901A", prismMode); !errors.Is(err, errAlbumVisualizerInvalid) {
		t.Fatal(err)
	}
	if _, err := updateAlbumVisualizer(path, albumFixtureA, artworkGlowMode); !errors.Is(err, errAlbumVisualizerInvalid) {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("invalid choice touched disk")
	}
	if _, err := updateAlbumVisualizer(path, albumFixtureA, "album"); err != nil {
		t.Fatal(err)
	}
	if _, err := updateAlbumVisualizer(path, albumFixtureB, prismMode); err != nil {
		t.Fatal(err)
	}
	modes, err := readAlbumVisualizers(path)
	if err != nil || modes[albumFixtureA] != "album" || modes[albumFixtureB] != prismMode {
		t.Fatal(modes, err)
	}
	if _, err := updateAlbumVisualizer(path, albumFixtureA, ""); err != nil {
		t.Fatal(err)
	}
	modes, err = readAlbumVisualizers(path)
	if err != nil || len(modes) != 1 || modes[albumFixtureB] != prismMode {
		t.Fatal(modes, err)
	}
	broken := []byte(`{"version":99,"modes":{}}`)
	if err := os.WriteFile(path, broken, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := updateAlbumVisualizer(path, albumFixtureA, "album"); !errors.Is(err, errAlbumVisualizerInvalid) {
		t.Fatal(err)
	}
	after, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(broken, after) {
		t.Fatal("unsupported store overwritten")
	}
	// A known-version file that names a discontinued visualizer should
	// preserve that preference without blocking changes on other albums.
	future := []byte(`{"version":1,"modes":{"spotify:album:123456789012345678901A":"future-mode"}}`)
	if err := os.WriteFile(path, future, 0600); err != nil {
		t.Fatal(err)
	}
	next, err := updateAlbumVisualizer(path, albumFixtureB, prismMode)
	if err != nil || next[albumFixtureA] != "future-mode" || next[albumFixtureB] != prismMode {
		t.Fatal(next, err)
	}
	// Storage is bounded, but users with a full store can still update/remove.
	full := filepath.Join(t.TempDir(), "full.json")
	var b bytes.Buffer
	b.WriteString(`{"version":1,"modes":{`)
	for i := range maxAlbumVisualizers {
		if i > 0 {
			b.WriteByte(',')
		}
		fmt.Fprintf(&b, `"spotify:album:%022d":"album"`, i)
	}
	b.WriteString("}}")
	if err := os.WriteFile(full, b.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := updateAlbumVisualizer(full, albumFixtureA, "album"); !errors.Is(err, errAlbumVisualizerFull) {
		t.Fatal(err)
	}
	if _, err := updateAlbumVisualizer(full, "spotify:album:0000000000000000000000", prismMode); err != nil {
		t.Fatal(err)
	}
}

func TestAlbumVisualizerGalleryUsesCurrentAccountAndAlbum(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			root := t.TempDir()
			paths := 0
			path := func(account string) string { return filepath.Join(root, account+".json") }
			real := albumVisualizerPath
			albumVisualizerPath = func(id string) (string, error) { paths++; return path(id), nil }
			t.Cleanup(func() { albumVisualizerPath = real })
			const first, second = "listener-A", "listener-B"
			a := portraitTestApp(lang == "ar")
			a.profile = &spotify.Profile{UserID: first}
			a.settings.Fog = false
			a.settings.LyricsTheme = "dark"
			a.settings.LyricsLanguage = "off"
			a.settings.GlassIntensity = 0
			a.settings.LyricsVisualizer = "cassette"
			track := *a.pl.Current()
			art := a.art.original
			track.Album.ID = albumFixtureA
			track.Album.Name = "Same title"
			a.pl.Cue([]spotify.Track{track})
			// Keep the full playback model but render only the production picker
			// in this fixture; avoid repeatedly rasterizing live lyrics/cover art
			// while checking multiple album and account switches.
			view := ui.NewTester(func(c *ui.Context) {
				a.refreshAlbumVisualizer()
				ui.Row(c).Height(44).FillWidth().Center().Children(func() { a.visualizerSelector(c) })
			}, 470, 560)
			if lang == "ar" {
				view.SetDirection(ui.RightToLeft)
			}
			view.SetPreferences(ui.Preferences{ReduceMotion: true})
			view.Frame()
			view.Advance(210 * time.Millisecond)
			view.Move(235, 20)
			view.Frame()
			open := func() { t.Helper(); click(t, view, l10n.T("Visualizer")); view.Advance(210 * time.Millisecond) }
			open()
			if _, err := os.Stat(path(first)); !errors.Is(err, os.ErrNotExist) || paths != 1 {
				t.Fatal("reading created data or reopened the store", err, paths)
			}
			click(t, view, l10n.T("Use for this album"))
			if a.settings.LyricsVisualizer != "cassette" || a.lyricsVisualizerMode() != "cassette" {
				t.Fatal("scope unexpectedly changed the visualizer")
			}
			if view.HasText(l10n.T("This album")) == false {
				t.Fatal("missing album scope label")
			}
			saveTestFrame(t, view, "album-visualizers-scope-"+lang+".png")
			click(t, view, l10n.T("Pixel Deck"))
			view.Advance(210 * time.Millisecond)
			if a.settings.LyricsVisualizer != "cassette" || !a.etchedDeckActive(950, 630) || a.etchedDeckActive(700, 630) || a.pl.Playing() {
				t.Fatal("album A didn't select only its Pixel Deck or broke paused compact handling")
			}
			file, err := readAlbumVisualizers(path(first))
			if err != nil || file[albumFixtureA] != etchedDeckMode || len(file) != 1 {
				t.Fatal(file, err)
			}
			// Same title, different actual ID; this song doesn't inherit the style.
			other := track
			other.ID = "distinct-track-same-album-title"
			other.Album.ID = albumFixtureB
			a.pl.Cue([]spotify.Track{other})
			a.art.original = art
			a.pl.Hold(16 * time.Second)
			view.Frame()
			if a.lyricsVisualizerMode() != "cassette" || a.etchedDeckActive(950, 630) || !a.pl.Playing() {
				t.Fatal("album A leaked to B while playing")
			}
			open()
			click(t, view, l10n.T("Use for this album"))
			click(t, view, l10n.T("Album sleeve"))
			if a.lyricsVisualizerMode() != sleeveMode || a.settings.LyricsVisualizer != "cassette" {
				t.Fatal("album B didn't receive exclusive style")
			}
			// Return to a different track on A; restore the chosen style without a write.
			track.ID = "another-track-on-A"
			a.pl.Cue([]spotify.Track{track})
			a.art.original = art
			view.Frame()
			if paths != 1 || a.lyricsVisualizerMode() != etchedDeckMode || !a.pl.Playing() {
				t.Fatal("changing album didn't preserve playback or reread rules")
			}
			open()
			if !view.HasText(l10n.T("Use global")) {
				t.Fatal("saved album's scope was not restored")
			}
			a.profile = &spotify.Profile{UserID: second}
			if a.saveAlbumVisualizer("album") {
				t.Fatal("stale action wrote to another account")
			}
			view.Frame()
			if a.visualizerOpen || a.lyricsVisualizerMode() != "cassette" || paths != 2 {
				t.Fatal("other account inherited album state")
			}
			if _, err := os.Stat(path(second)); !errors.Is(err, os.ErrNotExist) {
				t.Fatal("other profile was written")
			}
			a.profile = &spotify.Profile{UserID: first}
			view.Frame()
			if a.lyricsVisualizerMode() != etchedDeckMode || paths != 3 {
				t.Fatal("returning account did not load persisted styling")
			}
			open()
			click(t, view, l10n.T("Use global"))
			if a.lyricsVisualizerMode() != "cassette" || a.settings.LyricsVisualizer != "cassette" {
				t.Fatal("reset failed to restore global")
			}
			file, err = readAlbumVisualizers(path(first))
			if err != nil || len(file) != 1 || file[albumFixtureB] != sleeveMode {
				t.Fatal("reset removed another album's style")
			}
			a.pl.Cue([]spotify.Track{other})
			a.art.original = art
			view.Frame()
			if a.visualizerOpen || a.lyricsVisualizerMode() != sleeveMode {
				t.Fatal("album change left stale menu or lost B's style")
			}
			// A pre-existing global Vertical Player stays a native window setting.
			a.settings.LyricsVisualizer = artworkGlowMode
			view.Frame()
			if a.lyricsVisualizerMode() != artworkGlowMode || a.verticalPlayer.pending {
				t.Fatal("album changed global Vertical Player")
			}
			a.profile = nil
			view.Frame()
			if len(a.albumVisualizer.modes) != 0 || a.albumVisualizer.account != "" {
				t.Fatal("sign-out retained album cache")
			}
		})
	}
}
