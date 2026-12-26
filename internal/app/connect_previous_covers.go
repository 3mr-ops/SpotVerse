package app

import "vinyl/internal/spotify"

// Occurrence equality is deliberately stronger than song identity. A repeated
// song can appear several times in the same context. Do not infer adjacency
// when the provider did not identify both occurrences.
func previousOccurrence(a, b spotify.Track) bool {
	return a.ID != "" && b.ID != "" && a.UID != "" && a.UID == b.UID && a.URI() == b.URI()
}

// Observe only confirmed, consecutive provider snapshots. A known direct
// successor or nearest explicit predecessor proves a forward step. When the
// server returns only one prev_track (or omits them), retain earlier confirmed
// occurrences from the same device/context. Never guess from collection order
// or append them to the live queue; unknown jumps and scope changes reset.
func observeConnectPrevious(old, now spotify.ConnectCluster, history [3]spotify.Track) [3]spotify.Track {
	result := now.PreviousThree()
	current, before := now.Track(), old.Track()
	if current.ID == "" || now.Active == "" || now.Active != old.Active || now.Player.ContextURI == "" || now.Player.ContextURI != old.Player.ContextURI {
		return result
	}
	var observed [3]spotify.Track
	switch {
	case previousOccurrence(before, current):
		observed = history
	default:
		forward := previousOccurrence(result[0], before)
		if !forward {
			queue := old.Queue()
			forward = len(queue) > 1 && previousOccurrence(queue[1], current)
		}
		if forward {
			observed = [3]spotify.Track{before, history[0], history[1]}
		} else {
			for i, prev := range history {
				if previousOccurrence(prev, current) {
					copy(observed[:], history[i+1:])
					break
				}
			}
		}
	}
	// The authoritative prefix may correct older observations. Extend only
	// if every supplied previous occurrence agrees with the observed path.
	i := 0
	for ; i < len(result) && result[i].ID != ""; i++ {
		if !previousOccurrence(result[i], observed[i]) {
			return result
		}
		if result[i].Album.PicURL == "" {
			result[i].Album.PicURL = observed[i].Album.PicURL
		}
	}
	copy(result[i:], observed[i:])
	return result
}
