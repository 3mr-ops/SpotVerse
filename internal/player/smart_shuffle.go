package player

import (
	"math/rand/v2"
	"slices"

	"vinyl/internal/spotify"
)

type smartShuffleMode struct {
	suggestions    map[int]bool // exact Queue indexes, not track IDs
	restoreShuffle bool
}

const smartShuffleLimit = 5

// SmartShuffleCandidates excludes queued songs, duplicates (including Spotify's
// relinked aliases), and unavailable or non-song results.
func SmartShuffleCandidates(queue, tracks []spotify.Track) []spotify.Track {
	known := make(map[string]bool, len(queue)+len(tracks))
	mark := func(tr spotify.Track) {
		known[tr.ID] = true
		if tr.LinkedFrom != "" {
			known[tr.LinkedFrom] = true
		}
	}
	for _, tr := range queue {
		mark(tr)
	}
	var out []spotify.Track
	for _, tr := range tracks {
		if tr.ID == "" || tr.Episode || !tr.Playable() || known[tr.ID] || tr.LinkedFrom != "" && known[tr.LinkedFrom] {
			continue
		}
		mark(tr)
		out = append(out, tr)
	}
	return out
}

// SmartShuffle mixes up to five recommendations into the local play order.
// Existing play history and explicitly queued tracks stay in their positions.
func (p *Player) SmartShuffle(tracks []spotify.Track) bool {
	if p.IsRemote() || p.smartShuffle != nil || p.feed != nil ||
		p.at < 0 || p.at >= len(p.order) || p.track == nil || p.track.Episode {
		return false
	}
	add := SmartShuffleCandidates(p.queue, tracks)
	if len(add) == 0 {
		return false
	}
	p.smartShuffle = &smartShuffleMode{suggestions: make(map[int]bool, smartShuffleLimit), restoreShuffle: p.shuffle}
	p.DiscardQueueMoveUndo()
	p.queueOrderVersion++
	if !p.shuffle {
		p.reorderSmartUpcoming(false)
		p.shuffle = true
	}
	at := p.at + 1
	for _, tr := range add[:min(len(add), smartShuffleLimit)] {
		// Interleave after three ordinary tracks, without jumping ahead
		// of explicitly queued tracks (even a long block of them).
		normal := 0
		for at < len(p.order) && (normal < 3 || p.queueManual[p.order[at]]) {
			if !p.queueManual[p.order[at]] {
				normal++
			}
			at++
		}
		index := len(p.queue)
		p.smartShuffle.suggestions[index] = true
		p.order = slices.Insert(p.order, at, index)
		p.queue = append(p.queue, tr)
		at++
	}
	p.sync()
	return true
}

// SmartShuffleActive reports whether this local queue is in Smart Shuffle mode.
func (p *Player) SmartShuffleActive() bool {
	return p.smartShuffle != nil && p.shuffle && !p.IsRemote()
}

// StopSmartShuffle removes recommendations and returns to the preceding
// shuffle mode. The song that's playing does not restart or disappear.
func (p *Player) StopSmartShuffle() bool {
	if !p.SmartShuffleActive() {
		return false
	}
	p.stopSmartShuffle(p.smartShuffle.restoreShuffle)
	return true
}

func (p *Player) stopSmartShuffle(shuffle bool) {
	p.DiscardQueueMoveUndo()
	p.queueOrderVersion++
	mode := p.smartShuffle
	p.smartShuffle, p.shuffle = nil, shuffle
	// Prune the generated occurrences, except the current one. Played real
	// tracks and a recommendation explicitly moved to Play Next survive.
	current := p.order[p.at]
	renumber := make([]int, len(p.queue))
	tracks := make([]spotify.Track, 0, len(p.queue))
	for i, tr := range p.queue {
		renumber[i] = -1
		if i == current || !mode.suggestions[i] {
			renumber[i] = len(tracks)
			tracks = append(tracks, tr)
		}
	}
	newAt := p.at
	order := make([]int, 0, len(tracks))
	for i, index := range p.order {
		if i == p.at {
			newAt = len(order)
		}
		if mapped := renumber[index]; mapped >= 0 {
			order = append(order, mapped)
		}
	}
	manual := p.queueManual
	p.queueManual = nil
	for old := range manual {
		if index := renumber[old]; index >= 0 {
			if p.queueManual == nil {
				p.queueManual = make(map[int]bool, len(manual))
			}
			p.queueManual[index] = true
		}
	}
	p.queue, p.order, p.at = tracks, order, newAt
	if !shuffle {
		p.reorderSmartUpcoming(true)
	}
	p.sync()
}

// Non-manual upcoming tracks occupy the same slots when shuffled or restored.
func (p *Player) reorderSmartUpcoming(restore bool) {
	var slots []int
	for i, index := range p.order[p.at+1:] {
		if !p.queueManual[index] {
			slots = append(slots, p.at+1+i)
		}
	}
	if restore {
		tracks := make([]int, len(slots))
		for i, slot := range slots {
			tracks[i] = p.order[slot]
		}
		slices.Sort(tracks)
		for i, slot := range slots {
			p.order[slot] = tracks[i]
		}
	} else {
		rand.Shuffle(len(slots), func(i, j int) {
			p.order[slots[i]], p.order[slots[j]] = p.order[slots[j]], p.order[slots[i]]
		})
	}
}

// SmartShuffleSession is the optional local mode state in a saved queue.
type SmartShuffleSession struct {
	Suggestions    []int `json:"suggestions,omitempty"`
	Manual         []int `json:"manual,omitempty"` // explicit picks retain priority when the mode is turned off after restore
	RestoreShuffle bool  `json:"restore_shuffle,omitempty"`
}

func (p *Player) smartShuffleSession() *SmartShuffleSession {
	if !p.SmartShuffleActive() {
		return nil
	}
	m := p.smartShuffle
	state := &SmartShuffleSession{RestoreShuffle: m.restoreShuffle}
	for index := range m.suggestions {
		state.Suggestions = append(state.Suggestions, index)
	}
	for index := range p.queueManual {
		state.Manual = append(state.Manual, index)
	}
	slices.Sort(state.Suggestions)
	slices.Sort(state.Manual)
	return state
}

func (p *Player) restoreSmartShuffle(s *SmartShuffleSession) {
	if s == nil || !p.shuffle || len(s.Suggestions) > smartShuffleLimit {
		return
	}
	m := &smartShuffleMode{make(map[int]bool, len(s.Suggestions)), s.RestoreShuffle}
	for _, index := range s.Suggestions {
		if index < 0 || index >= len(p.queue) || m.suggestions[index] {
			return
		}
		m.suggestions[index] = true
	}
	// Older Smart Shuffle sessions have no manual indices. Optional
	// indices from newer sessions restore only valid non-generated picks;
	// malformed metadata must never promote a generated suggestion.
	if len(s.Manual) <= len(p.queue) {
		for _, index := range s.Manual {
			if index < 0 || index >= len(p.queue) || m.suggestions[index] {
				continue
			}
			if p.queueManual == nil {
				p.queueManual = make(map[int]bool)
			}
			p.queueManual[index] = true
		}
	}
	p.smartShuffle = m
}
