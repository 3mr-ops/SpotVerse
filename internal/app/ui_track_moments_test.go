package app

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

type momentFixtureOutput struct {
	thumbTestOutput
	at      time.Duration
	playing bool
	played  int
}

func (o *momentFixtureOutput) Play()                   { o.playing = true; o.played++ }
func (o *momentFixtureOutput) Pause()                  { o.playing = false }
func (o *momentFixtureOutput) Playing() bool           { return o.playing }
func (o *momentFixtureOutput) Position() time.Duration { return o.at }
func (o *momentFixtureOutput) Duration() time.Duration { return 180 * time.Second }
func (o *momentFixtureOutput) Seek(t time.Duration)    { o.at = t }

func fakeMomentStore(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	old := trackMomentsPath
	t.Cleanup(func() { trackMomentsPath = old })
	trackMomentsPath = func(profile string) (string, error) { return filepath.Join(root, trackMomentsName(profile)), nil }
	return root
}

func TestTrackMomentsStore(t *testing.T) {
	root := fakeMomentStore(t)
	first := filepath.Join(root, trackMomentsName("../../one"))
	second := filepath.Join(root, trackMomentsName("../../two"))
	if first == second || !strings.HasPrefix(first, root+string(os.PathSeparator)) {
		t.Fatal("profile filename escaped its scope")
	}
	song, other := "spotify:track:Ab1", "spotify:track:Ab2"
	item := trackMoment{AtMS: 42015, Label: "المَقْطَع الأوّل"}
	if _, err := updateTrackMoments(first, func(f *trackMomentFile) error { return f.add(song, item) }); err != nil {
		t.Fatal(err)
	}
	if _, err := updateTrackMoments(first, func(f *trackMomentFile) error { return f.add(song, trackMoment{AtMS: 42750, Label: "other"}) }); !errors.Is(err, errTrackMomentDuplicate) {
		t.Fatalf("expected nearby duplicate, got %v", err)
	}
	if _, err := updateTrackMoments(first, func(f *trackMomentFile) error { return f.add(other, item) }); err != nil {
		t.Fatal(err)
	}
	got, err := readTrackMoments(first)
	if err != nil || len(got.Tracks[song]) != 1 || got.Tracks[song][0] != item || len(got.Tracks[other]) != 1 {
		t.Fatalf("lost exact UTF-8 data or merged tracks: %v %v", got, err)
	}
	separate, err := readTrackMoments(second)
	if err != nil || len(separate.Tracks) != 0 {
		t.Fatal("other profile received bookmarks")
	}
	if _, err := os.Stat(second); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("opening empty profile created a file")
	}
	malformed := []byte(`{"version":2,"tracks":{}}`)
	if err := os.WriteFile(first, malformed, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := updateTrackMoments(first, func(f *trackMomentFile) error { return f.add(song, item) }); err == nil {
		t.Fatal("unknown future version overwritten")
	}
	if disk, _ := os.ReadFile(first); !bytes.Equal(disk, malformed) {
		t.Fatal("version mismatch discarded data")
	}
	f := trackMomentFile{Version: 1, Tracks: map[string][]trackMoment{}}
	for i := range trackMomentTrackLimit {
		if err := f.add(song, trackMoment{AtMS: int64(i) * 1000}); err != nil {
			t.Fatal(err)
		}
	}
	if err := f.add(song, trackMoment{AtMS: 90000}); !errors.Is(err, errTrackMomentFull) || len(f.Tracks[song]) != trackMomentTrackLimit {
		t.Fatal("storage limit silently pruned data")
	}
	if err := f.add(other, trackMoment{AtMS: -1}); !errors.Is(err, errTrackMomentInvalid) {
		t.Fatal("negative timestamp accepted")
	}
	if err := f.add(other, trackMoment{AtMS: 10, Label: strings.Repeat("س", trackMomentLabelLimit+1)}); !errors.Is(err, errTrackMomentInvalid) {
		t.Fatal("oversized label accepted")
	}
}

func newMomentTestApp() (*app, *momentFixtureOutput) {
	a := newTestApp()
	a.settings = defaultSettings()
	a.nowPlaying = true
	a.pl.Cue([]spotify.Track{{ID: "Ab1", Name: "Montage · لوجي", Duration: 180000}})
	out := &momentFixtureOutput{at: 42 * time.Second, playing: true}
	a.pl.AttachFixtureOutput(out)
	a.pl.PauseLocalAtSleepDeadline(a.pl.LocalPlaybackEpoch())
	return a, out
}

func TestTrackMomentsNowPlaying(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			fakeMomentStore(t)
			a, out := newMomentTestApp()
			a.profile = &spotify.Profile{UserID: "fixture-" + lang}
			a.pl.Control = func(action string, _ any) bool { t.Fatalf("moment routed through Connect: %s", action); return true }
			v := ui.NewTesterWith(func(c *ui.Context) {
				a.pal = paletteFor(c.Theme())
				ui.Row(c).Children(func() { a.trackMomentsButton(c) })
				a.trackMomentsView(c)
			}, 1080, 760, ui.TesterOptions{Dark: true, Preferences: ui.Preferences{ReduceMotion: true}})
			if lang == "ar" {
				v.SetDirection(ui.RightToLeft)
			}
			v.Frame()
			click(t, v, l10n.T("Track Moments"))
			if !a.trackMoments.open || a.trackMoments.atMS != 42000 {
				t.Fatal("Now Playing did not capture the timestamp")
			}
			path := a.trackMoments.path
			if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
				t.Fatal("opening panel saved without action")
			}
			want := "Bridge"
			if lang == "ar" {
				want = "جسر المقطَع"
			}
			v.Type(want)
			v.Key(0, ui.KeyEnter) // optional label submits the captured moment from the keyboard
			if len(a.trackMoments.rows) != 1 || a.trackMoments.rows[0].Label != want {
				t.Fatal("keyboard did not save the moment and exact label")
			}
			out.at = 90 * time.Second
			click(t, v, l10n.T("Jump to moment: ")+"0:42")
			if a.trackMoments.open || a.pl.Playing() || out.played != 0 || out.at != 42*time.Second {
				t.Fatal("jump did not land or resumed paused playback")
			}
			click(t, v, l10n.T("Track Moments"))
			click(t, v, l10n.T("Remove moment: ")+"0:42")
			reopened, err := readTrackMoments(path)
			if err != nil || len(reopened.Tracks) != 0 {
				t.Fatal("explicit remove did not persist")
			}
		})
	}
}

func TestTrackMomentsRejectsStalePanel(t *testing.T) {
	fakeMomentStore(t)
	a, out := newMomentTestApp()
	a.openTrackMoments(a.pl.Current())
	saved := a.trackMoments.path
	a.pl.Cue([]spotify.Track{{ID: "Ab2", Name: "Montage · لوجي", Duration: 180000}})
	a.pl.AttachFixtureOutput(out)
	a.saveTrackMoment()
	if _, err := os.Stat(saved); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("replacement track wrote the old bookmark")
	}
	if a.trackMomentsCurrent() {
		t.Fatal("same title was treated as the same track")
	}
	a.connect = &connectState{}
	a.connect.cluster.Active = "synthetic-device"
	if _, ok := a.trackMomentTarget(a.pl.Current()); ok {
		t.Fatal("remote session exposed Track Moments")
	}
}

func TestTrackMomentsCompactMenu(t *testing.T) {
	testLanguage(t, "ar")
	fakeMomentStore(t)
	a, _ := newMomentTestApp()
	if trackMomentsKey(&spotify.Track{ID: "Alt123", LinkedFrom: "Original123"}) != "spotify:track:Original123" ||
		trackMomentsKey(&spotify.Track{ID: "Alt123", Episode: true}) != "spotify:episode:Alt123" {
		t.Fatal("track identity lost a relink or mixed tracks with episodes")
	}
	v := ui.NewTesterWith(func(c *ui.Context) {
		a.pal = paletteFor(c.Theme())
		ui.Row(c).Children(func() {
			a.trackMomentsButton(c)
			a.nowPlayingSongMenu(c, a.pl.Current(), 17, white, ui.Hex("#102235"))
		})
		a.trackMomentsView(c)
	}, 620, 700, ui.TesterOptions{Dark: true, Preferences: ui.Preferences{ReduceMotion: true}})
	v.SetDirection(ui.RightToLeft)
	v.Frame()
	click(t, v, l10n.T("More"))
	click(t, v, l10n.T("Track Moments"))
	if !a.trackMoments.open || a.trackMoments.atMS != 42000 {
		t.Fatal("the compact menu did not open the correct current track")
	}
}
