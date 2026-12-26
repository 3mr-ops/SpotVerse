package app

import (
	"testing"
	"time"

	"vinyl/internal/spotify"
)

// A presentation change must not erase the still-pending packet rejection
// of a track/session change on the same worker. A genuinely new, timely
// packet is accepted immediately, including when it arrives with a mode change.
func TestSpectrumVisualBlockedPacketSurvivesModeChange(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	trackA, trackB := &spotify.Track{ID: "A"}, &spotify.Track{ID: "B"}
	owner := spectrumVisualOwner{meter: &spectrumMeter{}, track: trackA, epoch: 1, mode: "bars"}
	old := &spectrumSample{bands: [4]float32{.3, .4, .5, .6}, at: now}
	fresh := &spectrumSample{bands: [4]float32{.8, .7, .6, .5}, at: now.Add(20 * time.Millisecond)}
	var s spectrumVisualState
	s.observe(now, owner, old)
	owner.track = trackB
	if _, have, fast := s.observe(now, owner, old); have || fast || s.blocked != old {
		t.Fatal("same-meter track change did not block the earlier packet")
	}
	owner.mode = "mosaic"
	if _, have, fast := s.observe(now.Add(time.Millisecond), owner, old); have || fast || s.blocked != old {
		t.Fatal("mode change admitted the preceding track's packet")
	}
	owner.mode, owner.background = "bars", true
	if _, have, fast := s.observe(now.Add(2*time.Millisecond), owner, nil); have || fast || s.blocked != old {
		t.Fatal("mode change during missing input forgot the preceding packet")
	}
	if _, have, fast := s.observe(now.Add(3*time.Millisecond), owner, old); have || fast {
		t.Fatal("preceding packet reappeared after a missing input")
	}
	owner.mode, owner.background = "mosaic", false
	if v, have, fast := s.observe(fresh.at, owner, fresh); !have || fast || v != fresh.bands || s.blocked != nil {
		t.Fatal("fresh packet with mode change was incorrectly blocked or interpolated")
	}
	owner.epoch++
	if _, have, fast := s.observe(fresh.at, owner, fresh); have || fast {
		t.Fatal("replacement session reused a previous packet")
	}
	owner.mode = "bars"
	expired := fresh.at.Add(spectrumVisualFresh + time.Millisecond)
	if _, have, fast := s.observe(expired, owner, fresh); have || fast || s.blocked != nil || s.last != nil {
		t.Fatal("expired rejected packet was reused or retained indefinitely")
	}
	// A different worker is a new source; the former rejection cannot mask
	// a valid sample from it, even with the same envelope values.
	owner.meter = &spectrumMeter{}
	current := &spectrumSample{bands: fresh.bands, at: expired}
	if v, have, fast := s.observe(expired, owner, current); !have || fast || v != current.bands || s.blocked != nil {
		t.Fatal("new worker did not accept its first valid packet")
	}
}

// The actual main-window lifecycle cancels its worker and clears visual
// ownership for pause, concealment, reduced motion and leaving the view.
// This also exercises a blocked pointer rather than just a settled envelope.
func TestSpectrumVisualWorkerStopClearsBlocked(t *testing.T) {
	a := newTestApp()
	now := time.Unix(1_700_000_000, 0)
	meter, ctx := seedSpectrumMeter(a)
	owner := spectrumVisualOwner{meter: meter, track: &spotify.Track{ID: "old"}, epoch: 1, mode: "bars"}
	packet := &spectrumSample{bands: [4]float32{.3, .4, .5, .6}, at: now}
	a.spectrumVisual.observe(now, owner, packet)
	owner.track = &spotify.Track{ID: "next"}
	a.spectrumVisual.observe(now, owner, packet)
	if a.spectrumVisual.blocked != packet {
		t.Fatal("fixture did not establish a blocked packet")
	}
	a.syncSpectrum(false)
	if a.spectrum != nil || ctx.Err() == nil || a.spectrumVisual != (spectrumVisualState{}) {
		t.Fatal("worker cancellation left visual packet ownership or motion")
	}
}
