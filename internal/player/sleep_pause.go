package player

// LocalPlaybackEpoch identifies a listening session, not a track load.
// Automatic advancement, repeat, seek, and volume do not replace it.
func (p *Player) LocalPlaybackEpoch() uint64 { return p.localPlaybackEpoch }

// PauseLocalAtSleepDeadline performs a pause-only action against the same
// local session. Unlike TogglePlay, it can never start playback or call
// the Connect controller.
func (p *Player) PauseLocalAtSleepDeadline(epoch uint64) bool {
	if p.LocalPlaybackEpoch() != epoch || p.IsRemote() || p.track == nil || !p.playing {
		return false
	}
	p.playing = false
	p.awaiting = false // A pending radio feed may still fill the queue, not advance it.
	if p.out != nil {
		if p.seeking {
			p.seekGen++ // Discard the pending seek callback's possible Play().
			p.seeking = false
		}
		p.fade.attach(p.out, 0)
		p.out.Pause()
	} else {
		// Invalidate unresolved loads and retries while keeping the current
		// queue entry and pending position for a deliberate future Play.
		p.gen++
		p.loading, p.waiting = false, false
	}
	p.sync()
	return true
}
