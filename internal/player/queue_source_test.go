package player

import (
	"slices"
	"testing"

	"vinyl/internal/spotify"
)

// Source belongs to a queue occurrence, not its song ID, and follows that
// occurrence without rearranging the player's actual order.
func TestQueueSourceFollowsLocalOccurrences(t *testing.T) {
	p, _, _ := aheadPlayer(t)
	songs := []spotify.Track{{ID: "first", Episode: true}, {ID: "same", Episode: true}, {ID: "same", Episode: true}, {ID: "last", Episode: true}}
	if !p.PlayQueueInContext(songs, 0, "spotify:playlist:real") {
		t.Fatal("queue was not installed locally")
	}
	p.PlayNext(songs[1])
	if !p.AddToQueue(spotify.Track{ID: "manual", Episode: true}) {
		t.Fatal("new song not queued")
	}
	want := []QueueSource{QueueSourceCollection, QueueSourceManual, QueueSourceCollection, QueueSourceCollection, QueueSourceManual}
	for i, s := range want {
		if got := p.QueueSourceAt(i); got != s {
			t.Fatalf("slot %d source = %v; want %v", i, got, s)
		}
	}
	order, at := p.PlayOrder()
	if at != 0 || !slices.Equal(order, []int{0, 1, 2, 3, 4}) {
		t.Fatalf("existing queue order changed: %v at %d", order, at)
	}
	if !p.MoveInQueue([]int{4}, 2) {
		t.Fatal("unable to reorder local queue")
	}
	order, at = p.PlayOrder()
	if at != 0 || !slices.Equal(order, []int{0, 1, 4, 2, 3}) || p.QueueSourceAt(order[2]) != QueueSourceManual {
		t.Fatalf("reorder separated source and track: %v", order)
	}
	// Even a Connect snapshot of known-looking IDs is opaque.
	p.ConnectQueue([]spotify.Track{songs[0], songs[1]})
	if p.QueueSourceAt(0) != QueueSourceUnknown || p.QueueSourceAt(1) != QueueSourceUnknown {
		t.Fatal("Connect reused old local source")
	}
}
