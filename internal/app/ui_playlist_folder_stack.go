package app

import (
	"fmt"
	"math"
	"slices"
	"time"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

const folderGalleryGap = 16
const folderGalleryMinimum = 184
const folderGalleryMaximum = 236

// Full-size sleeves should not collapse into the same six-column grid
// as generic library cards. Leave the last short row at the leading edge.
func (a *app) playlistFolderGallery(c *ui.Context, folders []playlistFolder, known map[string]*spotify.Playlist) {
	w, _ := c.Size()
	w -= a.sidebarSize()
	w = max(0, w-2*pagePad)
	columns := max(1, min(len(folders), 4, int((w+folderGalleryGap)/(folderGalleryMinimum+folderGalleryGap))))
	galleryWidth := min(w, float32(columns*folderGalleryMaximum+(columns-1)*folderGalleryGap))
	ui.Grid(c.Key("folder-cards")).Width(galleryWidth).MaxWidthPercent(100).AlignSelf(ui.Start).Columns(columns).
		Gap(folderGalleryGap).AlignItems(ui.Start).Children(func() {
		for _, f := range folders {
			a.playlistFolderCard(c.Key(f.ID), f, known)
		}
	})
}

func (a *app) playlistFolderCard(c *ui.Context, f playlistFolder, known map[string]*spotify.Playlist) {
	a.folderCard(c, f, known, func() { a.selectPlaylistFolder(f.ID) })
}

func (a *app) folderCard(c *ui.Context, f playlistFolder, known map[string]*spotify.Playlist, open func()) {
	card := ui.ButtonBase(c).FillWidth().Column().FocusRing(true).Label(f.Name).Direction(c.Direction()).
		Description(fmt.Sprintf(l10n.T("Playlists: %d"), len(f.Playlists))).Justify(ui.Start).AlignItems(ui.Stretch).
		MinWidth(0).Gap(8).Radius(14).Tooltip(f.Name)
	if a.route.page == pagePlaylistFolders && a.folders.returnCard == f.ID {
		card.Focus(ui.FocusOptions{})
		a.folders.returnCard = 0
	}
	prefs := c.Preferences()
	high := prefs.HighContrast
	look := a.folderStackLook(high, card.Hovered() || card.FocusVisible())
	rtl := c.Direction() == ui.RightToLeft
	card.Children(func() {
		covers, n, front := a.folderGalleryStack(f, known)
		bed := ui.Box(c.Key("sleeves")).FillWidth().AspectRatio(1).Radius(look.radius).Clip().PassThrough().AccessHidden(true)
		// Preserve the bed's original live material and edge. Only the static
		// artwork/blurred flap are flattened into a retained local texture.
		liveGlass := !high && !prefs.ReduceTransparency && a.pal.liquidGlassSelected() && a.settings.GlassIntensity > 0
		home := a.route.page == pageHome && !a.homeLayout.preview && !a.homeLayout.editing
		a.requestMissingFolderStackCover(c, bed, f, known)
		switch {
		case a.y2kActive():
			a.y2kWindow(c, bed, look.top)
		case liveGlass:
			a.folderGlassBed(bed, front.art, look.edge)
		default:
			bed.Gradient(look.top, look.bottom, 173).Border(1, look.edge)
		}

		var lifts [3]float32
		if n > 0 && !prefs.ReduceMotion && prefs.Hover() {
			x, y, over := card.PointerPosition()
			b, cb := bed.Bounds(), card.Bounds()
			target := -1
			if over && !(home && a.folders.homeScrollMoving) {
				target = folderSleeveAt(b, cb.X+x, cb.Y+y, n, rtl)
			}
			for i := range n {
				to := float32(0)
				anim := ui.Animation{Duration: 150 * time.Millisecond, Ease: ui.CubicBezier(.2, .7, .3, 1)}
				if target >= 0 {
					to = min(20, b.W*.080)
					anim = ui.Animation{Duration: 285 * time.Millisecond, Ease: ui.CubicBezier(.21, .76, .35, 1.35)}
					if i == target {
						to = min(31, b.W*.128)
						anim = ui.Animation{Duration: 310 * time.Millisecond, Ease: ui.CubicBezier(.21, .76, .35, 1.48)}
					}
				}
				lifts[i] = card.AnimateTo(folderLiftKey(i), to, anim)
			}
		}
		flap := !high && !prefs.ReduceTransparency
		static := home && a.folders.homeFolderRaster.shelf && n > 0 && lifts == [3]float32{}
		if n == 0 {
			bed.Center().Children(func() {
				ink := look.placeholder
				mark := folderIcon
				if len(f.Playlists) > 0 {
					mark = iconCoverMode
				}
				identityIconAt(c, mark, 29).TextColor(ink)
			})
		} else {
			if sharper := a.folderFrontArtwork(c, bed, f, front, known[front.uri]); sharper != nil {
				covers[0] = sharper
			}
			scale := c.PixelScale()
			art := folderRasterArt{covers: covers, n: n, rtl: rtl, high: high, flap: flap,
				top: look.top, bottom: look.bottom, glint: look.glint, edge: look.flapEdge}
			var layerBounds ui.Rect
			var paintedLayer ui.Rect
			var painted bool
			bed.Children(func() {
				layer := ui.Box(c.Key("covers-layer")).Absolute().Start(0).End(0).Top(0).Bottom(0).PassThrough()
				layerBounds = layer.Bounds()
				layer.Draw(func(p *ui.Painter, r ui.Rect) {
					if static {
						// DrawOver combines this exact inner rect with the
						// flap's outer rect, without changing either footprint.
						paintedLayer, painted = r, true
						return
					}
					paintFolderGallerySleeves(p, r, covers, n, rtl, high, lifts)
				})
			})
			if static {
				bounds := bed.Bounds()
				if bounds.W <= 0 || bounds.H <= 0 {
					// Layout bounds become available on the following frame.
					// Use the measured shelf's proposed width first, to warm
					// cards before they travel into the viewport.
					bounds.W, bounds.H = a.folders.homeFolderRaster.cardSize, a.folders.homeFolderRaster.cardSize
				}
				if layerBounds.W <= 0 || layerBounds.H <= 0 {
					layerBounds = bounds
					if !liveGlass && !a.y2kActive() {
						layerBounds = ui.Rect{X: bounds.X + 1, Y: bounds.Y + 1, W: max(0, bounds.W-2), H: max(0, bounds.H-2)}
					}
				}
				measuredInner := folderRasterInner(bounds, layerBounds)
				a.folders.homeFolderRaster.request(f.ID, art, bounds, measuredInner, scale)
				bed.DrawOver(func(p *ui.Painter, r ui.Rect) {
					if painted {
						measuredInner = folderRasterInner(r, paintedLayer)
						painted = false
					}
					a.folders.homeFolderRaster.paint(p, f.ID, art, r, measuredInner, scale)
				})
			}
		}
		if a.chromeActive() && !high && !prefs.ReduceTransparency {
			bed.Children(func() {
				trim := ui.Box(c.Key("folder-chrome-rim")).Absolute().Start(0).End(0).Top(0).Bottom(0).PassThrough()
				chromeTrim(trim, look.radius, false)
			})
		}
		if flap && !static {
			bed.DrawOver(func(p *ui.Painter, r ui.Rect) { paintFolderFrontFlap(p, r, covers, n, rtl, lifts, look) })
		}
		metadataText(c.Key("name"), f.Name).FontSize(14.5).FontWeight(460).SingleLine().MinWidth(0).
			TextColor(a.pal.text).AccessHidden(true)
	})
	if card.Clicked() {
		open()
	}
}

func (a *app) folderCoverBitmap(pl *spotify.Playlist) *ui.Bitmap {
	if pl == nil {
		return nil
	}
	return a.cachedFolderCover(pl.CoverURL)
}

// The selected member leads when its real art is available. The visible
// stack otherwise uses the same bounded automatic choice as before. Both
// the gallery and pinned Home use this cache-only selection.
func (a *app) folderGalleryImages(f playlistFolder, known map[string]*spotify.Playlist) ([3]*ui.Bitmap, int) {
	covers, n, _ := a.folderGalleryStack(f, known)
	return covers, n
}

type folderStackFront struct {
	uri string
	art *artwork
}

func (a *app) folderGalleryStack(f playlistFolder, known map[string]*spotify.Playlist) (covers [3]*ui.Bitmap, n int, front folderStackFront) {
	add := func(uri string) {
		pl := known[uri]
		if pl == nil {
			return
		}
		art := a.cachedFolderArtwork(pl.CoverURL)
		if bmp := bitmap(art); bmp != nil && !slices.Contains(covers[:n], bmp) {
			if n == 0 {
				front = folderStackFront{uri: uri, art: art}
			}
			covers[n] = bmp
			n++
		}
	}
	preferred := a.folders.covers[f.ID]
	if folderHasMember(&f, preferred) {
		add(preferred)
	}
	for _, entry := range f.Playlists[:min(len(f.Playlists), 6)] {
		if entry.URI != preferred {
			add(entry.URI)
			if n == len(covers) {
				break
			}
		}
	}
	return covers, n, front
}

type folderLiftKey int

func folderSleeveRect(r ui.Rect, i int, rtl bool, lift float32) (ui.Rect, float32) {
	type pose struct{ x, y, scale, angle float32 }
	a := [3]pose{
		{folderFrontInset, folderFrontInset, folderFrontFraction, 0},
		{.132, .243, .543, -9},
		{.320, .203, .543, 9},
	}[i]
	if rtl {
		a.x, a.angle = 1-a.x-a.scale, -a.angle
	}
	side := min(r.W, r.H)
	return ui.Rect{X: r.X + (r.W-side)*.5 + side*a.x,
		Y: r.Y + (r.H-side)*.5 + side*a.y - lift, W: side * a.scale, H: side * a.scale}, a.angle
}

// Stable rest hit areas prevent the moving card edge from fluttering.
func folderSleeveAt(r ui.Rect, x, y float32, count int, rtl bool) int {
	if r.W <= 0 || r.H <= 0 {
		return -1
	}
	for i := range count {
		b, a := folderSleeveRect(r, i, rtl, 0)
		dx, dy := x-(b.X+b.W*.5), y-(b.Y+b.H*.5)
		s, c := math.Sincos(-float64(a) * math.Pi / 180)
		if math.Abs(float64(dx)*c-float64(dy)*s) <= float64(b.W*.5) &&
			math.Abs(float64(dx)*s+float64(dy)*c) <= float64(b.H*.5) {
			return i
		}
	}
	return -1
}

func paintFolderGallerySleeves(p *ui.Painter, r ui.Rect, covers [3]*ui.Bitmap, n int, rtl, high bool, lifts [3]float32) {
	side := min(r.W, r.H)
	if side <= 0 {
		return
	}
	if !high {
		x0, y0 := r.X+(r.W-side)*.5, r.Y+(r.H-side)*.5
		shadow := ui.Rect{X: x0 + side*.23, Y: y0 + side*.28, W: side * .54, H: side * .46}
		p.Shadow(shadow, side*.063, 0, side*.047, side*.078, 0, ui.Hex("#08090b").Alpha(.44))
	}
	paintFolderSleeveArt(p, r, covers, n, rtl, lifts, false)
}

func paintFolderSleeveArt(p *ui.Painter, r ui.Rect, covers [3]*ui.Bitmap, n int, rtl bool, lifts [3]float32, soft bool) {
	corner := max(3, min(r.W, r.H)*.018)
	for i := n - 1; i >= 0; i-- {
		b, angle := folderSleeveRect(r, i, rtl, lifts[i])
		p.Transform(ui.Rotation(angle), b.X+b.W*.5, b.Y+b.H*.5, func() {
			p.Clip(b, corner, func() {
				if soft {
					p.Image(covers[i].Frosted(), b, ui.Cover)
				} else {
					p.Image(covers[i], b, ui.Cover)
				}
			})
		})
	}
}

// The glass follows the same cover crop and transforms as the paper sleeves.
// Softened copies are cached and clipped to the flap, not applied to the
// exposed artwork or to the whole window.
func paintFolderFrontFlap(p *ui.Painter, r ui.Rect, covers [3]*ui.Bitmap, n int, rtl bool, lifts [3]float32, look folderStackStyle) {
	side := min(r.W, r.H)
	if side < 30 {
		return
	}
	x, y := r.X+(r.W-side)*.5, r.Y+(r.H-side)*.5
	at := func(u, v float32) (float32, float32) {
		if rtl {
			u = 1 - u
		}
		return x + side*u, y + side*v
	}
	f := &ui.Path{}
	f.MoveTo(at(.14, .55))
	f.LineTo(at(.38, .55))
	a, b := at(.405, .55)
	d, e := at(.426, .572)
	f.QuadTo(a, b, d, e)
	f.LineTo(at(.49, .635))
	a, b = at(.505, .65)
	d, e = at(.53, .65)
	f.QuadTo(a, b, d, e)
	f.LineTo(at(.865, .65))
	a, b = at(.91, .65)
	d, e = at(.91, .695)
	f.QuadTo(a, b, d, e)
	f.LineTo(at(.91, .868))
	a, b = at(.91, .91)
	d, e = at(.865, .91)
	f.QuadTo(a, b, d, e)
	f.LineTo(at(.14, .91))
	a, b = at(.09, .91)
	d, e = at(.09, .865)
	f.QuadTo(a, b, d, e)
	f.LineTo(at(.09, .595))
	a, b = at(.09, .55)
	d, e = at(.14, .55)
	f.QuadTo(a, b, d, e)
	f.Close()
	if n > 0 {
		p.ClipPath(f, func() { paintFolderSleeveArt(p, r, covers, n, rtl, lifts, true) })
	}
	p.FillPathGradient(f, ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{
		{Color: look.glint.Alpha(.28), At: 0},
		{Color: look.top.Alpha(.37), At: .46},
		{Color: look.bottom.Alpha(.77), At: 1},
	}})
	p.StrokePathGradient(f, max(.8, side*.006), ui.LinearGradient{Angle: 180,
		From: look.glint.Alpha(.92), To: look.flapEdge.Alpha(.77)})
}

type folderStackStyle struct {
	top, bottom, edge, glint, flapEdge, placeholder ui.Color
	radius                                          float32
}

func (a *app) folderStackLook(high, active bool) folderStackStyle {
	p := a.pal
	surface, outline, radius := p.sidebar, p.text, float32(14)
	if p.identity != nil {
		surface, outline, radius = p.identity.raised, p.identity.outline, max(4, p.identity.cardRadius)
	}
	surface.A, outline.A = 255, 255
	look := folderStackStyle{
		top: surface.Mix(p.text, .07), bottom: surface.Mix(p.bg, .55),
		edge: surface.Mix(outline, .48), glint: white,
		flapEdge: surface.Mix(outline, .65), placeholder: p.muted,
		radius: radius,
	}
	if a.y2kActive() {
		look.top = surface.Mix(p.bg, .46)
		look.bottom = surface.Mix(p.sidebar, .58)
		look.flapEdge = outline
	}
	if !p.dark {
		look.glint = surface.Mix(white, .80)
	}
	if active {
		look.edge = surface.Mix(outline, .76)
	}
	if high {
		look.top, look.bottom = p.bg, p.bg
		look.edge, look.placeholder = p.text, p.text
	}
	return look
}
