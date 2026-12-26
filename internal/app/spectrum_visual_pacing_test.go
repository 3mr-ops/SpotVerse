package app

import (
	"bytes"
	"fmt"
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/spotify"
)

func TestSpectrumVisualInterpolation(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	owner := spectrumVisualOwner{meter: &spectrumMeter{}, track: &spotify.Track{ID: "A"}, epoch: 1, mode: "bars"}
	var s spectrumVisualState
	first := &spectrumSample{bands: [4]float32{.1, .9, .4, .7}, at: now}
	next := &spectrumSample{bands: [4]float32{.9, .1, .4, .2}, at: now.Add(20 * time.Millisecond)}
	bands, have, fast := s.observe(now, owner, first)
	if !have || fast || bands != first.bands {
		t.Fatal("first observed envelope must appear without fabricated entrance")
	}
	bands, _, fast = s.observe(now.Add(20*time.Millisecond), owner, next)
	if !fast || bands != first.bands {
		t.Fatal("retarget must start from displayed envelope, not jump")
	}
	bands, _, _ = s.observe(now.Add(30*time.Millisecond), owner, next)
	for i, v := range bands {
		want := first.bands[i] + (next.bands[i]-first.bands[i])*.5
		if math.Abs(float64(v-want)) > 1e-6 {
			t.Fatalf("band %d halfway=%v want %v", i, v, want)
		}
	}
	same := &spectrumSample{bands: next.bands, at: now.Add(35 * time.Millisecond)}
	start := s.started
	s.observe(now.Add(35*time.Millisecond), owner, same)
	if s.started != start {
		t.Fatal("new packet with unchanged values restarted interpolation")
	}
	if v, _, _ := s.observe(now.Add(40*time.Millisecond), owner, same); v != next.bands {
		t.Fatal("target not reached after 20ms")
	}
	if v, _, f := s.observe(now.Add(60*time.Millisecond), owner, same); v != next.bands || f {
		t.Fatal("settled envelope retained fast cadence")
	}
	for i := range 10 {
		when := now.Add(time.Duration(100+i*20) * time.Millisecond)
		unchanged := &spectrumSample{bands: next.bands, at: when}
		if v, _, f := s.observe(when, owner, unchanged); v != next.bands || f {
			t.Fatal("steady real audio sample created invented movement")
		}
	}
	// Retarget during a ramp, from its actual displayed value, and never overshoot.
	rev := &spectrumSample{bands: first.bands, at: now.Add(500 * time.Millisecond)}
	s.observe(rev.at, owner, rev)
	midpoint := s.bandsAt(rev.at.Add(10 * time.Millisecond))
	third := &spectrumSample{bands: [4]float32{.2, .3, .2, .3}, at: rev.at.Add(10 * time.Millisecond)}
	if v, _, _ := s.observe(third.at, owner, third); v != midpoint {
		t.Fatal("retarget did not retain continuous displayed value")
	}
	for i := 0; i <= 20; i++ {
		v := s.bandsAt(third.at.Add(time.Duration(i) * time.Millisecond))
		for j, x := range v {
			if x < min(midpoint[j], third.bands[j])-1e-6 || x > max(midpoint[j], third.bands[j])+1e-6 {
				t.Fatal("invented overshoot")
			}
		}
	}
	if v, _, f := s.observe(now.Add(time.Second), owner, third); v != third.bands || f {
		t.Fatal("stale packet held an active ramp")
	}
}

func TestSpectrumVisualOwnerResets(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	owner := spectrumVisualOwner{meter: &spectrumMeter{}, track: &spotify.Track{ID: "one"}, epoch: 1, mode: "bars"}
	first := &spectrumSample{bands: [4]float32{.3, .5, .7, .9}, at: now}
	var s spectrumVisualState
	if _, h, _ := s.observe(now, owner, nil); h {
		t.Fatal("missing packet displayed data")
	}
	if _, h, _ := s.observe(now, owner, first); !h {
		t.Fatal("first packet unavailable")
	}
	sampleAfter := &spectrumSample{bands: [4]float32{.8, .4, .3, .1}, at: now.Add(20 * time.Millisecond)}
	s.observe(sampleAfter.at, owner, sampleAfter)
	owner.track = &spotify.Track{ID: "two"}
	if _, h, f := s.observe(sampleAfter.at, owner, sampleAfter); h || f {
		t.Fatal("new track reused prior packet")
	}
	if _, h, _ := s.observe(sampleAfter.at.Add(time.Millisecond), owner, sampleAfter); h {
		t.Fatal("blocked prior sample reappeared")
	}
	fresh := &spectrumSample{bands: [4]float32{.17, .23, .62, .34}, at: now.Add(40 * time.Millisecond)}
	if v, h, f := s.observe(fresh.at, owner, fresh); !h || f || v != fresh.bands {
		t.Fatal("new track did not start at fresh observed packet")
	}
	owner.epoch++
	if _, h, _ := s.observe(fresh.at, owner, fresh); h {
		t.Fatal("replacement session reused packet")
	}
	owner.meter = &spectrumMeter{}
	if _, h, _ := s.observe(fresh.at, owner, nil); h {
		t.Fatal("replacement worker inherited visual state")
	}
	if v, h, f := s.observe(fresh.at, owner, fresh); v != fresh.bands || !h || f {
		t.Fatal("new worker first actual sample not respected")
	}
	owner.mode = "mosaic"
	owner.background = true
	if v, h, f := s.observe(fresh.at, owner, fresh); v != fresh.bands || !h || f {
		t.Fatal("new visual inherited active interpolation")
	}
	s.reset()
	if _, h, f := s.observe(now.Add(time.Second), owner, fresh); h || f {
		t.Fatal("stale packet seeded reactivated owner")
	}
}

// A deterministic stream of real envelope values at the original 20ms
// capture cadence; compare the old raw-input rendering to the interpolated
// rendering and measure actual successive ROI changes (not only callbacks).
func TestSpectrumVisualPacing(t *testing.T) {
	for _, tc := range []struct{ hz, want int }{{60, 60}, {90, 90}, {120, 120}, {180, 90}} {
		for _, mode := range []string{"bars", "mosaic"} {
			t.Run(fmt.Sprintf("%s-%dHz", mode, tc.hz), func(t *testing.T) {
				start := time.Unix(1_700_000_000, 0)
				owner := spectrumVisualOwner{meter: &spectrumMeter{}, track: &spotify.Track{ID: "fixture"}, epoch: 1, mode: mode}
				var s spectrumVisualState
				sample := func(i int) *spectrumSample {
					n := i % 10
					if n > 5 {
						n = 10 - n
					}
					x := float32(n) * .14
					return &spectrumSample{bands: [4]float32{.15 + x, .9 - x, .2 + x, .85 - x}, at: start.Add(time.Duration(i) * spectrumVisualInterval)}
				}
				packet := sample(0)
				packets := 0
				builds, paints := 0, 0
				newer := ui.NewTesterWith(func(c *ui.Context) {
					builds++
					ui.Box(c).Fill().Draw(func(p *ui.Painter, r ui.Rect) { paints++; s.paint(p, r, white, owner, packet) })
				}, 240, 180, ui.TesterOptions{Dark: true, RefreshHz: float32(tc.hz), Now: start})
				raw := ui.NewTesterWith(func(c *ui.Context) {
					ui.Box(c).Fill().Draw(func(p *ui.Painter, r ui.Rect) {
						drawSpectrumBands(p, r, white, mode, false, packet.bands)
						p.AnimationFrameRate(spectrumVisualFPS)
					})
				}, 240, 180, ui.TesterOptions{Dark: true, RefreshHz: float32(tc.hz), Now: start})
				step := time.Second / time.Duration(tc.hz)
				elapsed := time.Duration(0)
				advance := func() {
					elapsed += step
					i := int(elapsed / spectrumVisualInterval)
					if i > packets {
						packets = i
						packet = sample(i)
					}
					newer.Advance(step)
					raw.Advance(step)
				}
				for range tc.hz / 2 {
					advance()
				}
				p0, b0, k0 := paints, builds, packets
				prev, rawPrev := bytes.Clone(newer.Image().Pix), bytes.Clone(raw.Image().Pix)
				changed, rawChanged := 0, 0
				for range tc.hz {
					advance()
					if !bytes.Equal(prev, newer.Image().Pix) {
						changed++
						copy(prev, newer.Image().Pix)
					}
					if !bytes.Equal(rawPrev, raw.Image().Pix) {
						rawChanged++
						copy(rawPrev, raw.Image().Pix)
					}
				}
				t.Logf("%s %d Hz: %d captured inputs, %d scheduled frames, %d changing ROI vs %d raw-sample ROI changes", mode, tc.hz, packets-k0, paints-p0, changed, rawChanged)
				if n := paints - p0; n < tc.want-1 || n > tc.want+1 || builds != b0 || packets-k0 < 49 || packets-k0 > 51 {
					t.Fatal("unexpected visual cadence, rebuilding, or input rate")
				}
				if mode == "bars" && (changed <= rawChanged || changed < tc.want*85/100) {
					t.Fatal("interpolation did not create smooth observed bar movement")
				}
				if mode == "mosaic" && (changed < rawChanged || changed > paints-p0) {
					t.Fatal("mosaic interpolation regressed its quantized movement")
				}
				// Freeze incoming values and let the existing ramp finish. Continued
				// input packets are still observed, but pixels stay constant and UI
				// no longer schedules the active refresh rate.
				frozen := packet.bands
				idleTick := func() {
					elapsed += step
					i := int(elapsed / spectrumVisualInterval)
					if i > packets {
						packets = i
						packet = &spectrumSample{bands: frozen, at: start.Add(time.Duration(i) * spectrumVisualInterval)}
					}
					newer.Advance(step)
				}
				for range tc.hz / 5 {
					idleTick()
				}
				still := bytes.Clone(newer.Image().Pix)
				p0 = paints
				for range tc.hz {
					idleTick()
					if !bytes.Equal(still, newer.Image().Pix) {
						t.Fatal("constant packet values altered settled pixels")
					}
				}
				t.Logf("%s %d Hz: stable UI polls=%d in one second; changed ROI=0", mode, tc.hz, paints-p0)
				if n := paints - p0; n > 50 || n < 1 {
					t.Fatalf("constant input poll count=%d, want lower than active refresh", n)
				}
			})
		}
	}
}
