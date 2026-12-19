package player

import (
	"time"

	"vinyl/internal/spotify"
)

// TrackMomentDuration is the playable interval on the song's timeline,
// independent of the current seek target or of a music video's offset.
func (p *Player) TrackMomentDuration() time.Duration {
	if p.track == nil || p.IsRemote() {
		return 0
	}
	d := p.track.Length()
	if p.out != nil && p.out.Duration() > 0 {
		mediaEnd := p.out.Duration()
		if p.showsVideo {
			mediaEnd -= p.VideoLead()
		}
		if d <= 0 {
			d = mediaEnd
		} else {
			d = min(d, mediaEnd)
		}
	}
	return max(0, d)
}

// SeekTrackMoment jumps only on this exact local track and playback session.
// A moment is on the song timeline; an active music video may be offset.
func (p *Player) SeekTrackMoment(epoch uint64, track *spotify.Track, at time.Duration) bool {
	if track == nil || p.track != track || p.LocalPlaybackEpoch() != epoch || p.IsRemote() ||
		at < 0 || at >= p.TrackMomentDuration() {
		return false
	}
	if p.showsVideo {
		at += p.VideoLead()
		if at < 0 || p.out == nil || at >= p.out.Duration() {
			return false
		}
	}
	if p.playing || p.out == nil {
		p.seekLocal(at, true)
		return true
	}

	// A user pause may still be fading out, or an earlier seek may be in
	// flight. A bookmark jump must not let either make the output play.
	if p.seeking {
		p.seekGen++
		p.seeking = false
	}
	if p.out.Playing() {
		p.fade.attach(p.out, 0)
		p.out.Pause()
	}
	p.out.Seek(at)
	p.sync()
	return true
}
