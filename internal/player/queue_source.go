package player

import (
	"strings"

	"vinyl/internal/spotify"
)

// QueueSource describes where an occurrence in the local queue came from.
// Spotify's queue snapshots and older restored sessions do not expose this.
type QueueSource uint8

const (
	QueueSourceUnknown QueueSource = iota
	QueueSourceCollection
	QueueSourceManual
	QueueSourceSmartShuffle
)

func localCollectionQueue(uri string) bool {
	if uri == spotify.LikedURI {
		return true
	}
	for _, prefix := range []string{"spotify:playlist:", "spotify:album:"} {
		if id, ok := strings.CutPrefix(uri, prefix); ok {
			return strings.TrimSpace(id) != ""
		}
	}
	return false
}

func (p *Player) resetQueueSources(collection int) {
	p.DiscardQueueMoveUndo()
	p.queueCollectionLen = collection
	p.queueManual = nil
	p.smartShuffle = nil
}

func (p *Player) markManualQueue(index int) {
	p.DiscardQueueMoveUndo()
	if p.queueManual == nil {
		p.queueManual = make(map[int]bool)
	}
	p.queueManual[index] = true
	if p.smartShuffle != nil {
		delete(p.smartShuffle.suggestions, index)
	}
}

// QueueSourceAt takes an index in Queue(), not a track ID or play-order
// position. Shuffle and reorder never change the source of a slot.
func (p *Player) QueueSourceAt(index int) QueueSource {
	if index < 0 || index >= len(p.queue) || p.IsRemote() {
		return QueueSourceUnknown
	}
	if p.queueManual[index] {
		return QueueSourceManual
	}
	if p.smartShuffle != nil && p.smartShuffle.suggestions[index] {
		return QueueSourceSmartShuffle
	}
	if index < p.queueCollectionLen {
		return QueueSourceCollection
	}
	return QueueSourceUnknown
}
