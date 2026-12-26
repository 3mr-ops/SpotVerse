package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/spotify"
)

func carouselConnectFixture(t *testing.T, history bool) *app {
	t.Helper()
	a := testConnectApp(t)
	prev := ""
	if history {
		prev = `,"prev_tracks":[{"uri":"spotify:track:earlier","uid":"p0","metadata":{"title":"Earlier"}},{"uri":"spotify:track:before","uid":"p1","metadata":{"title":"Before"}}]`
	}
	a.connectEvent(spotify.ConnectEvent{Kind: "cluster", Data: json.RawMessage(`{"active_device_id":"phone","server_timestamp_ms":"2000","player_state":{"is_playing":true,"context_uri":"spotify:playlist:active","duration":"200000","track":{"uri":"spotify:track:current","uid":"u0","metadata":{"title":"Current"}},"next_tracks":[{"uri":"spotify:track:next1","uid":"u1","metadata":{"title":"Next One"}},{"uri":"spotify:track:next2","uid":"u2","metadata":{"title":"Next Two"}},{"uri":"spotify:track:next3","uid":"u3","metadata":{"title":"Next Three"}},{"uri":"spotify:track:far","uid":"u4","metadata":{"title":"Far Future"}}]` + prev + `}}`)})
	return a
}

// A provider-owned queue projects current+upcoming only. Swiping backward
// must select the actual preceding occurrence, never the end of the suffix.
func TestCoverCarouselConnectBackPreservesQueue(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		for _, history := range []bool{false, true} {
			t.Run(fmt.Sprintf("rtl=%v/history=%v", rtl, history), func(t *testing.T) {
				a := carouselConnectFixture(t, history)
				q := a.pl.Queue()
				if len(q) != 5 || !a.pl.IsRemote() {
					t.Fatalf("bad provider queue fixture: %d", len(q))
				}
				old := connectCommand
				defer func() { connectCommand = old }()
				var commands []string
				connectCommand = func(_ *spotify.Connect, _, endpoint string, _ map[string]any) error {
					commands = append(commands, endpoint)
					return nil
				}
				d := deepGlassColors(ui.Hex("#262f45"), ui.Preferences{})
				tt := ui.NewTesterWith(func(c *ui.Context) {
					order, at := a.pl.PlayOrder()
					a.coverCarouselStage(c, a.pl.Current(), nil, d, 680, 160, a.pl.Queue(), order, at, true)
				}, 680, 200, ui.TesterOptions{RefreshHz: 180, Now: time.Unix(1000, 0)})
				dir := float32(1)
				if rtl {
					tt.SetDirection(ui.RightToLeft)
					dir = -1
				}
				tt.Frame()
				before, found := tt.Find("Before")
				if found != history {
					t.Fatalf("history visibility %v, want %v", found, history)
				}
				cur, _ := tt.Find("Current")
				if history && (before.X > cur.X) != rtl {
					t.Fatal("history card on wrong side")
				}
				if _, ok := tt.Find("Far Future"); ok {
					t.Fatal("far-future track wrapped onto previous side")
				}
				tt.Press(340, 95)
				for i := 1; i <= 5; i++ {
					tt.Advance(16 * time.Millisecond)
					tt.Move(340+dir*float32(i)*46, 95)
				}
				tt.Release(340+dir*230, 95)
				tt.Advance(400 * time.Millisecond)
				if history {
					if len(a.connect.jobs) != 1 {
						t.Fatalf("expected one previous command, got %d", len(a.connect.jobs))
					}
					if err := (<-a.connect.jobs)(); err != nil {
						t.Fatal(err)
					}
					if !slices.Equal(commands, []string{"skip_prev"}) {
						t.Fatalf("back sent %v", commands)
					}
				} else if len(a.connect.jobs) != 0 {
					t.Fatal("back at start changed provider queue")
				}
				if len(a.pl.Queue()) != len(q) || a.pl.Current().ID != "current" {
					t.Fatal("navigation replaced the provider snapshot before confirmation")
				}
			})
		}
	}
}

// Failed or missing-UID provider jumps must never fall back to playing a
// partial current-first snapshot as a newly created playlist.
func TestConnectJumpPreservesQueueOnRejectedOccurrence(t *testing.T) {
	a := carouselConnectFixture(t, true)
	old := connectCommand
	defer func() { connectCommand = old }()
	var commands []string
	connectCommand = func(_ *spotify.Connect, _, endpoint string, _ map[string]any) error {
		commands = append(commands, endpoint)
		return errors.New("synthetic provider rejection")
	}
	a.pl.Jump(2)
	if len(a.connect.jobs) != 1 {
		t.Fatal("jump was not routed")
	}
	if err := (<-a.connect.jobs)(); err == nil {
		t.Fatal("provider rejection hidden")
	}
	if !slices.Equal(commands, []string{"skip_next"}) {
		t.Fatalf("unexpected commands %v", commands)
	}
	if len(a.pl.Queue()) != 5 {
		t.Fatal("provider queue altered")
	}
	a.pl.Queue()[2].UID = ""
	a.pl.Jump(2)
	if len(a.connect.jobs) != 0 || len(a.pl.Queue()) != 5 {
		t.Fatal("missing UID caused a queue replacement")
	}
}
