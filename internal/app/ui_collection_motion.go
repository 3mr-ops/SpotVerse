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
)

var collectionFlightEase = ui.CubicBezier(.34, 0, .22, 1)

type collectionArtworkMotion struct {
	from, target                    route
	source                          uint64
	account                         int
	theme                           string
	art                             *artwork
	seed                            spotify.Playlist
	library                         bool
	liked                           bool
	sourceIcon, destinationIcon     float32
	started, flightStart            time.Time
	viewport, mainViewport, origin  ui.Rect
	window                          ui.Rect
	blackoutSource                  bool
	sourceRadius, destinationRadius float32
	destination                     ui.Handle
	settled                         bool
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
		if !m.started.IsZero() && a.route == m.target && m.flightStart.IsZero() {
			m.flightStart = c.Now()
		}
		m.settled = !m.animating(c.Now())
		if c.Preferences().ReduceMotion || c.WindowHidden() || a.nowPlaying || a.coverPreview.open ||
			(a.route == m.target && a.playlists[m.target.playlist] == nil && !a.loadingPl[m.target.playlist]) ||
			m.account != a.accountGen || m.theme != a.settings.AppTheme {
			// Don't leave the old artwork over a different screen.
			if !m.started.IsZero() && m.animating(c.Now()) {
				c.DisableAnimations()
			}
			a.collectionMotion = nil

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
	if m := a.collectionMotion; m != nil && m.animating(c.Now()) {
		w, h := c.Size()
		if (ui.Rect{W: w, H: h}) == m.window {
			if main == m.mainViewport {
				return
			}
			// Nothing's full-width Home adds the ordinary library rail on
			// entering an album/playlist. The outgoing full-width clip
			// contains both legitimate endpoints; permit this one expected
			// shell change, not a subsequent viewport or window resize.
			if m.blackoutSource && a.route == m.target && main.W < m.mainViewport.W &&
				collectionMotionInside(main, m.mainViewport) {
				m.mainViewport, m.blackoutSource = main, false
				return
			}
		}
		c.DisableAnimations()
		a.collectionMotion = nil
	}
}

// The exact clicked source starts the ordinary route immediately, even when
// collection detail is cold. Its known metadata supplies a temporary header
// while the usual request completes, without starting another fetch path.
func (a *app) collectionArtworkSource(c *ui.Context, pl *spotify.Playlist, origin ui.Element, radius float32, clicked, wantArt bool, clips ...ui.Rect) (*collectionArtworkMotion, bool) {
	return a.collectionArtworkSourceUsing(c, pl, origin, radius, clicked, wantArt, nil, false, false, false, clips...)
}

func (a *app) collectionArtworkSourceUsing(c *ui.Context, pl *spotify.Playlist, origin ui.Element, radius float32, clicked, wantArt bool, supplied *artwork, contain, sidebar, popup bool, clips ...ui.Rect) (*collectionArtworkMotion, bool) {
	m := a.collectionMotion
	pl = a.collectionAppearanceView(pl)
	if !origin.Valid() || (!clicked && (m == nil || m.from != a.route || m.source != origin.ID())) {
		return nil, false
	}
	if pl == nil || (!pl.Liked() && (pl.Cover() == "" ||
		(!strings.HasPrefix(pl.ID, "spotify:album:") && !strings.HasPrefix(pl.ID, "spotify:playlist:")))) || !wantArt || a.art == nil ||
		c.Preferences().ReduceMotion || c.WindowHidden() || a.nowPlaying || a.homeLayout.preview || a.homeLayout.editing {
		return nil, false
	}
	target := route{page: pagePlaylist, playlist: pl.ID}
	if target == a.route {
		return nil, false
	}
	bounds := origin.Bounds()
	main := a.collectionViewport
	viewport := main
	if sidebar || popup {
		w, h := c.Size()
		top, bottom := a.insets(c)
		viewport = ui.Rect{Y: top, W: w, H: h - top - bottom}
		if sidebar {
			clips = append(clips, a.collectionSidebarViewport)
		}
	}
	if main.W < 280 || main.H < 240 || !collectionMotionInside(bounds, viewport) {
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
		art := supplied
		if art == nil && !pl.Liked() {
			key := regularCoverRequest(pl.Cover(), pixels)
			art = a.art.art[key]
			if art == nil {
				// getCover also renders this already-decoded base bitmap;
				// match the real visible source rather than requiring the
				// ordinary cache key to exist independently.
				art = a.art.art[key+"#backdrop"]
			}
			if a.materialCompanion.cacheOnly {
				art = a.homePreviewCover(pl.Cover(), pixels)
			}
		}
		if bitmap(art) == nil && !pl.Liked() {
			return nil, false
		}
		if contain && bitmap(art) != nil {
			w, h := art.bmp.Size()
			if w > 0 && h > 0 {
				scale := min(bounds.W/float32(w), bounds.H/float32(h))
				bw, bh := float32(w)*scale, float32(h)*scale
				bounds = ui.Rect{X: bounds.X + (bounds.W-bw)/2, Y: bounds.Y + (bounds.H-bh)/2, W: bw, H: bh}
			}
		}
		// A detached metadata seed is not inserted into the playlist cache.
		// In particular it cannot be played or mistaken for loaded detail.
		seed := *pl
		seed.Tracks = nil
		w, h := c.Size()
		m = &collectionArtworkMotion{
			window: ui.Rect{W: w, H: h}, blackoutSource: a.blackoutShell(),
			from: a.route, target: target, source: origin.ID(), account: a.accountGen, theme: a.settings.AppTheme,
			art: art, seed: seed, viewport: viewport, mainViewport: main, origin: bounds,
			sourceRadius: radius, started: c.Now(), library: sidebar, liked: pl.Liked(),
			sourceIcon: min(bounds.W, bounds.H) * .45, destinationIcon: 100,
		}
		a.collectionMotion = m
		a.goTo(target)
		c.AnimationFrame()
	}
	if m == nil || m.target != target || m.from != a.route || m.mainViewport != main {
		return nil, false
	}
	return m, clicked
}

// For custom card layouts where the artwork renderer already built its
// visible element, hide that element (not its independent play/menu button).
func (a *app) collectionOpenFromArtwork(c *ui.Context, pl *spotify.Playlist, origin ui.Element, radius float32, clicked bool, supplied *artwork, contain, sidebar bool, likedIcon ...float32) bool {
	m, handled := a.collectionArtworkSourceUsing(c, pl, origin, radius, clicked, true, supplied, contain, sidebar, false)
	if m != nil {
		origin.Opacity(0)
		if m.liked && len(likedIcon) > 0 {
			m.sourceIcon = likedIcon[0]
		}
	}
	return handled
}

func (a *app) collectionOpenFromSuggestion(c *ui.Context, pl *spotify.Playlist, origin, panel ui.Element) bool {
	m, handled := a.collectionArtworkSourceUsing(c, pl, origin, 5, true, true, nil, false, false, true, panel.Bounds())
	if m != nil {
		origin.Opacity(0)
	}
	return handled
}

func (a *app) loadingCollectionHeader(pl *spotify.Playlist) bool {
	m := a.collectionMotion
	return m != nil && a.route == m.target && pl == &m.seed && a.playlists[pl.ID] == nil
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
	if m := a.collectionMotion; m != nil && m.animating(c.Now()) && !m.flightStart.IsZero() {
		c.After(max(time.Millisecond, collectionFlightDuration-c.Now().Sub(m.flightStart)))
	}
	// The paint callback reads the active transition after virtual lists
	// have built their rows, also covering late album links in track lists.
	overlayTheme := *c.Theme()
	overlayTheme.Text = white
	ui.Themed(c.Key("collection-artwork-flight"), &overlayTheme).Background(ui.Transparent).Absolute().Top(0).Left(0).Right(0).Bottom(0).
		PassThrough().AccessHidden(true).Draw(func(p *ui.Painter, _ ui.Rect) {
		m := a.collectionMotion
		if m == nil || m.settled || (bitmap(m.art) == nil && !m.liked) {
			return
		}
		from, radius, iconSize := m.origin, m.sourceRadius, m.sourceIcon
		if !m.flightStart.IsZero() {
			if dest := m.destination.Bounds(c); dest.W > 1 && dest.H > 1 {
				k := collectionFlightEase(max(0, min(1, float32(p.Now().Sub(m.flightStart))/float32(collectionFlightDuration))))
				from = ui.Rect{X: lerp(from.X, dest.X, k), Y: lerp(from.Y, dest.Y, k), W: lerp(from.W, dest.W, k), H: lerp(from.H, dest.H, k)}
				radius = lerp(radius, m.destinationRadius, k)
				iconSize = lerp(iconSize, m.destinationIcon, k)
			}
			if p.Now().Sub(m.flightStart) < collectionFlightDuration {
				p.AnimationFrameRate(activePaintFPS)
			}
		}
		p.Clip(m.viewport, 0, func() {
			p.Clip(from, radius, func() {
				if m.liked {
					// The Liked Songs artwork is the app's own vector, not
					// a downloaded cover or invented placeholder.
					p.FillGradient(from, likedCoverGradient(), radius)
					icon := ui.Rect{X: from.X + (from.W-iconSize)/2, Y: from.Y + (from.H-iconSize)/2, W: iconSize, H: iconSize}
					p.Image(iconForPack(p.Theme().IconPack, iconHeartFill), icon, ui.Contain)
				} else {
					p.Image(bitmap(m.art), from, ui.Cover)
				}
			})
		})
	})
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
