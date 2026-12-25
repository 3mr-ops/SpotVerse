package app

import (
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/spotify"
)

// Only the clicked artwork takes part in the transition. Unlike matching
// every appearance of an album, this preserves the origin when two Home
// shelves contain the same collection. A single opaque image is painted
// above the transitioning content but below the application bars.
const (
	collectionFlightDuration = 400 * time.Millisecond
	collectionFlightLoadWait = 240 * time.Millisecond
)

var collectionFlightEase = ui.CubicBezier(.34, 0, .22, 1)

type collectionArtworkMotion struct {
	from, target                    route
	source                          uint64
	account                         int
	theme                           string
	art                             *artwork
	deadline, started, flightStart  time.Time
	viewport, origin                ui.Rect
	sourceRadius, destinationRadius float32
	destination                     ui.Handle
	seen, settled                   bool
}

func (m *collectionArtworkMotion) animating(now time.Time) bool {
	return m.flightStart.IsZero() || now.Sub(m.flightStart) < collectionFlightDuration
}

func collectionMotionInside(r, viewport ui.Rect) bool {
	return r.W > 1 && r.H > 1 && viewport.W > 1 && viewport.H > 1 &&
		r.X >= viewport.X-.5 && r.Y >= viewport.Y-.5 &&
		r.X+r.W <= viewport.X+viewport.W+.5 && r.Y+r.H <= viewport.Y+viewport.H+.5
}

func (a *app) beginCollectionMotionFrame(c *ui.Context) {
	if a.collectionMotionAbort {
		c.DisableAnimations()
		a.collectionMotionAbort = false
	}
	if m := a.collectionMotion; m != nil {
		m.seen = false
		if !m.started.IsZero() && a.route == m.target && m.flightStart.IsZero() {
			m.flightStart = c.Now()
		}
		m.settled = !m.animating(c.Now())
		if c.Preferences().ReduceMotion || c.WindowHidden() || a.nowPlaying || a.coverPreview.open ||
			m.account != a.accountGen || m.theme != a.settings.AppTheme {
			// Don't leave the old native match lifted over a different screen.
			if !m.started.IsZero() && m.animating(c.Now()) {
				c.DisableAnimations()
			}
			a.collectionMotion = nil
			if m.started.IsZero() && c.Preferences().ReduceMotion && !a.nowPlaying && a.route == m.from && a.next == nil &&
				m.account == a.accountGen && m.theme == a.settings.AppTheme {
				a.goTo(m.target)
			}
		}
	}
}

// Only admit complete thumbnails inside the main page (not under the
// toolbar or playback dock), and keep the overlay clipped to that page.
func (a *app) updateCollectionViewport(c *ui.Context, main ui.Rect) {
	top, bottom := a.insets(c)
	main.Y += top
	main.H -= top + bottom
	a.collectionViewport = main
	if m := a.collectionMotion; m != nil && m.animating(c.Now()) && main != m.viewport {
		c.DisableAnimations()
		if !m.started.IsZero() {
			a.collectionMotion = nil
		}
	}
}

// A cold collection gets a short asynchronous head start before the route
// changes. Never block navigation indefinitely waiting for network or artwork.
func (a *app) collectionArtworkSource(c *ui.Context, pl *spotify.Playlist, origin ui.Element, radius float32, clicked, wantArt bool, clips ...ui.Rect) (*collectionArtworkMotion, bool) {
	m := a.collectionMotion
	if !clicked && (m == nil || !m.started.IsZero() || m.source != origin.ID()) {
		return nil, false
	}
	if (a.route.page != pageHome && a.route.page != pageSection && a.route.page != pageCharts && a.route.page != pageBrowse && a.route.page != pageCategory) ||
		pl == nil || pl.Liked() || pl.Cover() == "" || !wantArt || a.art == nil ||
		(!strings.HasPrefix(pl.ID, "spotify:album:") && !strings.HasPrefix(pl.ID, "spotify:playlist:")) ||
		c.Preferences().ReduceMotion || c.WindowHidden() || a.nowPlaying || a.homeLayout.preview || a.homeLayout.editing {
		return nil, false
	}
	target := route{page: pagePlaylist, playlist: pl.ID}
	if target == a.route {
		return nil, false
	}
	bounds := origin.Bounds()
	viewport := a.collectionViewport
	if viewport.W < 470 || viewport.H < 300 || !collectionMotionInside(bounds, viewport) {
		return nil, false
	}
	for _, clip := range clips {
		if !collectionMotionInside(bounds, clip) {
			return nil, false
		}
	}
	if clicked {
		// Check the rendition actually used by the source. Never trigger a
		// texture fetch merely to animate a placeholder.
		layout := origin.LayoutBounds()
		pixels := artPixels(max(layout.W, layout.H), c.PixelScale())
		art := a.art.art[regularCoverRequest(pl.Cover(), pixels)]
		if a.materialCompanion.cacheOnly {
			art = a.homePreviewCover(pl.Cover(), pixels)
		}
		if bitmap(art) == nil {
			return nil, false
		}
		m = &collectionArtworkMotion{
			from: a.route, target: target, source: origin.ID(), account: a.accountGen, theme: a.settings.AppTheme,
			art: art, viewport: viewport, origin: bounds, sourceRadius: radius, deadline: c.Now().Add(collectionFlightLoadWait),
		}
		a.collectionMotion = m
		a.loadPlaylist(pl.ID, false)
	}
	if m == nil || m.target != target || m.from != a.route || m.viewport != viewport {
		return nil, false
	}
	m.seen = true
	m.origin = bounds
	return m, clicked
}

func (a *app) collectionArtworkDestination(c *ui.Context, pl *spotify.Playlist, cover ui.Element, radius float32) *collectionArtworkMotion {
	m := a.collectionMotion
	if m == nil || m.started.IsZero() || a.route != m.target || m.target.playlist != pl.ID || c.Preferences().ReduceMotion {
		return nil
	}
	cover.Bind(&m.destination)
	m.destinationRadius = radius
	return m
}

// Paint one original, opaque texture independently of both page opacities.
// The header is a virtual-list row and its final bounds become available
// only after layout; resolve the handle in paint, not from stale build bounds.
func (a *app) collectionFlightLayer(c *ui.Context) {
	m := a.collectionMotion
	if m == nil || !m.animating(c.Now()) || bitmap(m.art) == nil {
		return
	}
	if !m.flightStart.IsZero() {
		// One final build unhides the actual header image. Between builds
		// the painter can advance the artwork alone using its own clock.
		c.After(max(time.Millisecond, collectionFlightDuration-c.Now().Sub(m.flightStart)))
	}
	ui.Box(c.Key("collection-artwork-flight")).Absolute().Top(0).Left(0).Right(0).Bottom(0).
		PassThrough().AccessHidden(true).Draw(func(p *ui.Painter, _ ui.Rect) {
		from, radius := m.origin, m.sourceRadius
		if !m.flightStart.IsZero() {
			if dest := m.destination.Bounds(c); dest.W > 1 && dest.H > 1 {
				k := collectionFlightEase(max(0, min(1, float32(p.Now().Sub(m.flightStart))/float32(collectionFlightDuration))))
				from = ui.Rect{X: lerp(from.X, dest.X, k), Y: lerp(from.Y, dest.Y, k), W: lerp(from.W, dest.W, k), H: lerp(from.H, dest.H, k)}
				radius = lerp(radius, m.destinationRadius, k)
			}
			if p.Now().Sub(m.flightStart) < collectionFlightDuration {
				p.AnimationFrameRate(activePaintFPS)
			}
		}
		p.Clip(m.viewport, 0, func() {
			p.Clip(from, radius, func() { p.Image(bitmap(m.art), from, ui.Cover) })
		})
	})
}

func (a *app) finishCollectionMotionFrame(c *ui.Context) {
	m := a.collectionMotion
	if m == nil || !m.started.IsZero() {
		return
	}
	if a.next != nil || a.nextSearch != "" || a.route != m.from || a.nowPlaying {
		a.collectionMotion = nil
		return
	}
	if !m.seen || c.Preferences().ReduceMotion || !c.Now().Before(m.deadline) || a.plErr[m.target.playlist] != "" {
		a.collectionMotion = nil
		a.goTo(m.target)
		return
	}
	if pl := a.playlists[m.target.playlist]; pl != nil {
		if pl.Cover() == "" || pl.Liked() {
			a.collectionMotion = nil
			a.goTo(m.target)
			return
		}
		m.started = c.Now()
		a.goTo(m.target)
		return
	}
	// The normal data completion redraws the app. A single deadline wake,
	// rather than frame polling, handles a provider that responds slowly.
	c.After(m.deadline.Sub(c.Now()))
}

func (a *app) collectionMotionRouteChange(r route) {
	if m := a.collectionMotion; m != nil {
		if a.route == m.from && r == m.target && !m.started.IsZero() {
			return
		}
		a.collectionMotionAbort = !m.started.IsZero() && !m.settled
		a.collectionMotion = nil
	}
}

// The page reveals underneath the one opaque moving photograph. Its rest
// position does not move while entering; title, controls and list fade in
// together, with an overlapping short delay, while the old page fades away.
func (a *app) collectionPageTransition(c *ui.Context, normal ui.Animation) ui.ElementTransition {
	if m := a.collectionMotion; m != nil && m.animating(c.Now()) {
		if a.route == m.from || a.route == m.target {
			reveal := ui.Animation{Duration: 320 * time.Millisecond, Delay: 60 * time.Millisecond, Ease: collectionFlightEase}
			return ui.ElementTransition{
				Animation: &reveal, Enter: &ui.Motion{Opacity: 0}, Exit: &ui.Motion{Opacity: 0},
				ExitDuration: 230 * time.Millisecond, ExitDelay: -1, ExitEase: collectionFlightEase,
			}
		}
	}
	return ui.ElementTransition{
		Animation: &normal, Enter: &ui.Motion{Y: 7, Opacity: .45}, Exit: &ui.Motion{Y: -3, Opacity: 0},
	}
}
