package app

import (
	"encoding/json"
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/spotify"
)

func previousFixtureCluster(device, context string, at int, prev []int) spotify.ConnectCluster {
	track := func(i int) spotify.ConnectTrack {
		return spotify.ConnectTrack{URI: fmt.Sprintf("spotify:track:s%d", i), UID: fmt.Sprintf("u%d", i), Metadata: map[string]string{"title": fmt.Sprintf("Song %d", i), "image_url": fmt.Sprintf("synthetic:prior-%d", i)}}
	}
	var c spotify.ConnectCluster
	c.Active = device
	c.Player.ContextURI = context
	c.Player.Track = track(at)
	c.Player.Duration = 120000
	c.Player.Playing = true
	for _, i := range prev {
		c.Player.Prev = append(c.Player.Prev, track(i))
	}
	for i := at + 1; i <= at+5; i++ {
		c.Player.Next = append(c.Player.Next, track(i))
	}
	return c
}

func previousCoverIDs(h [3]spotify.Track) [3]string { return [3]string{h[0].ID, h[1].ID, h[2].ID} }

func TestConnectObservedPreviousCoversScope(t *testing.T) {
	var old spotify.ConnectCluster
	var history [3]spotify.Track
	for at := range 5 {
		next := previousFixtureCluster("phone", "spotify:playlist:actual", at, nil)
		if at > 0 {
			next = previousFixtureCluster("phone", "spotify:playlist:actual", at, []int{at - 1})
		}
		history = observeConnectPrevious(old, next, history)
		old = next
	}
	if got := previousCoverIDs(history); got != [3]string{"s3", "s2", "s1"} {
		t.Fatalf("truncated provider snapshots lost history: %v", got)
	}
	same := previousFixtureCluster("phone", "spotify:playlist:actual", 4, nil)
	if got := previousCoverIDs(observeConnectPrevious(old, same, history)); got != [3]string{"s3", "s2", "s1"} {
		t.Fatalf("metadata refresh lost history: %v", got)
	}
	back := previousFixtureCluster("phone", "spotify:playlist:actual", 3, []int{2})
	if got := previousCoverIDs(observeConnectPrevious(old, back, history)); got != [3]string{"s2", "s1", ""} {
		t.Fatalf("previous navigation retained wrong path: %v", got)
	}
	for _, next := range []spotify.ConnectCluster{
		previousFixtureCluster("different", "spotify:playlist:actual", 5, nil),
		previousFixtureCluster("phone", "spotify:playlist:other", 5, nil),
		previousFixtureCluster("phone", "", 5, nil),
		previousFixtureCluster("phone", "spotify:playlist:actual", 9, nil),
	} {
		if got := previousCoverIDs(observeConnectPrevious(old, next, history)); got != [3]string{} {
			t.Fatalf("unproven scope/transition borrowed history: %v", got)
		}
	}
	wrong := previousFixtureCluster("phone", "spotify:playlist:actual", 5, []int{8})
	if got := previousCoverIDs(observeConnectPrevious(old, wrong, history)); got != [3]string{"s8", "", ""} {
		t.Fatalf("authoritative mismatch filled guesses: %v", got)
	}
	// An authoritative 3-track history is available on initial load.
	fresh := previousFixtureCluster("phone", "spotify:playlist:actual", 6, []int{2, 3, 4, 5})
	if got := previousCoverIDs(observeConnectPrevious(spotify.ConnectCluster{}, fresh, [3]spotify.Track{})); got != [3]string{"s5", "s4", "s3"} {
		t.Fatalf("initial actual history = %v", got)
	}
}

func TestCoverCarouselThreePreviousObserved(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		t.Run(fmt.Sprint("rtl=", rtl), func(t *testing.T) {
			a := testConnectApp(t)
			for at := range 5 {
				c := previousFixtureCluster("phone", "spotify:playlist:actual", at, nil)
				if at > 0 {
					c = previousFixtureCluster("phone", "spotify:playlist:actual", at, []int{at - 1})
				}
				raw, err := json.Marshal(c)
				if err != nil {
					t.Fatal(err)
				}
				a.connectEvent(spotify.ConnectEvent{Kind: "cluster", Data: raw})
			}
			q := a.pl.Queue()
			if len(q) != 6 || a.pl.Current().ID != "s4" {
				t.Fatal("provider queue not current+5 upcoming")
			}
			old := connectCommand
			defer func() { connectCommand = old }()
			var cmds []string
			connectCommand = func(_ *spotify.Connect, _, endpoint string, _ map[string]any) error {
				cmds = append(cmds, endpoint)
				return nil
			}
			d := deepGlassColors(ui.Hex("#222d3b"), ui.Preferences{})
			tt := ui.NewTesterWith(func(c *ui.Context) {
				order, at := a.pl.PlayOrder()
				a.coverCarouselStage(c, a.pl.Current(), nil, d, 1020, 220, a.pl.Queue(), order, at, true)
			}, 1020, 280, ui.TesterOptions{RefreshHz: 180, Now: time.Unix(1000, 0)})
			if rtl {
				tt.SetDirection(ui.RightToLeft)
			}
			tt.Frame()
			cur, ok := tt.Find("Song 4")
			if !ok {
				t.Fatal("current missing")
			}
			for i := 1; i <= 3; i++ {
				before, ok := tt.Find(fmt.Sprintf("Song %d", 4-i))
				if !ok || (before.X > cur.X) != rtl {
					t.Fatalf("previous %d wrong/missing, rect %v", i, before)
				}
			}
			if _, ok := tt.Find("Song 0"); ok {
				t.Fatal("history is unbounded")
			}
			if a.carouselChoose(-3, -1, "s4", "spotify:track:s1", "u1") || len(a.connect.jobs) != 0 {
				t.Fatal("deep history issued an unsafe indexed command")
			}
			nearest := a.carouselProviderPrevious(a.pl.Current())[0]
			if !a.carouselChoose(-1, -1, "s4", nearest.URI(), nearest.UID) || len(a.connect.jobs) != 1 {
				t.Fatal("nearest actual previous not selectable")
			}
			if err := (<-a.connect.jobs)(); err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(cmds, []string{"skip_prev"}) || len(a.pl.Queue()) != len(q) || a.pl.Current().ID != "s4" {
				t.Fatal("nearest command replaced queue")
			}
			if got := a.jewelStackCoverURLs(a.pl.Current()); got[0] != "synthetic:prior-3" || got[1] != "synthetic:prior-2" {
				t.Fatalf("CD Case lost observed sleeves: %v", got)
			}
		})
	}
}
