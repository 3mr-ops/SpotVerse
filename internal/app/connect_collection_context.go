package app

import (
	"strings"
	"time"

	"vinyl/internal/spotify"
)

// A provider can briefly report the playing song's album (or no context)
// while preserving its playlist occurrence. A URI or album match alone
// cannot establish continuity; require the same occurrence or a confirmed
// adjacent step, and reject conflicting adjacent queue evidence.
func connectCollectionFallback(uri string, track spotify.Track) bool {
	return uri == "" || (strings.HasPrefix(uri, "spotify:album:") && uri == track.Album.ID)
}

func connectContextContinuation(before, after spotify.ConnectCluster) bool {
	if before.Active == "" || before.Active != after.Active {
		return false
	}
	old, now := before.Track(), after.Track()
	oldQueue, newQueue := before.Queue(), after.Queue()
	oldPrev, newPrev := before.PreviousThree(), after.PreviousThree()
	agrees := func(a, b spotify.Track) bool {
		return a.ID == "" || b.ID == "" || a.UID == "" || b.UID == "" || previousOccurrence(a, b)
	}
	at := func(q []spotify.Track, i int) spotify.Track {
		if i < len(q) {
			return q[i]
		}
		return spotify.Track{}
	}
	switch {
	case previousOccurrence(old, now):
		return agrees(at(oldQueue, 1), at(newQueue, 1)) && agrees(oldPrev[0], newPrev[0])
	case previousOccurrence(at(oldQueue, 1), now):
		return agrees(old, newPrev[0]) && agrees(at(oldQueue, 2), at(newQueue, 1))
	case previousOccurrence(oldPrev[0], now):
		return agrees(old, at(newQueue, 1)) && agrees(oldPrev[1], newPrev[0])
	}
	return false
}

// Only the observed collection is normalized, not the queue Spotify gave
// us or the commands sent back to it. All reads of this field use state.mu.
func observedClusterCollection(old spotify.ConnectCluster, prior string, next spotify.ConnectCluster, explicit bool) string {
	raw := collectionURI(next.Player.ContextURI)
	if !explicit && jewelPlaylistContext(prior) && connectCollectionFallback(raw, next.Track()) && connectContextContinuation(old, next) {
		return prior
	}
	return raw
}

func (s *connectState) clusterCollectionURI() string {
	if s.clusterCollectionKnown {
		return s.clusterCollection
	}
	return collectionURI(s.cluster.Player.ContextURI)
}

// The local playback machine doesn't carry playlist occurrence UIDs.
// Preserve a previous source through a machine update only for the same
// state/explicit advance, or a requested transport whose exact target was
// present in the last observed provider queue. A new play never inherits it.
type connectCollectionTarget struct {
	track   spotify.Track
	scope   string
	expires time.Time
}

func (a *app) rememberCollectionTransport(action string, index int) {
	s := a.connect
	if s == nil {
		return
	}
	switch action {
	case "pause", "resume", "skip_next", "skip_prev", "jump":
	default:
		return
	}
	a.captureJewelVisualHold(action, index)
	s.transportGeneration++
	a.jewelRememberRearIntent(action, index)
	s.collectionTarget = connectCollectionTarget{}
	if s.ref == nil || s.lost || a.pl.IsRemote() || s.sourceChanging {
		return
	}
	s.mu.RLock()
	cluster, scope := s.cluster, s.clusterCollectionURI()
	s.mu.RUnlock()
	if s.client == nil || cluster.Active != s.client.ID || !jewelPlaylistContext(scope) || a.pl.Current() == nil || !previousOccurrence(cluster.Track(), *a.pl.Current()) {
		return
	}
	var tr spotify.Track
	q := cluster.Queue()
	switch action {
	case "pause", "resume":
		tr = cluster.Track()
	case "skip_next":
		if len(q) > 1 {
			tr = q[1]
		}
	case "skip_prev":
		tr = cluster.PreviousThree()[0]
	case "jump":
		if queue := a.pl.Queue(); index >= 0 && index < len(queue) {
			tr = queue[index]
		}
	}
	if tr.UID != "" && tr.ID != "" {
		s.collectionTarget = connectCollectionTarget{track: tr, scope: scope, expires: time.Now().Add(10 * time.Second)}
	}
}

// The same confirmed playlist source is available even if a newer
// machine is delivered before its matching cluster. The machine is not a
// separate collection selection for a same-state pause or known advance.
func (a *app) connectMachineCollection(next spotify.ConnectMachine, ref *spotify.ConnectRef) (string, bool) {
	s := a.connect
	raw := collectionURI(next.Attributes.ContextURI)
	if s == nil || ref == nil || s.sourceChanging || s.ref == nil || s.lost || s.client == nil || a.pl.IsRemote() {
		return "", false
	}
	s.mu.RLock()
	cluster, scope := s.cluster, s.clusterCollectionURI()
	s.mu.RUnlock()
	if cluster.Active != s.client.ID || !jewelPlaylistContext(scope) ||
		(s.collectionSwitchURI != "" && s.collectionSwitchURI != scope) ||
		(s.user != "" && (a.profile == nil || a.profile.UserID != s.user)) {
		return "", false
	}
	track, err := next.Track(ref.Index)
	if err != nil || !connectCollectionFallback(raw, track) {
		return "", false
	}
	if s.machine.ID != "" && s.machine.ID == next.ID && s.ref.Index >= 0 && s.ref.Index < len(s.machine.States) && ref.Index >= 0 && ref.Index < len(next.States) {
		old := s.machine.States[s.ref.Index]
		if old.ID != "" && old.ID == next.States[ref.Index].ID &&
			a.pl.Current() != nil && sameJewelTrack(a.pl.Current(), &track) &&
			previousOccurrence(cluster.Track(), *a.pl.Current()) {
			return scope, true
		}
		if old.Transitions.Advance != nil && old.Transitions.Advance.Index == ref.Index && ref.Index < len(s.machine.States) && s.machine.States[ref.Index].ID == next.States[ref.Index].ID {
			return scope, true
		}
	}
	t := s.collectionTarget
	if t.scope == scope && t.track.UID != "" && time.Now().Before(t.expires) && sameJewelTrack(&track, &t.track) {
		return scope, true
	}
	return "", false
}
