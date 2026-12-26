package app

import (
	"github.com/egoist/mygo/ui"
	"time"
	"vinyl/internal/spotify"
)

// A track occurrence and its actual artwork share the dock/Now Playing
// geometry. A skip to a different cover must never fly the old artwork into
// the new track. Empty art does not invent a bridge from a placeholder.
type nowPlayingArtworkMatch struct {
	track, album, uid string
	episode           bool
}

var nowPlayingArtworkFlight = ui.Animation{Duration: 440 * time.Millisecond, Ease: ui.CubicBezier(.22, .04, .18, 1), PacedFPS: activePaintFPS}

func (a *app) artworkFlightTransition(c *ui.Context, tr *spotify.Track, base ui.ElementTransition) ui.ElementTransition {
	current := a.pl.Current()
	// The physical Jewel disc is part of the case's opening/closing Genie
	// layer. An additional matched artwork flight can make the disc float
	// outside the effect and move its destination away from the real dock.
	w, h := c.Size()
	if a.jewelCaseActive(w, h) {
		return base
	}
	if c.Preferences().ReduceMotion || current == nil || tr == nil || tr.ID == "" || tr.Album.PicURL == "" || current.ID != tr.ID || current.Episode != tr.Episode || current.Album.PicURL != tr.Album.PicURL || current.UID != tr.UID {
		return base
	}
	base.Match = nowPlayingArtworkMatch{track: tr.ID, album: tr.Album.PicURL, uid: tr.UID, episode: tr.Episode}
	base.Fly, base.ScaleContent = true, true
	// Match moves the shared art independently; do not animate ordinary
	// layout changes of a carousel card, or resize of the dock itself.
	if !(base.Position || base.Size || base.Width || base.Height || base.Colors || base.Shadows) {
		base.Colors = true
	}
	if base.Animation == nil {
		base.Animation = &nowPlayingArtworkFlight
	}
	return base
}

// Bind precisely the artwork in the selected visualizer, rather than a
// guessed coordinate. The matching engine paints the one-shot flight over
// the existing panel transition without a new full-screen shader.
func (a *app) nowPlayingHero(c *ui.Context, tr *spotify.Track, element ui.Element, base ui.ElementTransition) ui.Element {
	element = element.Bind(&a.npHeroCover)
	flight := a.artworkFlightTransition(c, tr, base)
	if flight.Match != nil || base.Animation != nil || base.Enter != nil || base.Exit != nil {
		element.Transition(flight)
	}
	return element
}

// Layout selection must not mutate the inputs of a partially built tree.
// The Artwork Wash backdrop, for example, already bound the cover hero
// before the body header can select Spectrum or Queue. Applying the new
// layout synchronously there would bind a second hero in the same build.
// Retain the current layout for this pass and request exactly one new frame.
// Standalone selectors/controls outside the main view still act immediately.
func (a *app) afterNowPlayingView(c *ui.Context, action func()) {
	if !a.npViewBuilding {
		action()
		return
	}
	a.npViewActions = append(a.npViewActions, action)
	c.AnimationFrame()
}

func (a *app) finishNowPlayingViewActions() {
	a.npViewBuilding = false
	actions := a.npViewActions
	a.npViewActions = nil
	for _, action := range actions {
		action()
	}
}

// The implicit Material sheet has a moving parent. Its cover must not also
// inherit that vertical translation while flying from the dock. Paint one
// screen-space copy over the sheet until it has reached the actual layout
// box, then hand the picture back to the original clipped image.
func (a *app) materialArtworkFlying(c *ui.Context) bool {
	return !c.Preferences().ReduceMotion && !c.WindowHidden() && !a.npChangedAt.IsZero() && c.Now().Sub(a.npChangedAt) < genieTime
}

func (a *app) materialFlightBounds(c *ui.Context) (from, to ui.Rect) {
	w, h := c.Size()
	window := ui.Rect{W: w, H: h}
	if d := c.Resolve(a.npDockCover); d.Valid() {
		from = genieVisibleRect(d.Bounds(), window)
	}
	if d := c.Resolve(a.npDockTrack); d.Valid() {
		from = genieVisibleRect(from, d.Bounds())
	}
	if d := c.Resolve(a.npHeroCover); d.Valid() {
		to = genieVisibleRect(d.LayoutBounds(), window)
	}
	return
}

func materialFlightRect(from, to ui.Rect, progress float32) ui.Rect {
	return ui.Rect{X: lerp(from.X, to.X, progress), Y: lerp(from.Y, to.Y, progress), W: lerp(from.W, to.W, progress), H: lerp(from.H, to.H, progress)}
}

func materialArtworkTargetAlpha(progress float32) float32 {
	return smoothWordRamp(clamp01((progress - .82) / .18))
}

func paintFlightPicture(p *ui.Painter, bmp *ui.Bitmap, r ui.Rect, radius, alpha float32) {
	if bmp == nil || alpha <= 0 || r.W <= 0 || r.H <= 0 {
		return
	}
	w, h := bmp.Size()
	if w <= 0 || h <= 0 {
		return
	}
	scale := min(r.W/float32(w), r.H/float32(h))
	bw, bh := float32(w)*scale, float32(h)*scale
	dest := ui.Rect{X: r.X + (r.W-bw)*.5, Y: r.Y + (r.H-bh)*.5, W: bw, H: bh}
	p.Clip(r, radius, func() { p.ImageRegion(bmp, ui.Rect{}, dest, ui.ImageOptions{Tint: white.Alpha(alpha)}) })
}

func (a *app) materialArtworkFlightLayer(c *ui.Context) {
	a.npMaterialFlightRect = ui.Rect{}
	bmp := a.npMaterialFlightArt
	if bmp == nil || !a.materialArtworkFlying(c) {
		return
	}
	ui.Box(c.Key("material-artwork-flight")).Absolute().Top(0).Left(0).Right(0).Bottom(0).PassThrough().AccessHidden(true).Draw(func(p *ui.Painter, _ ui.Rect) {
		from, to := a.materialFlightBounds(c)
		if from.W <= 1 || to.W <= 1 {
			return
		}
		progress := 1 - a.genieAmount(p.Now())
		r := materialFlightRect(from, to, progress)
		a.npMaterialFlightRect = r
		paintFlightPicture(p, bmp, r, lerp(8, 15, progress), 1-materialArtworkTargetAlpha(progress))
		if p.Now().Sub(a.npChangedAt) < genieTime {
			p.AnimationFrameRate(activePaintFPS)
		}
	})
}
