package player

import (
	"slices"
	"testing"
	"time"

	"vinyl/internal/spotify"
)

func queueUndoFixture() *Player {
	p := New(func(f func()) { f() })
	p.Cue([]spotify.Track{{ID: "duplicate", UID: "one"}, {ID: "second"}, {ID: "duplicate", UID: "two"}, {ID: "fourth"}})
	p.queueCollectionLen = 4
	p.markManualQueue(2)
	return p
}

func TestQueueMoveUndoPreservesOccurrenceAndTransport(t *testing.T) {
	for _, playing := range []bool{false, true} {
		p := queueUndoFixture()
		if playing {
			p.Hold(12 * time.Second)
		}
		from := p.Current()
		pos := p.Position()
		if !p.MoveInQueue([]int{2}, 1) || !p.CanUndoQueueMove() {
			t.Fatal("local move not tracked")
		}
		if p.MoveInQueue([]int{1}, 1) {
			t.Fatal("no-op move succeeded")
		}
		if !p.UndoQueueMove() || p.UndoQueueMove() {
			t.Fatal("expected exactly one undo")
		}
		if !slices.Equal(p.order, []int{0, 1, 2, 3}) || p.at != 0 || p.Current() != from || p.Playing() != playing || p.Position() != pos {
			t.Fatalf("undo changed the transport or slot order: %v", p.order)
		}
		if p.QueueSourceAt(0) != QueueSourceCollection || p.QueueSourceAt(2) != QueueSourceManual || p.queue[2].UID != "two" {
			t.Fatal("duplicate occurrence provenance was not preserved")
		}
	}
}

func TestQueueMoveUndoLatestOnly(t *testing.T) {
	p := queueUndoFixture()
	if !p.MoveInQueue([]int{2}, 1) || !p.MoveInQueue([]int{3}, 1) || !p.UndoQueueMove() || !slices.Equal(p.order, []int{0, 2, 1, 3}) {
		t.Fatalf("undo should preserve the first reordering: %v", p.order)
	}
}

func TestQueueMoveUndoInvalidatesOnQueueChanges(t *testing.T) {
	mutations := map[string]func(*Player){
		"Add":                          func(p *Player) { p.AddToQueue(spotify.Track{ID: "fresh"}) },
		"Append":                       func(p *Player) { p.appendTracks([]spotify.Track{{ID: "feed-item"}}) },
		"Play next":                    func(p *Player) { p.PlayNext(spotify.Track{ID: "second"}) },
		"Shuffle twice":                func(p *Player) { p.ToggleShuffle(); p.ToggleShuffle() },
		"Same queue restored":          func(p *Player) { p.Cue(slices.Clone(p.queue)) },
		"Local Connect queue replaced": func(p *Player) { p.ConnectQueue(slices.Clone(p.queue)) },
		"Connect stop":                 func(p *Player) { p.StopConnect() },
		"Remote and back":              func(p *Player) { p.out = &remoteOutput{}; p.MirrorConnect(*p.Current(), 0, false); p.StopConnect() },
	}
	for name, mutate := range mutations {
		t.Run(name, func(t *testing.T) {
			p := queueUndoFixture()
			if !p.MoveInQueue([]int{2}, 1) {
				t.Fatal("fixture move failed")
			}
			mutate(p)
			if p.CanUndoQueueMove() || p.UndoQueueMove() {
				t.Fatal("stale move could be restored")
			}
		})
	}
	t.Run("Remote accepted reorder", func(t *testing.T) {
		p := queueUndoFixture()
		p.out = &remoteOutput{}
		p.Control = func(action string, _ any) bool { return action == "reorder" }
		if p.MoveInQueue([]int{2}, 1) || p.CanUndoQueueMove() || p.UndoQueueMove() {
			t.Fatal("remote move recorded a local undo")
		}
	})
}
