package player

import (
	"testing"
	"time"

	"vinyl/internal/spotify"
)

type momentTestOutput struct {
	sleepOutput
	at time.Duration
}

func (o *momentTestOutput) Seek(at time.Duration)   { o.at = at }
func (o *momentTestOutput) Duration() time.Duration { return 180 * time.Second }

func TestSeekTrackMomentNeverResumes(t *testing.T) {
	ch := make(chan func(), 4)
	p := New(func(fn func()) { ch <- fn })
	p.Cue([]spotify.Track{{ID: "Ab1", Duration: 180000}})
	out := &momentTestOutput{}
	p.AttachFixtureOutput(out)
	p.Control = func(action string, _ any) bool { t.Fatalf("moment called a Connect control: %s", action); return true }
	tr, epoch := p.track, p.LocalPlaybackEpoch()
	if !p.SeekTrackMoment(epoch, tr, 42*time.Second) {
		t.Fatal("valid local seek was refused")
	}
	p.playing = false // Stop while the asynchronous seek settles.
	select {
	case fn := <-ch:
		fn()
	case <-time.After(time.Second):
		t.Fatal("seek did not settle")
	}
	if out.at != 42*time.Second || out.play != 0 || p.playing {
		t.Fatal("seek resumed paused playback")
	}
	p.seeking = true
	gen := p.seekGen
	if !p.SeekTrackMoment(epoch, tr, 50*time.Second) || out.play != 0 || out.at != 50*time.Second ||
		p.seekGen != gen+1 || p.seeking {
		t.Fatal("paused jump did not cancel its older seek")
	}
	p.showsVideo = true
	p.lead = 6 * time.Second
	if !p.SeekTrackMoment(epoch, tr, 50*time.Second) || out.at != 56*time.Second {
		t.Fatal("did not preserve the song's timeline in video")
	}
	p.Cue([]spotify.Track{{ID: "Ab1", Duration: 180000}})
	if p.SeekTrackMoment(epoch, tr, 20*time.Second) {
		t.Fatal("stale track/session accepted")
	}
	tr, epoch = p.track, p.LocalPlaybackEpoch()
	if p.SeekTrackMoment(epoch, tr, 180*time.Second) || p.SeekTrackMoment(epoch, tr, -time.Second) {
		t.Fatal("invalid position accepted")
	}
	p.out = &remoteOutput{playing: true}
	if p.SeekTrackMoment(epoch, tr, 20*time.Second) {
		t.Fatal("remote seek accepted")
	}
}
