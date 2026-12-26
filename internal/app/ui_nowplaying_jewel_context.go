package app

import (
	"time"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/spotify"
)

const jewelVisualHoldDuration = 2 * time.Second

// A transport acknowledgement can temporarily lose collection/occurrence
// metadata. Retain the last actually observed visual scope and at most
// four decorative slots for a bounded transaction. It is not a playback
// context and must never be used by queue commands or other app surfaces.
type jewelVisualHold struct {
	scope, device, user      string
	before, target           spotify.Track
	beforeStack, targetStack jewelStack
	expires                  time.Time
}

// Capture only facts available before sending an actual transport request.
// The previous discs are decorative; no retained queue IDs become actions.
func (a *app) captureJewelVisualHold(action string, index int) {
	s := a.connect
	if s == nil || s.client == nil || s.lost || s.sourceChanging || !a.nowPlaying || a.settings.LyricsVisualizer != jewelCaseMode || !a.carouselProviderControlled() {
		return
	}
	tr := a.pl.Current()
	if tr == nil {
		return
	}
	scope := a.activeCollectionURI()
	s.mu.RLock()
	device := s.cluster.Active
	s.mu.RUnlock()
	user := ""
	if a.profile != nil {
		user = a.profile.UserID
	}
	if device == "" || collectionURI(scope) == "" || tr.UID == "" ||
		s.user != "" && s.user != user {
		return
	}
	// A second transport during a metadata gap cannot bless the incidental
	// album as a new verified source or indefinitely extend the first hold.
	old := s.jewelVisual
	if old.scope != "" && old.device == device && old.user == user && old.scope != scope && connectCollectionFallback(scope, *tr) {
		return
	}
	h := jewelVisualHold{scope: scope, device: device, user: user, before: *tr, expires: time.Now().Add(jewelVisualHoldDuration)}
	h.beforeStack = a.jewelStackSlots(tr)
	h.target, h.targetStack = h.before, h.beforeStack
	order, at := a.pl.PlayOrder()
	q := a.pl.Queue()
	delta := 0
	switch action {
	case "pause", "resume":
	case "skip_next":
		delta = 1
	case "skip_prev":
		delta = -1
	case "jump":
		for pos, k := range order {
			if k == index {
				delta = pos - at
				break
			}
		}
	default:
		return
	}
	if delta != 0 {
		// For a direct adjacent skip, the old actual neighboring records
		// establish the expected decorative movement. A nonadjacent jump
		// has no inferred history and uses the live stack on acknowledgement.
		atSlot := func(pos int) spotify.Track {
			if i, ok := carouselIndex(q, order, pos); ok {
				return q[i]
			}
			if pos < 0 && pos >= -3 {
				return a.carouselProviderPrevious(tr)[-pos-1]
			}
			return spotify.Track{}
		}
		h.target = atSlot(at + delta)
		h.targetStack = jewelStack{}
		if delta == 1 || delta == -1 {
			for i, offset := range []int{-1, -2, 1, 2} {
				t := atSlot(at + delta + offset)
				if t.ID != "" && t.UID != "" {
					h.targetStack.present[i], h.targetStack.urls[i] = true, t.Album.PicURL
				}
			}
		}
	}
	s.jewelVisual = h
}

type jewelVisualFrame struct {
	scope    string
	stack    jewelStack
	updating bool
}

// This receives the actual current song at render time. A different
// positive occurrence, device/account or independently requested source
// invalidates the remembered visual data immediately. Missing metadata
// can only show it during the short transport window, marked Loading.
func (a *app) jewelPresentation(c *ui.Context, tr *spotify.Track) jewelVisualFrame {
	f := jewelVisualFrame{scope: a.activeCollectionURI(), stack: a.jewelStackSlots(tr)}
	s := a.connect
	if s == nil || tr == nil || s.jewelVisual.scope == "" {
		return f
	}
	h := &s.jewelVisual
	s.mu.RLock()
	device, observed := s.cluster.Active, s.cluster
	s.mu.RUnlock()
	user := ""
	if a.profile != nil {
		user = a.profile.UserID
	}
	compatible := func(t *spotify.Track) bool { return t.ID != "" && sameJewelTrack(t, tr) && jewelUIDCompatible(t, tr) }
	sameBefore, sameTarget := compatible(&h.before), compatible(&h.target)
	if device != h.device || user != h.user || s.lost || s.sourceChanging || !a.carouselProviderControlled() ||
		s.collectionSwitchURI != "" && s.collectionSwitchURI != h.scope ||
		!sameBefore && !sameTarget ||
		f.scope != "" && f.scope != h.scope && !connectCollectionFallback(f.scope, *tr) {
		*h = jewelVisualHold{}
		return f
	}
	// Once its bounded hold expires, do not claim the old collection from
	// a missing UID or incidental album. Wait for actual matching evidence
	// rather than oscillating between the stale album and collection name.
	confirmed := f.scope == h.scope && observed.Player.ContextURI == h.scope && previousOccurrence(observed.Track(), *tr)
	if !c.Now().Before(h.expires) {
		if confirmed || f.scope != "" && observed.Player.ContextURI == f.scope && previousOccurrence(observed.Track(), *tr) {
			*h = jewelVisualHold{}
		} else if f.scope == h.scope || connectCollectionFallback(f.scope, *tr) {
			f.scope = ""
		}
		return f
	}
	c.After(h.expires.Sub(c.Now()))
	remembered := h.beforeStack
	if !sameBefore && sameTarget {
		remembered = h.targetStack
	}
	f.updating = f.scope != h.scope || tr.UID == ""
	if !f.updating {
		// The actual source can have recovered before the queue/history does.
		for i := range f.stack.present {
			if remembered.present[i] && !f.stack.present[i] {
				f.updating = true
				break
			}
		}
	}
	if f.updating {
		f.scope = h.scope
		for i := range f.stack.present {
			if !f.stack.present[i] && remembered.present[i] {
				f.stack.present[i], f.stack.urls[i] = true, remembered.urls[i]
			}
		}
	}
	return f
}
