package app

import (
	"image"
	"sync"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/lyrics"
)

const carbonCueSweep = 240 * time.Millisecond
const carbonCueReveal = 175 * time.Millisecond
const carbonSweepSteps = 48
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
	carbonIntoSolid
	carbonMaskPhaseCount
)

func carbonMaskAt(pos, cue, next, lead time.Duration, rate float64, reveal bool) (carbonMaskPhase, bool) {
	if next > cue && lead > 0 && pos >= next-lead && pos < next {
		return carbonMaskPhase{carbonIntoDots, float32(float64(pos-(next-lead)) / float64(lead))}, true
	}
	revealSpan := time.Duration(float64(carbonCueReveal) * rate)
	if reveal && pos >= cue && pos < cue+revealSpan {
		return carbonMaskPhase{carbonIntoSolid, float32(float64(pos-cue) / float64(revealSpan))}, true
	}
	return carbonMaskPhase{}, false
}

// Distance is from the physical bottom-right corner independently of
// writing direction. Both soft edges travel the same diagonal together.
func carbonCornerCoverage(x, y, progress float32) float32 {
	d := .68*(1-x) + .32*(1-y)
	return smoothWordRamp((progress*1.22 - d) / .22)
}

func carbonMaskOpacity(phase int, progress float32, x, y int) uint8 {
	nx, ny := float32(x)/float32(carbonSweepW-1), float32(y)/float32(carbonSweepH-1)
	dx, dy := x%3-1, y%3-1
	var dot float32
	if dx == 0 && dy == 0 {
		dot = 1
	} else if dx == 0 || dy == 0 {
		dot = .28
	}
	var visible float32
	switch phase {
	case carbonIntoDots:
		// The leading edge exposes the white dot matte. The trailing edge
		// removes it while the leading edge is still working farther along
		// the line, so the wipe never resets to the starting corner.
		const trail = .29
		head := (1 + trail) * progress
		breakup := carbonCornerCoverage(nx, ny, head)
		fade := carbonCornerCoverage(nx, ny, head-trail)
		visible = (1 - (1-dot)*breakup) * (1 - fade)
	case carbonIntoSolid:
		// Start with a low-opacity dotted impression on the beat, then
		// restore the fill behind the same soft diagonal. No full dot flash.
		entrance := .22 + .78*smoothWordRamp(progress/.28)
		solid := carbonCornerCoverage(nx, ny, progress)
		visible = dot*entrance*(1-solid) + solid
	}
	return uint8(clamp01(1-visible)*255 + .5)
}

// One lazy alpha-mask atlas, reused across themes, scales and lyric
// lines. Everything still uses the native multilingual glyph layout.
var carbonDiagonalMasks = sync.OnceValue(func() *ui.Bitmap {
	stride := carbonSweepSteps + 1
	atlas := image.NewRGBA(image.Rect(0, 0, carbonSweepW, carbonSweepH*stride*carbonMaskPhaseCount))
	for phase := 0; phase < carbonMaskPhaseCount; phase++ {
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
