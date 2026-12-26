package text

import (
	"bytes"
	"math/rand"
	"testing"
)

func TestSpotVerseShadowScratchExact(t *testing.T) {
	r := rand.New(rand.NewSource(20261222))
	var scratch shadowScratch
	n := 0
	var previous bitmap
	var saved []byte
	check := func(b bitmap, sigma float32) {
		want, got := shadowLegacyBitmap(b, sigma), blurBitmapScratch(b, sigma, &scratch)
		if want.left != got.left || want.top != got.top || want.w != got.w || want.h != got.h || want.color != got.color || want.subpixel != got.subpixel || !bytes.Equal(want.pix, got.pix) {
			t.Fatalf("pixels differ: %dx%d color=%t subpixel=%t sigma=%g", b.w, b.h, b.color, b.subpixel, sigma)
		}
		if !bytes.Equal(previous.pix, saved) {
			t.Fatal("returned bitmap overwritten by successive blur")
		}
		previous, saved = got, append(saved[:0], got.pix...)
		if 4*(cap(scratch.cov)+cap(scratch.tmp)+cap(scratch.kernel)) > 512*1024 {
			t.Fatal("scratch exceeded 512 KiB")
		}
		n++
	}
	dims := [][2]int{{0, 0}, {1, 1}, {1, 9}, {7, 1}, {3, 5}, {12, 31}, {22, 38}, {48, 62}}
	fixtures := make([]bitmap, 0, len(dims)*3)
	for _, d := range dims {
		for kind := range 3 {
			fixtures = append(fixtures, shadowFixture(d[0], d[1], kind, r))
		}
	}
	// Deliberately change dimensions and color mode under one sigma, then
	// change the sigma, so reused stale temporary rows cannot be hidden.
	for i := range 193 {
		for _, j := range r.Perm(len(fixtures)) {
			check(fixtures[j], float32(i)/16)
		}
	}
	for _, sigma := range []float32{0.011, 0.07, 0.125, 2.51, 5.91, 16, 32, 64} {
		for kind := range 3 {
			check(shadowFixture(2, 3, kind, r), sigma)
		}
	}
	// A temporary oversized glyph must not increase retained capacity.
	check(shadowFixture(270, 270, 0, r), 3)
	check(fixtures[3], 3)
	t.Logf("%d exact successive bitmap comparisons", n)
}

func TestSpotVerseShadowScratchReleased(t *testing.T) {
	for name, release := range map[string]func(*System){
		"reuse":  (*System).Reuse,
		"idle":   (*System).ReleaseShaping,
		"forget": (*System).Forget,
		"close":  (*System).CloseEngine,
		"unusedFrames": func(s *System) {
			for range 61 {
				s.EndFrame()
			}
		},
	} {
		t.Run(name, func(t *testing.T) {
			s := newSystem()
			s.shadowScratch = &shadowScratch{cov: make([]float32, 8)}
			release(s)
			if s.shadowScratch != nil {
				t.Fatal("scratch retained")
			}
		})
	}
}

func BenchmarkSpotVerseShadowScratchABBA(b *testing.B) {
	for _, d := range []struct {
		name  string
		w, h  int
		sigma float32
	}{
		{"lyric22x38", 22, 38, 3}, {"lyric48x62", 48, 62, 6},
	} {
		b.Run(d.name, func(b *testing.B) {
			r := rand.New(rand.NewSource(20261222))
			glyphs := []bitmap{shadowFixture(d.w, d.h, 0, r), shadowFixture(d.w-5, d.h-11, 1, r), shadowFixture(d.w-2, d.h-5, 2, r)}
			for _, lane := range []struct {
				name  string
				reuse bool
			}{
				{"A-nil", false}, {"B-scratch", true}, {"B-scratch-repeat", true}, {"A-nil-repeat", false},
			} {
				b.Run(lane.name, func(b *testing.B) {
					var scratch *shadowScratch
					if lane.reuse {
						scratch = new(shadowScratch)
						shadowBenchSink = blurBitmapScratch(glyphs[0], d.sigma+1, scratch)
					}
					b.ReportAllocs()
					b.ResetTimer()
					for i := range b.N {
						// A few consecutive glyphs use one sigma per frame.
						sigma := d.sigma + float32((i/6)%17)/16
						shadowBenchSink = blurBitmapScratch(glyphs[i%len(glyphs)], sigma, scratch)
					}
				})
			}
		})
	}
}
