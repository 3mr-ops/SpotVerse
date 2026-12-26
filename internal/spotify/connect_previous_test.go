package spotify

import "testing"

func TestConnectPreviousPairOnlyVisibleActualOccurrences(t *testing.T) {
	cluster, err := ParseConnectCluster([]byte(`{"active_device_id":"fixture","player_state":{"track":{"uri":"spotify:track:current"},"prev_tracks":[{"uri":"spotify:track:oldest","uid":"oldest"},{"uri":"spotify:track:duplicate","uid":"earlier","metadata":{"image_url":"spotify:image:aaa"}},{"uri":"spotify:delimiter","metadata":{"hidden":"true"}},{"uri":"spotify:track:duplicate","uid":"nearest","metadata":{"image_large_url":"spotify:image:bbb"}},{"uri":"spotify:track:repeat","metadata":{"hidden":"true"}}],"next_tracks":[{"uri":"spotify:track:upcoming"}]}}`))
	if err != nil {
		t.Fatal(err)
	}
	prev := cluster.PreviousPair()
	if prev[0].ID != "duplicate" || prev[0].UID != "nearest" || prev[0].Album.PicURL != "https://i.scdn.co/image/bbb" ||
		prev[1].ID != "duplicate" || prev[1].UID != "earlier" || prev[1].Album.PicURL != "https://i.scdn.co/image/aaa" {
		t.Fatalf("previous pair %v, want real duplicate occurrences nearest first", prev)
	}
	cluster.Player.Prev = nil
	if got := cluster.PreviousPair(); got[0].ID != "" || got[1].ID != "" {
		t.Fatal("missing history fabricated previous tracks")
	}
}
