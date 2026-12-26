package player

import (
	"slices"
	"testing"
	"time"

	"vinyl/internal/spotify"
)

func smartTracks(ids ...string) []spotify.Track {
	tracks := make([]spotify.Track, 0, len(ids))
	for _, id := range ids {
		tracks = append(tracks, spotify.Track{ID: id, Duration: 180000})
	}
	return tracks
}

func smartPlayOrder(p *Player) []string {
	var ids []string
	for _, index := range p.order {
		ids = append(ids, p.queue[index].ID)
	}
	return ids
}

func TestSmartShuffleRestoresOriginalTracksAndKeepsManualNext(t *testing.T) {
	p := New(func(func()) {})
	p.Cue(smartTracks("heard", "current", "a", "b", "c", "d", "e"))
	p.at, p.track = 1, &p.queue[1]
	p.Seek(10 * time.Second)
	p.PlayNext(smartTracks("manual")[0])
	if !p.SmartShuffle(smartTracks("rec1", "rec2", "rec3")) {
		t.Fatal("Smart Shuffle did not start")
	}
	if plan := smartPlayOrder(p); !slices.Equal(plan[:3], []string{"heard", "current", "manual"}) || plan[6] != "rec1" {
		t.Fatalf("changed history/manual priority or mis-spaced recommendations: %v", plan)
	}
	if p.SmartShuffle(smartTracks("rec4")) {
		t.Fatal("active mode appended a second batch")
	}
	if !p.StopSmartShuffle() || p.SmartShuffleActive() || p.Shuffle() || p.Current().ID != "current" || p.Position() != 10*time.Second {
		t.Fatalf("mode did not stop in place: %v", smartPlayOrder(p))
	}
	if plan := smartPlayOrder(p); !slices.Equal(plan, []string{"heard", "current", "manual", "a", "b", "c", "d", "e"}) {
		t.Fatalf("queued recommendations or reordered original tracks remained: %v", plan)
	}
	if p.QueueSourceAt(p.order[2]) != QueueSourceManual {
		t.Fatal("manual provenance was lost after recommendation removals")
	}
}

func TestSmartShuffleKeepsCurrentSuggestionAndRestoresPersistedMode(t *testing.T) {
	p := New(func(func()) {})
	p.Cue(smartTracks("seed"))
	p.ToggleShuffle()
	if !p.SmartShuffle(smartTracks("rec1", "rec2")) {
		t.Fatal("Smart Shuffle did not start on a single song")
	}
	p.at, p.track = 1, &p.queue[1]
	s, _ := p.Session()
	resumed := New(func(func()) {})
	resumed.Restore(s)
	if !resumed.SmartShuffleActive() || !resumed.StopSmartShuffle() || !resumed.Shuffle() {
		t.Fatal("Smart Shuffle state or prior shuffle was lost on restore")
	}
	if resumed.Current().ID != "rec1" || !slices.Equal(smartPlayOrder(resumed), []string{"seed", "rec1"}) {
		t.Fatalf("current suggestion interrupted or other suggestions retained: %v", smartPlayOrder(resumed))
	}
}

func TestSmartShuffleCandidateFiltersRelinkedTracks(t *testing.T) {
	q := []spotify.Track{{ID: "one", LinkedFrom: "old-one"}, {ID: "two"}}
	tracks := []spotify.Track{{ID: "old-one"}, {ID: "seven", LinkedFrom: "two"}, {ID: "new", LinkedFrom: "alias"},
		{ID: "alias"}, {ID: "blocked", Unplayable: true}, {ID: "episode", Episode: true}, {}}
	got := SmartShuffleCandidates(q, tracks)
	if len(got) != 1 || got[0].ID != "new" {
		t.Fatalf("invalid or duplicate recommendations returned: %v", got)
	}
}

func TestSmartShuffleSuggestionProvenanceSurvivesManualPromotion(t *testing.T) {
	p := New(func(func()) {})
	p.Cue(smartTracks("seed", "ordinary"))
	p.SmartShuffle(smartTracks("generated", "other"))
	if p.QueueSourceAt(2) != QueueSourceSmartShuffle || p.QueueSourceAt(3) != QueueSourceSmartShuffle || p.QueueSourceAt(1) == QueueSourceSmartShuffle {
		t.Fatal("not all and only generated occurrences were tagged")
	}
	p.PlayNext(p.queue[2])
	if p.QueueSourceAt(2) != QueueSourceManual {
		t.Fatal("explicitly promoted suggestion still tagged generated")
	}
	s, ok := p.Session()
	if !ok {
		t.Fatal("no session")
	}
	r := New(func(func()) {})
	r.Restore(s)
	if r.QueueSourceAt(2) != QueueSourceManual || r.QueueSourceAt(3) != QueueSourceSmartShuffle {
		t.Fatal("restored queue lost recommendation/manual provenance")
	}
	if !r.StopSmartShuffle() || r.QueueSourceAt(2) != QueueSourceManual || !slices.Equal(smartPlayOrder(r), []string{"seed", "generated", "ordinary"}) {
		t.Fatalf("Smart Shuffle off removed a manual pick: %v", smartPlayOrder(r))
	}
}
