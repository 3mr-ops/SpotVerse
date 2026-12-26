package app

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

type sleepFixtureOutput struct {
	thumbTestOutput
	paused, played int
}

func (o *sleepFixtureOutput) Play()  { o.played++ }
func (o *sleepFixtureOutput) Pause() { o.paused++ }

func sleepTestApp(t *testing.T) (*app, *sleepFixtureOutput) {
	t.Helper()
	a := newTestApp()
	a.settings = defaultSettings()
	a.pl.Cue([]spotify.Track{{ID: "sleep-fixture", Name: "Midnight sample", Duration: 180000}})
	out := &sleepFixtureOutput{}
	a.pl.AttachFixtureOutput(out)
	a.pl.Control = func(action string, _ any) bool {
		t.Errorf("sleep timer attempted a remote control action: %s", action)
		return true
	}
	return a, out
}

func TestSleepTimerDeadlineAndScope(t *testing.T) {
	now := time.Date(2026, 1, 1, 23, 30, 0, 0, time.UTC)
	t.Run("a stale alarm cannot expire a new timer", func(t *testing.T) {
		a, o := sleepTestApp(t)
		a.startSleepTimer(now, 15*time.Minute)
		old := a.sleepTimer.generation
		a.startSleepTimer(now, 30*time.Minute)
		if a.sleepAlarmElapsed(old, now.Add(31*time.Minute)) || o.paused != 0 {
			t.Fatal("old alarm expired a replacement timer")
		}
		if !a.sleepAlarmElapsed(a.sleepTimer.generation, now.Add(31*time.Minute)) || o.paused != 1 {
			t.Fatal("current alarm did not pause playback")
		}
	})
	t.Run("past deadline after sleep", func(t *testing.T) {
		a, o := sleepTestApp(t)
		if !a.startSleepTimer(now, 15*time.Minute) || a.recheckSleepTimer(now.Add(14*time.Minute)) || o.paused != 0 {
			t.Fatal("timer failed to arm or fired early")
		}
		if !a.recheckSleepTimer(now.Add(2*time.Hour)) || o.paused != 1 || o.played != 0 || a.pl.Playing() {
			t.Fatal("waking after the deadline did not pause playback exactly once")
		}
		if a.recheckSleepTimer(now.Add(3*time.Hour)) || o.paused != 1 {
			t.Fatal("expired timer fired again")
		}
	})
	for _, kind := range []string{"cancelled", "other account", "replacement queue", "remote owner", "managed session switched"} {
		t.Run(kind, func(t *testing.T) {
			a, o := sleepTestApp(t)
			if kind == "managed session switched" {
				a.connect = &connectState{ref: &spotify.ConnectRef{}}
				a.connect.machine.ID = "original-machine"
			}
			if !a.startSleepTimer(now, 15*time.Minute) {
				t.Fatal("failed to arm")
			}
			switch kind {
			case "cancelled":
				a.cancelSleepTimer()
			case "other account":
				a.profile = &spotify.Profile{UserID: "other-test-account"}
			case "replacement queue":
				// Even a new session reusing the exact same track ID is unsafe.
				a.pl.Cue([]spotify.Track{{ID: "sleep-fixture", Name: "Another fixture", Duration: 180000}})
				a.pl.AttachFixtureOutput(o)
			case "remote owner":
				a.connect = &connectState{}
				a.connect.cluster.Active = "synthetic-remote"
			case "managed session switched":
				a.connect.machine.ID = "other-machine"
			}
			a.recheckSleepTimer(now.Add(16 * time.Minute))
			if o.paused != 0 || o.played != 0 || !a.sleepTimer.deadline.IsZero() {
				t.Fatalf("expiry affected %s", kind)
			}
		})
	}
}

func TestSleepTimerNowPlayingAndConsole(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			a, out := sleepTestApp(t)
			a.nowPlaying = true
			a.npPane = paneQueue
			view := ui.NewTesterWith(func(c *ui.Context) {
				a.pal = paletteFor(c.Theme())
				ui.Row(c).Children(func() { a.sleepTimerButton(c) })
				a.listeningConsoleView(c)
			}, 600, 680, ui.TesterOptions{
				Now:         time.Date(2026, 1, 1, 23, 30, 0, 0, time.UTC),
				Preferences: ui.Preferences{ReduceMotion: true},
			})
			if lang == "ar" {
				view.SetDirection(ui.RightToLeft)
			}
			view.Frame()
			click(t, view, l10n.T("Sleep timer"))
			click(t, view, l10n.Count("sleepMinutes", 15))
			if a.sleepTimer.deadline.IsZero() || !view.HasText("15:00") {
				t.Fatal("the Now Playing timer did not expose a countdown")
			}
			// Drive the identical countdown with a tiny fixture, without rendering
			// another second of unrelated Now Playing animations.
			counter := ui.NewTesterWith(func(c *ui.Context) {
				ui.Text(c, a.sleepTimeLeft(c))
			}, 120, 45, ui.TesterOptions{Now: view.Now()})
			counter.Advance(time.Second)
			if !counter.HasText("14:59") {
				t.Fatal("the visible countdown did not update")
			}
			a.sleepTimer.popup = false
			a.listeningConsole = true
			view.Frame()
			click(t, view, l10n.T("Cancel sleep timer"))
			if !a.sleepTimer.deadline.IsZero() || out.paused != 0 || out.played != 0 {
				t.Fatal("cancelling from Listening Console changed playback")
			}
		})
	}
}
