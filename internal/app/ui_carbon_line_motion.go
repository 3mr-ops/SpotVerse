package app

import (
	"image"
	"sync"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/lyrics"
)

const carbonMaskFPS = 60

const carbonCueSweep = 240 * time.Millisecond
const carbonCueReveal = 175 * time.Millisecond
const carbonSweepSteps = 32
const carbonSweepW, carbonSweepH = 384, 36

type carbonLineMotion struct {
	track   string
	index   int
	epoch   uint64
	enabled bool
	reveal  bool
}

// Animate into the next line only after an adjacent playback cue, not after a
// seek, paused refresh, track change or change to an accessibility preference.
func (m *carbonLineMotion) update(track string, cue int, sinceCue time.Duration, enabled bool) {
	if m.track != track || m.enabled != enabled || cue != m.index && (cue != m.index+1 || sinceCue < 0 || sinceCue > 85*time.Millisecond) {
		m.epoch++
		m.reveal = false
	} else if cue != m.index {
		m.reveal = enabled && cue > 0
	}
	m.track, m.index, m.enabled = track, cue, enabled
}

// Leave sung words alone. Without word timestamps, reserve at most the last
// fifth of the ordinary line cue; exceptionally short lines cut directly.
func carbonSweepWindow(line lyrics.Line, next time.Duration, rate float64) time.Duration {
	if next <= line.At {
		return 0
	}
	window := min(time.Duration(float64(carbonCueSweep)*rate), (next-line.At)/5)
	if len(line.Words) > 0 {
		last := line.Words[len(line.Words)-1]
		window = min(window, next-max(last.End, last.Start+50*time.Millisecond))
	}
	if window < time.Duration(90*float64(time.Millisecond)*rate) {
		return 0
	}
	return window
}

type carbonMaskPhase struct {
	phase    int
	progress float32
}

const (
	carbonIntoDots = iota
	carbonFadeDots
	carbonIntoSolid
)

func carbonMaskAt(pos, cue, next, lead time.Duration, rate float64, reveal bool) (carbonMaskPhase, bool) {
	if next > cue && lead > 0 && pos >= next-lead && pos < next {
		progress := float32(float64(pos-(next-lead)) / float64(lead))
		if progress < .53 {
			return carbonMaskPhase{carbonIntoDots, progress / .53}, true
		}
		return carbonMaskPhase{carbonFadeDots, (progress - .53) / .47}, true
	}
	revealSpan := time.Duration(float64(carbonCueReveal) * rate)
	if reveal && pos >= cue && pos < cue+revealSpan {
		return carbonMaskPhase{carbonIntoSolid, float32(float64(pos-cue) / float64(revealSpan))}, true
	}
	return carbonMaskPhase{}, false
}

// Distance is from the physical bottom-right corner, independent of the
// current writing direction. The soft front spans only the neighboring dots.
func carbonCornerCoverage(x, y, progress float32) float32 {
	d := .68*(1-x) + .32*(1-y)
	// Cross the nearly empty corners faster; leave more of each phase
	// for visible motion across the shaped letters. The endpoints stay fixed.
	progress += .42 * progress * (1 - progress) * (1 - 2*progress)
	return smoothWordRamp((progress*1.20-.10-d)/.20 + .5)
}

func carbonMaskOpacity(phase int, progress float32, x, y int) uint8 {
	sweep := carbonCornerCoverage(float32(x)/float32(carbonSweepW-1), float32(y)/float32(carbonSweepH-1), progress)
	// Keep small rounded islands of the actual glyphs. Do not send any
	// particles past a glyph or re-shape the language in another font.
	dx, dy := x%3-1, y%3-1
	var dotted float32 = 1
	if dx == 0 && dy == 0 {
		dotted = 0
	} else if dx == 0 || dy == 0 {
		dotted = .72
	}
	var alpha float32
	switch phase {
	case carbonIntoDots:
		alpha = dotted * sweep
	case carbonFadeDots:
		alpha = dotted + (1-dotted)*sweep
	case carbonIntoSolid:
		alpha = dotted * (1 - sweep)
	}
	return uint8(alpha*255 + .5)
}

// One lazy alpha-mask atlas, reused across themes, scales and lyric
// lines. Everything still uses the native multilingual glyph layout.
var carbonDiagonalMasks = sync.OnceValue(func() *ui.Bitmap {
	stride := carbonSweepSteps + 1
	atlas := image.NewRGBA(image.Rect(0, 0, carbonSweepW, carbonSweepH*stride*3))
	for phase := 0; phase < 3; phase++ {
		for f := 0; f <= carbonSweepSteps; f++ {
			frame := phase*stride + f
			for y := 0; y < carbonSweepH; y++ {
				for x := 0; x < carbonSweepW; x++ {
					a := carbonMaskOpacity(phase, float32(f)/carbonSweepSteps, x, y)
					atlas.Pix[(frame*carbonSweepH+y)*atlas.Stride+x*4+3] = 255 - a
				}
			}
		}
	}
	return ui.NewBitmap(atlas)
})

// Paint only while a sweep is visible. The view and audio timestamps do not
// tick at the display rate just to reposition a pre-rendered mask.
var carbonMaskWarmup sync.Once
var carbonReadyMask atomic.Pointer[ui.Bitmap]

func prepareCarbonDiagonal() {
	carbonMaskWarmup.Do(func() {
		go func() { carbonReadyMask.Store(carbonDiagonalMasks()) }()
	})
}

func carbonDiagonalFrame(mask carbonMaskPhase) (*ui.Bitmap, ui.Rect) {
	return carbonDiagonalMasks(), carbonDiagonalRegion(mask)
}

func carbonDiagonalRegion(mask carbonMaskPhase) ui.Rect {
	f := min(carbonSweepSteps, int(mask.progress*carbonSweepSteps+.5))
	y := float32((mask.phase*(carbonSweepSteps+1) + f) * carbonSweepH)
	return ui.Rect{Y: y, W: carbonSweepW, H: carbonSweepH}
}
