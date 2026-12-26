package app

import (
	"time"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/spotify"
)

// The provider's current-first queue can be replaced by an incomplete
// acknowledgment of a skip (even a long, explicitly selected jump).
// Retain a small window of real, already observed playback-order records,
// separate from Player.Queue. An updating frame is presentation-only.
const carouselBridgeRadius = 6
const carouselBridgeSlots = 2*carouselBridgeRadius + 1
const carouselBridgeTimeout = 12 * time.Second

type carouselVisualSlot struct {
	track spotify.Track
	world int
}
type carouselVisualSnapshot struct {
	slots        [carouselBridgeSlots]carouselVisualSlot
	n            int
	current      int // world coordinate
	scope, label string
}
type carouselVisualMemory struct {
	connect                  *connectState
	device, user             string
	epoch                    uint64 // explicit source/ownership invalidation shared by rear-case observation
	verified, intent         carouselVisualSnapshot
	intentUntil, bridgeUntil time.Time
	shown                    carouselOccurrence
}
type carouselVisualFrame struct {
	snap  *carouselVisualSnapshot
	world int
}

func (f carouselVisualFrame) active() bool { return f.snap != nil }
func (s *carouselVisualSnapshot) at(world int) *spotify.Track {
	for i := range s.n {
		if s.slots[i].world == world {
			return &s.slots[i].track
		}
	}
	return nil
}
func (s *carouselVisualSnapshot) match(tr *spotify.Track, world int) bool {
	got := s.at(world)
	return got != nil && sameJewelTrack(got, tr) && jewelUIDCompatible(got, tr)
}
func (s *carouselVisualSnapshot) artURL(tr *spotify.Track) string {
	for i := range s.n {
		old := &s.slots[i].track
		if old.Album.PicURL != "" && previousOccurrence(*old, *tr) {
			return old.Album.PicURL
		}
	}
	return ""
}

// Capture only exact bounded slots from the real provider projection.
func carouselCaptureVisual(q []spotify.Track, order []int, at, basis, target int, previous *[3]spotify.Track, scope, label string) carouselVisualSnapshot {
	snap := carouselVisualSnapshot{current: target + basis, scope: scope, label: label}
	for pos := target - carouselBridgeRadius; pos <= target+carouselBridgeRadius; pos++ {
		_, _, track, ok := carouselSlot(q, order, pos, true, previous)
		if ok && track.ID != "" {
			snap.slots[snap.n] = carouselVisualSlot{track: *track, world: pos + basis}
			snap.n++
		}
	}
	return snap
}

// No interpretation of album membership can establish a playlist scope.
// Ownership, exact source and current occurrence must really be confirmed.
func (a *app) carouselVisualOwner() (s *connectState, device, user, scope string, epoch uint64, ok bool) {
	s = a.connect
	if s == nil || s.client == nil || s.lost || s.sourceChanging || !a.carouselProviderControlled() {
		return
	}
	if a.profile != nil {
		user = a.profile.UserID
	}
	if s.user != "" && s.user != user {
		return
	}
	s.mu.RLock()
	device = s.cluster.Active
	s.mu.RUnlock()
	if device == "" && s.ref != nil && !a.pl.IsRemote() {
		device = s.client.ID
	}
	if device == "" {
		return
	}
	scope = a.activeCollectionURI()
	// This monotonic epoch handles explicit play/real transfers even when an
	// intermediate event never gets a frame; it is not bumped by normal skips.
	epoch = s.jewelRearEpoch
	ok = true
	return
}

func (a *app) carouselVisualConfirmed(s *connectState, tr *spotify.Track, scope string) bool {
	if scope == "" || tr == nil || tr.UID == "" {
		return false
	}
	s.mu.RLock()
	clusterScope, uri, uid, blocked := s.clusterCollectionURI(), s.cluster.Player.Track.URI, s.cluster.Player.Track.UID, s.previousCoversBlocked
	s.mu.RUnlock()
	return !blocked && clusterScope == scope && uri == tr.URI() && uid == tr.UID &&
		(s.collectionSwitchURI == "" || s.collectionSwitchURI == scope)
}

// Called after the real stage reconciled its world coordinates. Capturing
// after a coherent frame (not after every painter tick) keeps the cache
// independent of fresh queue slices and allows a dock/automatic Next too.
func (a *app) carouselRememberVerified(tr *spotify.Track, q []spotify.Track, order []int, at int, changed bool) {
	motion := &a.coverCarousel
	s, device, user, scope, epoch, ok := a.carouselVisualOwner()
	if !ok || !a.carouselVisualConfirmed(s, tr, scope) {
		return
	}
	mem := motion.visual
	if mem == nil || mem.connect != s || mem.device != device || mem.user != user || mem.epoch != epoch || mem.verified.scope != scope {
		mem = &carouselVisualMemory{connect: s, device: device, user: user, epoch: epoch}
		motion.visual = mem
	}
	old := &mem.verified
	if old.n > 0 && !changed && old.current == at+motion.basis {
		return
	}
	prev := [3]spotify.Track{}
	if at == 0 {
		prev = a.carouselProviderPrevious(tr)
	}
	next := carouselCaptureVisual(q, order, at, motion.basis, at, &prev, scope, a.carouselContextForScope(tr, scope))
	for i := range next.n {
		track := &next.slots[i].track
		if track.Album.PicURL == "" {
			track.Album.PicURL = mem.intent.artURL(track)
			if track.Album.PicURL == "" {
				track.Album.PicURL = mem.verified.artURL(track)
			}
		}
	}
	mem.verified = next
	// Do not discard an outstanding intent simply on the old current's
	// heartbeat. Clear only when its selected occurrence was confirmed.
	if mem.intent.n > 0 && mem.intent.match(tr, mem.intent.current) {
		mem.intent = carouselVisualSnapshot{}
		mem.intentUntil = time.Time{}
	}
}

// A gesture intent provides exact occurrence evidence before an async jump.
// Its neighbor window is the old actual queue order, not claimed played
// history. It can only be displayed read-only if that target acknowledges.
func (a *app) carouselRememberIntent(pos int, track *spotify.Track) {
	motion := &a.coverCarousel
	mem := motion.visual
	if mem == nil || motion.visualReadOnly || track == nil || track.UID == "" {
		return
	}
	s, device, user, scope, epoch, ok := a.carouselVisualOwner()
	if !ok || mem.connect != s || mem.device != device || mem.user != user || mem.epoch != epoch || mem.verified.scope != scope ||
		!a.carouselVisualConfirmed(s, a.pl.Current(), scope) {
		return
	}
	q := a.pl.Queue()
	order, at := a.pl.PlayOrder()
	prev := [3]spotify.Track{}
	if at == 0 {
		prev = a.carouselProviderPrevious(a.pl.Current())
	}
	_, _, actual, found := carouselSlot(q, order, pos, true, &prev)
	if !found || !previousOccurrence(*actual, *track) {
		return
	}
	mem.intent = carouselCaptureVisual(q, order, at, motion.basis, pos, &prev, scope, mem.verified.label)
	mem.intentUntil = motion.visualClock.Add(carouselBridgeTimeout)
	mem.bridgeUntil = time.Time{}
	mem.shown = carouselOccurrence{}
	// Existing size-tier requests, only for the selected visible window.
	// No network/audio dependency or new fetch path; the cache semaphore
	// still limits active artwork loads. A warm cache does no work.
	if motion.tier > 0 && a.art != nil {
		for offset := -3; offset <= 3; offset++ {
			if tr := mem.intent.at(mem.intent.current + offset); tr != nil && tr.Album.PicURL != "" {
				a.art.getCover(tr.Album.PicURL, motion.tier, false)
			}
		}
	}
}

// Coherent scopes/occurrences supersede the remembered preview. Missing
// neighboring order, e.g. a current-only state or UID-less snapshot, is
// not an authoritative replacement of the prior real view.
func (a *app) carouselBridgeFrame(c *ui.Context, tr *spotify.Track, q []spotify.Track, order []int, at int) carouselVisualFrame {
	motion := &a.coverCarousel
	mem := motion.visual
	if mem == nil || tr == nil {
		return carouselVisualFrame{}
	}
	s, device, user, scope, epoch, ok := a.carouselVisualOwner()
	known := mem.verified.scope
	if !ok || mem.connect != s || mem.device != device || mem.user != user || mem.epoch != epoch || known == "" ||
		s.collectionSwitchURI != "" && s.collectionSwitchURI != known ||
		scope != "" && scope != known && !(jewelPlaylistContext(known) && connectCollectionFallback(scope, *tr)) {
		motion.visual = nil
		return carouselVisualFrame{}
	}
	snap, world := &mem.verified, mem.verified.current
	// First prefer the actual explicit target, preserving the release's real
	// world position even when the new provider array starts at zero.
	if c.Now().Before(mem.intentUntil) && mem.intent.n > 0 && mem.intent.match(tr, mem.intent.current) {
		snap, world = &mem.intent, mem.intent.current
	} else if !snap.match(tr, world) {
		// Without an explicit selection, only an observed adjacent occurrence
		// is evidence of a playback step. Reject ambiguous URI-only duplicates.
		found := false
		for _, delta := range []int{-1, 1} {
			candidate := snap.at(snap.current + delta)
			if candidate != nil && previousOccurrence(*candidate, *tr) {
				if found {
					motion.visual = nil
					return carouselVisualFrame{}
				}
				found = true
				world = snap.current + delta
			}
		}
		if !found {
			motion.visual = nil
			return carouselVisualFrame{}
		}
	}
	// A recovered exact current+source and real neighbor evidence replaces
	// the old projection, including legitimate shuffle/order changes.
	coherent := scope == known && a.carouselVisualConfirmed(s, tr, scope)
	if coherent {
		if i, found := carouselIndex(q, order, at); !found || !previousOccurrence(q[i], *tr) {
			coherent = false
		}
	}
	if coherent {
		if snap.at(world-1) != nil {
			if at > 0 {
				i, found := carouselIndex(q, order, at-1)
				coherent = found && q[i].UID != ""
			} else {
				prev := a.carouselProviderPrevious(tr)
				coherent = prev[0].ID != "" && prev[0].UID != ""
			}
		}
		if expected := snap.at(world + 1); coherent && expected != nil {
			i, found := carouselIndex(q, order, at+1)
			coherent = found && q[i].UID != ""
			if coherent {
				s.mu.RLock()
				raw := collectionURI(s.cluster.Player.ContextURI)
				s.mu.RUnlock()
				// A normalized collection label may be valid even though the
				// interim queue is still shuffled/truncated in the wrong order.
				// Require the real future occurrence while raw source is
				// incidental. An explicit matching source is authoritative
				// and may legitimately change its queue (e.g. shuffle).
				if raw != known && !previousOccurrence(*expected, q[i]) {
					coherent = false
				}
			}
		}
	}
	if coherent {
		// End the hold; the stage will re-capture the actual new order.
		mem.bridgeUntil = time.Time{}
		return carouselVisualFrame{}
	}
	// A pending selection from a coherent source is visual evidence, not a
	// license to keep asserting it indefinitely if the provider never recovers.
	occ := carouselOccurrenceOf(tr)
	if mem.bridgeUntil.IsZero() || mem.shown.id != occ.id {
		mem.bridgeUntil = c.Now().Add(carouselBridgeTimeout)
		mem.shown = occ
	}
	if !c.Now().Before(mem.bridgeUntil) {
		motion.visual = nil
		return carouselVisualFrame{}
	}
	c.After(mem.bridgeUntil.Sub(c.Now()))
	return carouselVisualFrame{snap: snap, world: world}
}

func (a *app) carouselPresentationArtURL(track *spotify.Track) string {
	if track.Album.PicURL != "" {
		return track.Album.PicURL
	}
	if mem := a.coverCarousel.visual; mem != nil {
		if url := mem.intent.artURL(track); url != "" {
			return url
		}
		return mem.verified.artURL(track)
	}
	return ""
}

// Read-only bridge uses exactly the stage's existing position channel and
// card keys. Never calls carouselChoose, mutates Player.Queue, or attaches
// input handlers whose indexes belong to the superseded provider array.
func (a *app) paintCarouselBridge(c *ui.Context, stage ui.Element, tr *spotify.Track, art *artwork, d deepGlassInk, width, side, dir float32, f carouselVisualFrame) {
	s := &a.coverCarousel
	s.visualReadOnly = true
	// The old slice identities are no longer useful for interaction.
	// Release them rather than retaining the entire prior provider array.
	s.first, s.orderFirst = nil, nil
	s.pressed, s.dragging, s.scrollDragging = false, false, false
	s.hoverOK = false
	target := float32(f.world)
	animation := carouselSlide
	if s.settling {
		animation = s.releaseMotion
	}
	priorGoal := s.anchor + s.basis
	if s.settling && s.releaseTrack != carouselNoRelease {
		priorGoal = s.releaseGoal + s.basis
	}
	if s.release {
		stage.Jump("position", s.releaseFrom+float32(s.basis))
		s.release = false
		s.settleEnd = c.Now().Add(animation.Duration)
	}
	s.releaseTrack = carouselNoRelease
	if priorGoal != f.world {
		s.settleEnd = c.Now().Add(animation.Duration)
	}
	s.anchor = f.world - s.basis
	center := stage.AnimateTo("position", target, animation)
	if !s.settleEnd.IsZero() {
		if left := s.settleEnd.Sub(c.Now()); left > 0 && !c.Preferences().ReduceMotion {
			c.After(left)
		} else {
			center = stage.Jump("position", target)
			s.settleEnd = time.Time{}
		}
	}
	if stage.Settled("position") {
		s.settling = false
	}
	s.center = center - float32(s.basis)
	if expected := f.snap.at(f.world); expected != nil {
		s.current = carouselOccurrenceOf(expected)
	}
	if s.memory == nil {
		s.memory = new(carouselPaintMemory)
	}
	mem := s.memory
	mem.epoch++
	tier := s.tier
	if tier == 0 {
		tier = 320
	}
	stage.Children(func() {
		for i := range f.snap.n {
			item := &f.snap.slots[i]
			offset := (float32(item.world) - center) * dir
			if carouselAbs(offset) >= 3.5 {
				continue
			}
			track := &item.track
			selected := item.world == f.world
			current := item.track
			bmp := (*ui.Bitmap)(nil)
			if selected && sameJewelTrack(track, tr) && jewelUIDCompatible(track, tr) && tr.Album.PicURL != "" {
				current.Album.PicURL = tr.Album.PicURL
				track = &current
				bmp = bitmap(art)
			}
			if bmp == nil && a.art != nil {
				bmp = bitmap(a.art.getCover(track.Album.PicURL, tier, false))
			}
			bmp, _ = mem.remember(item.world, track, bmp, selected)
			pos := item.world - s.basis
			a.carouselCard(c, track, bmp, d, width, side, offset, pos, -1, f.world-s.basis, tr.ID, !selected, false)
		}
	})
}
