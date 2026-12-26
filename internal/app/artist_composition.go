package app

import (
	"math"
	"strings"
	"vinyl/internal/l10n"
	"vinyl/internal/spotify"

	"github.com/egoist/mygo/ui"
)

// Normalized, logical horizontal/vertical position and scale; the zero
// value leaves the old layout exactly as it was. Fit/crop is recalculated
// against the current header rather than saving window-specific pixels.
type artistPlacement struct {
	Set   bool    `json:"set"`
	X     float64 `json:"x"`
	Y     float64 `json:"y"`
	Scale float64 `json:"scale"`
}

func validArtistPlacement(p artistPlacement) bool {
	if !p.Set {
		return p == artistPlacement{}
	}
	return !math.IsNaN(p.X) && !math.IsNaN(p.Y) && !math.IsNaN(p.Scale) && p.X >= 0 && p.X <= 1 && p.Y >= 0 && p.Y <= 1 && p.Scale >= .35 && p.Scale <= 4
}
func artistPlacementOrDefault(p artistPlacement, title bool) artistPlacement {
	if p.Set && validArtistPlacement(p) {
		return p
	}
	if title {
		return artistPlacement{Set: true, X: 0, Y: 1, Scale: 1}
	}
	return artistPlacement{Set: true, X: .5, Y: .5, Scale: 1}
}
func artistHeaderHeight(w, h float32, wide bool) float32 {
	result := min(float32(460), max(255, min(w*.39, h*.49)))
	if !wide {
		result = min(result, 318)
	}
	return result
}
func artistTitleSize(w, h float32) float32 { return min(72, max(31, min(w*.070, h*.145))) }

type layerGeometry struct {
	rect             ui.Rect
	travelX, travelY float32
	imageRect        ui.Rect
}

// The picture can be reduced below its cover fit, zoomed in above it,
// and dragged across its entire useful area. At either extreme retain a
// little of the picture in view so it can always be recovered.
func artistPhotoGeometry(w, h float32, iw, ih int, p artistPlacement, rtl bool) layerGeometry {
	if iw <= 0 || ih <= 0 || w <= 0 || h <= 0 {
		return layerGeometry{}
	}
	p = artistPlacementOrDefault(p, false)
	scale := max(w/float32(iw), h/float32(ih)) * float32(p.Scale)
	rw, rh := float32(iw)*scale, float32(ih)*scale
	minX, minY := -rw+min(w, rw)*.12, -rh+min(h, rh)*.12
	maxX, maxY := w-min(w, rw)*.12, h-min(h, rh)*.12
	x := float32(p.X)
	if rtl {
		x = 1 - x
	}
	return layerGeometry{rect: ui.Rect{X: minX + (maxX-minX)*x, Y: minY + (maxY-minY)*float32(p.Y), W: rw, H: rh}, travelX: maxX - minX, travelY: maxY - minY}
}

// Reserve only the actual anchored identity controls, not the full bottom
// strip of the panorama. Opposite that group the logo may reach the floor.
func artistTitleControlRegion(c *ui.Context, pg *spotify.ArtistPage, w, h, pad float32) ui.Rect {
	kind := l10n.T("Artist")
	facts := ""
	if pg != nil {
		if pg.Verified {
			kind += "  ·  " + l10n.T("Verified")
		}
		facts = strings.Join(artistAudience(pg), " · ")
	}
	kw, kh := c.MeasureText(0, ui.Span{Text: kind, Size: 12, Weight: 700})
	fw, fh := float32(0), float32(0)
	if facts != "" {
		fw, fh = c.MeasureText(0, ui.Span{Text: facts, Size: 13, Weight: 550})
	}
	controlW := float32(220) // 44 + 4*36 + 4*8, all actual hero actions
	controlH := float32(44+7+5) + kh
	if fh > 0 {
		controlH += fh + 5
	}
	width := max(controlW, kw, fw) + 8
	if c.Preferences().HighContrast {
		width += 16
		controlH += 16
	}
	width = min(max(1, w-pad), width)
	controlH = min(h, controlH+16)
	x := pad
	if c.Direction() == ui.RightToLeft {
		x = max(0, w-pad-width)
	}
	return ui.Rect{X: x, Y: max(0, h-controlH), W: width, H: controlH}
}

// Keep the visible PNG ink, rather than its transparent canvas margins,
// inside the entire panorama. The normalized X/Y values are unchanged;
// physical RTL edges mirror, and the control cluster alone blocks the floor.
func artistTitleGeometry(w, h, top float32, iw, ih int, p artistPlacement, rtl bool, ink, controls ui.Rect) layerGeometry {
	if iw <= 0 || ih <= 0 || w <= 0 || h <= 0 {
		return layerGeometry{}
	}
	p = artistPlacementOrDefault(p, true)
	if ink.W <= 0 || ink.H <= 0 {
		ink = ui.Rect{W: 1, H: 1}
	}
	top = min(max(0, top), max(0, h-1))
	inkW, inkH := float32(iw)*ink.W, float32(ih)*ink.H
	base := min(min(570, max(60, w*.62))/float32(iw), min(112, artistTitleSize(w, h)*1.35)/float32(ih))
	fit := min(base*float32(p.Scale), min(w/inkW, (h-top)/inkH))
	x := float32(p.X)
	if rtl {
		x = 1 - x
	}
	usableH := h - top
	// The title fits the available space above the fixed identity group
	// when horizontally overlapping it. Beside it, all vertical space is
	// available, including the bottom edge. No artificial horizontal inset.
	rw := inkW * fit
	left := max(0, w-rw) * x
	if controls.W > 0 && left < controls.X+controls.W && left+rw > controls.X {
		usableH = max(1, controls.Y-top)
		fit = min(fit, usableH/inkH)
	}
	rw, rh := inkW*fit, inkH*fit
	tx, ty := max(0, w-rw), max(0, usableH-rh)
	visible := ui.Rect{X: tx * x, Y: top + ty*float32(p.Y), W: rw, H: rh}
	full := ui.Rect{X: visible.X - float32(iw)*ink.X*fit, Y: visible.Y - float32(ih)*ink.Y*fit, W: float32(iw) * fit, H: float32(ih) * fit}
	return layerGeometry{rect: visible, travelX: tx, travelY: ty, imageRect: full}
}
func dragArtistPlacement(p artistPlacement, g layerGeometry, dx, dy float32, rtl bool) artistPlacement {
	if rtl {
		dx = -dx
	}
	if g.travelX > .01 {
		p.X = min(1, max(0, p.X+float64(dx/g.travelX)))
	}
	if g.travelY > .01 {
		p.Y = min(1, max(0, p.Y+float64(dy/g.travelY)))
	}
	p.Set = true
	return p
}
func scaledLayerRect(r ui.Rect, s float32) ui.Rect {
	return ui.Rect{X: r.X * s, Y: r.Y * s, W: r.W * s, H: r.H * s}
}
func paintArtistLayer(c *ui.Context, bmp *ui.Bitmap, r ui.Rect) ui.Element {
	return ui.Image(c, bmp).Absolute().Left(r.X).Top(r.Y).Size(r.W, r.H).Fit(ui.Contain).PassThrough()
}

// Use the same physical placement and dimensions in the editing canvas and
// the panorama. Keep existing unplaced wordmarks and all non-artists intact.
func artistPositionedTitle(c *ui.Context, bmp *ui.Bitmap, ink, surface ui.Color, high bool, g layerGeometry, title string) bool {
	rect := g.rect
	if bmp == nil || rect.W <= 0 || rect.H <= 0 {
		return false
	}
	// A small backing on conflicting surfaces retains the PNG's alpha and
	// branding without moving its content; backing and image share bounds.
	bg := ui.Color{}
	if high || paletteContrast(ink, surface) < 3.5 {
		bg = paletteReadableOn(ink)
	}
	box := ui.Box(c.Key("placed-artist-title")).Absolute().Left(rect.X).Top(rect.Y).Size(rect.W, rect.H).Background(bg).Clip().Role(ui.RoleHeading).Level(1).Label(title).Tooltip(title).PassThrough()
	box.Children(func() {
		r := g.imageRect
		r.X -= rect.X
		r.Y -= rect.Y
		paintArtistLayer(c, bmp, r).AccessHidden(true)
	})
	return true
}

func scaledTitleGeometry(g layerGeometry, s float32) layerGeometry {
	g.rect = scaledLayerRect(g.rect, s)
	g.imageRect = scaledLayerRect(g.imageRect, s)
	g.travelX *= s
	g.travelY *= s
	return g
}
