package app

import (
	"time"

	"vinyl/internal/spotify"
)

// The rear cases are a noninteractive view of real playback observations.
// Keep their small history independent of the booklet's temporary source
// provenance: Connect can omit prev_tracks and occurrence UIDs for longer
// than a transport acknowledgement. No remembered entry enters Player.Queue.
type jewelRearHistory struct {
	device, user, scope string
	epoch               uint64
	current, next       spotify.Track
	previous            [2]spotify.Track
	used                uint64
}
type jewelRearIntent struct {
	epoch, generation uint64
	action            string
	before, target    spotify.Track
	expires           time.Time
}

func jewelSameObserved(a, b spotify.Track) bool {
	return a.ID != "" && b.ID != "" && sameJewelTrack(&a, &b) && jewelUIDCompatible(&a, &b)
}
func (a *app) jewelRememberRearIntent(action string, index int) {
	s := a.connect
	if s == nil || s.client == nil || s.sourceChanging || s.lost || !a.nowPlaying || a.lyricsVisualizerMode() != jewelCaseMode || !a.carouselProviderControlled() {
		return
	}
	tr := a.pl.Current()
	if tr == nil {
		return
	}
	switch action {
	case "skip_next", "skip_prev", "jump":
	default:
		return
	}
	if action == "jump" {
		order, at := a.pl.PlayOrder()
		// Only an actual adjacent jump is evidence of a one-step navigation.
		if next, ok := carouselIndex(a.pl.Queue(), order, at+1); ok && index == next {
			action = "skip_next"
		} else {
			return
		}
	}
	intent := jewelRearIntent{epoch: s.jewelRearEpoch, generation: s.transportGeneration, action: action, before: *tr, expires: time.Now().Add(10 * time.Second)}
	if action == "skip_next" {
		order, at := a.pl.PlayOrder()
		if i, ok := carouselIndex(a.pl.Queue(), order, at+1); ok {
			intent.target = a.pl.Queue()[i]
		}
	} else {
		intent.target = a.carouselProviderPrevious(tr)[0]
	}
	s.jewelRearIntent = intent
}

// Invalidations explicitly separate playback contexts, even when both
// recordings have the same title or the UI misses an intermediate frame.
func (s *connectState) clearJewelRear() {
	s.jewelRearEpoch++
	s.jewelRearIntent = jewelRearIntent{}
}

func (a *app) jewelRetainRear(tr *spotify.Track, stack jewelStack, memory *jewelRearHistory) jewelStack {
	s := a.connect
	if s == nil || s.client == nil || tr == nil || s.lost || s.sourceChanging || !a.carouselProviderControlled() {
		*memory = jewelRearHistory{}
		return stack
	}
	s.mu.RLock()
	device := s.cluster.Active
	s.mu.RUnlock()
	// An omitted active_device_id is not a transfer when the local
	// state-machine still owns playback. A positive other device is.
	if device == "" && s.ref != nil && !a.pl.IsRemote() {
		device = s.client.ID
	}
	user := ""
	if a.profile != nil {
		user = a.profile.UserID
	}
	if device == "" || s.user != "" && s.user != user {
		*memory = jewelRearHistory{}
		return stack
	}
	scope := a.activeCollectionURI()
	old := *memory
	same := jewelSameObserved(old.current, *tr)
	intent := s.jewelRearIntent
	pending := intent.epoch == s.jewelRearEpoch && intent.generation != old.used && time.Now().Before(intent.expires) && jewelSameObserved(intent.before, old.current)
	adjacentNext := jewelSameObserved(old.next, *tr)
	adjacentPrev := jewelSameObserved(old.previous[0], *tr)
	// A positive source change is authoritative. A report of the current
	// recording's incidental album during a proved skip is not. A new
	// playlist, explicit action, device change or discrepant occurrence
	// invalidates prior decorations rather than borrowing another collection.
	changedScope := scope != "" && old.scope != "" && scope != old.scope
	if changedScope && jewelPlaylistContext(old.scope) && connectCollectionFallback(scope, *tr) {
		// When the provider confirms a different album occurrence with no
		// adjacent/transport evidence, it is a real source change.
		changedScope = !(same || adjacentNext || adjacentPrev || pending)
	}
	if old.device != device || old.user != user || old.epoch != s.jewelRearEpoch || changedScope ||
		s.collectionSwitchURI != "" && s.collectionSwitchURI != old.scope {
		old = jewelRearHistory{device: device, user: user, scope: scope, epoch: s.jewelRearEpoch}
		same, pending, adjacentNext, adjacentPrev = false, false, false, false
	}
	order, at := a.pl.PlayOrder()
	q := a.pl.Queue()
	var next spotify.Track
	if i, ok := carouselIndex(q, order, at+1); ok {
		next = q[i]
	}
	actualPrev := a.carouselProviderPrevious(tr)
	if at > 0 {
		for i := range 2 {
			if p, ok := carouselIndex(q, order, at-i-1); ok {
				actualPrev[i] = q[p]
			}
		}
	}
	if old.current.ID != "" && !same {
		forward := adjacentNext || pending && intent.action == "skip_next" && (intent.target.ID == "" || jewelSameObserved(intent.target, *tr))
		backward := adjacentPrev || pending && intent.action == "skip_prev" && jewelSameObserved(intent.target, *tr)
		if forward {
			old.previous = [2]spotify.Track{old.current, old.previous[0]}
		} else if backward {
			old.previous = [2]spotify.Track{old.previous[1]}
		} else {
			// New, unproved selection. Only provider-confirmed previous
			// entries belong to this current occurrence.
			old.previous = [2]spotify.Track{}
		}
		if pending {
			old.used = intent.generation
		}
		old.next = spotify.Track{}
	}
	current := *tr
	if same {
		// Retain the exact already observed print/UID when the same
		// recording's partial metadata omits them.
		if current.UID == "" {
			current.UID = old.current.UID
		}
		if current.Album.PicURL == "" {
			current.Album.PicURL = old.current.Album.PicURL
		}
	}
	old.current = current
	if next.ID != "" {
		if jewelSameObserved(next, old.next) {
			if next.UID == "" {
				next.UID = old.next.UID
			}
			if next.Album.PicURL == "" {
				next.Album.PicURL = old.next.Album.PicURL
			}
		}
		old.next = next
	}
	if scope != "" && (old.scope == "" || scope == old.scope || !jewelPlaylistContext(old.scope) || !connectCollectionFallback(scope, *tr)) {
		old.scope = scope
	}
	if p := actualPrev[0]; p.ID != "" {
		if old.previous[0].ID != "" && !jewelSameObserved(old.previous[0], p) {
			old.previous[1] = spotify.Track{}
		}
		if p.Album.PicURL == "" && jewelSameObserved(old.previous[0], p) {
			p.Album.PicURL = old.previous[0].Album.PicURL
		}
		old.previous[0] = p
	}
	if p := actualPrev[1]; p.ID != "" {
		if p.Album.PicURL == "" && jewelSameObserved(old.previous[1], p) {
			p.Album.PicURL = old.previous[1].Album.PicURL
		}
		old.previous[1] = p
	}
	// These are actual prior playback observations, not live queue actions.
	// They persist through partial snapshots and are released only at a real
	// boundary, not at an arbitrary artwork/context timeout.
	for i, p := range old.previous {
		if p.ID != "" {
			stack.present[i] = true
			if actualPrev[i].ID == "" || stack.urls[i] == "" {
				stack.urls[i] = p.Album.PicURL
			}
		}
	}
	*memory = old
	return stack
}
