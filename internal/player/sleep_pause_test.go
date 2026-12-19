package player

import (
	"testing"
	"time"

	"vinyl/internal/spotify"
)

type sleepOutput struct {
	play, pause int
}

func (o *sleepOutput) Play()                 { o.play++ }
func (o *sleepOutput) Pause()                { o.pause++ }
func (*sleepOutput) Playing() bool           { return true }
func (*sleepOutput) Seek(time.Duration)      {}
func (*sleepOutput) Position() time.Duration { return time.Second }
func (*sleepOutput) Duration() time.Duration { return time.Minute }
func (*sleepOutput) OnEnd(func()) func()     { return func() {} }
func (*sleepOutput) SetVolume(float64)       {}
func (*sleepOutput) Close()                  {}

func TestPauseLocalAtSleepDeadline(t *testing.T) {
	p := New(func(func()) {})
	p.Cue([]spotify.Track{{ID: "sample", Name: "Sample"}})
	out := &sleepOutput{}
	p.AttachFixtureOutput(out)
	p.Control = func(string, any) bool { t.Fatal("sleep used the Connect controller"); return false }
	scope := p.LocalPlaybackEpoch()
	p.gen++ // Next track load in this same queue does not replace the session.
	p.seeking, p.awaiting = true, true
	seek := p.seekGen
	if !p.PauseLocalAtSleepDeadline(scope) || p.playing || p.awaiting || p.seeking ||
		p.seekGen != seek+1 || out.pause != 1 || out.play != 0 {
		t.Fatal("did not pause the same session and invalidate delayed resume paths")
	}
	p.ended()
	if out.pause != 1 || out.play != 0 || p.PauseLocalAtSleepDeadline(scope) {
		t.Fatal("an end event or duplicate expiration restarted paused playback")
	}
	p.out = nil
	p.playing, p.loading, p.waiting = true, true, true
	gen := p.gen
	p.pending = 40 * time.Second
	if !p.PauseLocalAtSleepDeadline(scope) || p.loading || p.waiting || p.playing ||
		p.gen != gen+1 || p.pending != 40*time.Second || p.track.ID != "sample" {
		t.Fatal("unresolved playback could restart or lost its saved position")
	}
	p.out = &remoteOutput{playing: true}
	p.playing = true
	if p.PauseLocalAtSleepDeadline(scope) || !p.playing {
		t.Fatal("timer can affect a remote player")
	}
}
