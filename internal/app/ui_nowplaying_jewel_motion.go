package app

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/spotify"
)

const jewelDissolve = 240 * time.Millisecond
const jewelWaitForArt = 1200 * time.Millisecond

const (
	jewelSpinStart   = 4 * time.Second
	jewelSpinEnd     = 6 * time.Second
	jewelSpinMinimum = .20
	jewelSpinSettle  = 180 * time.Millisecond
)

// Normal rhythm is an eight-second revolution. Ease to a slow crawl at
// both ends of a song, adapting the windows for very short tracks.
func jewelSpinTarget(position, duration time.Duration) float64 {
	if duration <= 0 {
		return 1
	}
	position = max(0, min(position, duration))
	start := min(jewelSpinStart, duration/2)
	end := min(jewelSpinEnd, duration-start)
	if start <= 0 || end <= 0 {
		return 1
	}
	t := min(1, float64(position)/float64(start), float64(duration-position)/float64(end))
	eased := t * t * (3 - 2*t)
	return jewelSpinMinimum + (1-jewelSpinMinimum)*eased
}

// A small physical disc does not need the separate 4096px active-original
// download/decode on cold open. Preserve a matching already-loaded
// original, otherwise get a screen-sized bounded actual cover. The hover
// path only starts ordinary cache work; it never schedules idle painting.
func (a *app) jewelNowPlayingCover(c *ui.Context, tr *spotify.Track, w, h float32, prewarm bool) *artwork {
	if a.art == nil || tr == nil || tr.Album.PicURL == "" {
		return nil
	}
	source := tr.Album.PicURL
	if a.art.original.source == source && bitmap(a.art.original.cover) != nil {
		return a.art.original.cover
	}
	if !prewarm && a.art.original.source != "" && a.art.original.source != source {
		a.art.nowPlayingOriginal("")
	}
	px := min(1024, artPixels(jewelCaseLayout(w, h).side*.91, c.PixelScale()))
	cached := a.homePreviewCover(source, min(px, 640))
	if bmp := bitmap(cached); bmp != nil {
		x, y := bmp.Size()
		if min(x, y) >= px {
			cached.used = a.art.now()
			return cached
		}
	}
	// Preserve a previously decoded normal backdrop's bitmap rather than
	// refetching the same pixels merely because it has a backdrop key.
	if px > 640 {
		if sharp := a.art.getOriginalCover(source, px, false); bitmap(sharp) != nil {
			return sharp
		}
		if bmp := bitmap(cached); bmp != nil {
			x, y := bmp.Size()
			if min(x, y) >= 640 {
				cached.used = a.art.now()
				return cached
			}
		}
	}
	if sharp := a.art.getCover(source, min(px, 640), false); sharp != nil {
		if bitmap(sharp) != nil || cached == nil {
			return sharp
		}
	}
	return cached
}

// Clear acrylic and the CD's reflective silver layer are optically
// neutral. Actual album art provides adjacent printed color; avoiding
// current-cover tint in their material key prevents four unnecessary
// neighbor and reflection texture rebuilds on every song change.
var jewelNeutralMaterial = jewelCaseColors(ui.Hex("#536578"), ui.Preferences{})

func jewelPrismTones(d jewelTones) jewelTones {
	if d.solid {
		return d
	}
	return jewelNeutralMaterial
}

// Retain only the five visible, screen-sized prints. On a skip a print
// frequently changes role (main disc -> top left, bottom right -> main).
// Reuse it by actual cover URL even when the new slot requests a different
// rendition. Never carry the previous occupant's art into an unrelated slot.
type jewelPrint struct {
	source string
	bmp    *ui.Bitmap
}
type jewelVisiblePrints [5]jewelPrint

func (s *jewelVisiblePrints) handoff(source string, current *artwork, stack *jewelStack) *artwork {
	var next jewelVisiblePrints
	reuse := func(i int, url string, bmp *ui.Bitmap) *ui.Bitmap {
		if url == "" {
			return nil
		}
		if bmp == nil {
			for _, old := range *s {
				if old.source == url && old.bmp != nil {
					bmp = old.bmp
					break
				}
			}
		}
		if bmp != nil {
			w, h := bmp.Size()
			if max(w, h) <= 1024 {
				next[i] = jewelPrint{url, bmp}
			}
		}
		return bmp
	}
	if bmp := reuse(4, source, bitmap(current)); bmp != nil && bmp != bitmap(current) {
		current = &artwork{bmp: bmp}
	}
	for i := range stack.bitmaps {
		stack.bitmaps[i] = reuse(i, stack.urls[i], stack.bitmaps[i])
	}
	*s = next
	return current
}

type jewelDiscMotion struct {
	current, previous            coverFaceRaster
	shown, old                   *ui.Bitmap
	source                       string
	waitingAt, changedAt, lastAt time.Time
	angle                        float32
	rate                         float64
	initialized, running         bool
}

// Rotation is purely visual: a skip, remote seek or gapless handoff does
// not snap the disc back to zero. Track audio state gates all frame
// requests, and a paused disc holds its exact last pose.
func (s *jewelDiscMotion) spin(p *ui.Painter, playing, hidden bool, position, duration time.Duration) float32 {
	now := p.Now()
	if p.Preferences().ReduceMotion {
		s.angle, s.rate, s.running, s.lastAt = 0, 0, false, now
		return 0
	}
	goOn := playing && !hidden
	if goOn {
		target := jewelSpinTarget(position, duration)
		if !s.running || s.lastAt.IsZero() {
			// A newly visible or resumed disc starts at its actual song's
			// rhythm, never integrates time spent hidden or paused.
			s.rate = target
		} else {
			elapsed := max(time.Duration(0), min(100*time.Millisecond, now.Sub(s.lastAt)))
			// Integrate a smoothed velocity instead of snapping it when
			// the song changes or the playhead seeks. Exact exponential
			// easing keeps the rhythm insensitive to paint cadence.
			decay := math.Exp(-float64(elapsed) / float64(jewelSpinSettle))
			advance := target*float64(elapsed) + (s.rate-target)*float64(jewelSpinSettle)*(1-decay)
			s.rate = target + (s.rate-target)*decay
			s.angle = float32(math.Mod(float64(s.angle)+advance*360/float64(8*time.Second), 360))
		}
	}
	s.running, s.lastAt = goOn, now
	if goOn {
		p.AnimationFrameRate(activePaintFPS)
	}
	return s.angle
}

func (a *app) paintJewelDiscMotion(p *ui.Painter, r ui.Rect, source string, art *artwork, d jewelTones, hidden bool, s *jewelDiscMotion) {
	now := p.Now()
	bmp := bitmap(art)
	reduced := p.Preferences().ReduceMotion
	if !s.initialized {
		s.initialized = true
		s.source, s.waitingAt, s.shown = source, now, bmp
	} else if s.source != source {
		s.source, s.waitingAt = source, now
	}
	// Cover loads asynchronously. Keep the prior real print briefly while
	// loading; fail closed to a neutral disc when unavailable or unresolved.
	wait := jewelWaitForArt - now.Sub(s.waitingAt)
	pending := bmp == nil && art == nil && source != "" && wait > 0
	if bmp == nil && art == nil && source != "" && wait <= 0 && a.art != nil {
		// A genuine slow download is not a negative result. Its completion
		// posts a frame even while paused; do not spin a timer while waiting.
		px := min(1024, artPixels(r.W, p.Scale()))
		pending = a.art.busy[regularCoverRequest(source, min(640, px))] ||
			(px > 640 && a.art.busy[spotify.OriginalCover(source, px)])
	}
	// A real thumbnail is a valid fallback, but give its sharp rendition
	// a brief chance to arrive before swapping from the previous print.
	qualityWait := false
	if bmp != nil && s.shown != nil && bmp != s.shown {
		x, y := bmp.Size()
		qualityWait = min(x, y) < min(640, artPixels(r.W, p.Scale())) && now.Sub(s.waitingAt) < 220*time.Millisecond
	}
	if qualityWait {
		bmp = s.shown
		if !hidden {
			p.After(max(time.Millisecond, 220*time.Millisecond-now.Sub(s.waitingAt)))
		}
	}
	if pending {
		bmp = s.shown
		if !hidden && s.shown != nil && wait > 0 {
			p.After(wait)
		}
	}
	if !reduced && !hidden && s.shown != bmp && !s.changedAt.IsZero() && now.Sub(s.changedAt) < jewelDissolve {
		// Never promote a partially visible incoming print to full opacity
		// on a rapid succession of skips or a late sharper rendition.
		// Finish the bounded active blend before taking the latest cover.
		// No extra composite texture or queue of intermediate bitmaps.
		bmp = s.shown
	}
	if s.shown != bmp {
		if reduced || hidden {
			s.current, s.previous, s.old, s.changedAt = coverFaceRaster{}, coverFaceRaster{}, nil, time.Time{}
		} else {
			s.previous, s.old, s.changedAt = s.current, s.shown, now
			s.current = coverFaceRaster{}
		}
		s.shown = bmp
	}
	playing := a.pl.Playing() && a.pl.Ready() && !a.pl.Loading()
	// The loading gap of a skip is not a user pause. Let the turn
	// coast through the short artwork handoff, then settle if the
	// player is still waiting instead of requesting idle paint.
	if !playing && a.pl.Playing() && a.pl.Loading() && s.running &&
		now.Sub(s.waitingAt) < jewelDissolve {
		playing = true
	}
	var position, duration time.Duration
	if playing && !hidden && !reduced {
		position, duration = a.pl.Position(), a.pl.Duration()
	}
	angle := s.spin(p, playing, hidden, position, duration)
	neutral := jewelPrismTones(d)
	face := s.current.bitmap(p, r, s.shown, neutral.plate, func(cp *ui.Painter, b ui.Rect) { paintJewelDisc(cp, b, s.shown, neutral) })
	if reduced || hidden || s.changedAt.IsZero() || now.Sub(s.changedAt) >= jewelDissolve {
		if !s.changedAt.IsZero() {
			s.previous, s.old, s.changedAt = coverFaceRaster{}, nil, time.Time{}
		}
		paintJewelSpinningPrint(p, r, face, angle)
		return
	}
	progress := clamp01(float32(now.Sub(s.changedAt)) / float32(jewelDissolve))
	progress = progress * progress * (3 - 2*progress)
	old := s.previous.bitmap(p, r, s.old, neutral.plate, func(cp *ui.Painter, b ui.Rect) { paintJewelDisc(cp, b, s.old, neutral) })
	paintJewelSpinningPrint(p, r, old, angle)
	if progress > 0 {
		paintJewelSpinningTint(p, r, face, angle, progress)
	}
	p.AnimationFrameRate(activePaintFPS)
}
