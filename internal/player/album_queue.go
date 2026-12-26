package player

import "vinyl/internal/spotify"

// AppendLocalTracks appends a set of songs to an existing, locally owned
// queue in album order, without touching playback, history or shuffle. Use
// the provider's append commands instead if Connect owns the queue.
func (p *Player) AppendLocalTracks(tracks []spotify.Track) bool {
	if p.IsRemote() || p.at < 0 || p.at >= len(p.order) {
		return false
	}
	seen := make(map[string]bool, len(p.queue)+len(tracks))
	for _, tr := range p.queue {
		seen[tr.ID] = true
	}
	added := false
	for _, tr := range tracks {
		if tr.ID == "" || seen[tr.ID] || !tr.Playable() {
			continue
		}
		seen[tr.ID] = true
		p.markManualQueue(len(p.queue))
		p.order = append(p.order, len(p.queue))
		p.queue = append(p.queue, tr)
		added = true
	}
	if added {
		p.sync()
	}
	return added
}
