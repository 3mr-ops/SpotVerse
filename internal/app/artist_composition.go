package app

import (
	"math"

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
	return layerGeometry{ui.Rect{X: minX + (maxX-minX)*x, Y: minY + (maxY-minY)*float32(p.Y), W: rw, H: rh}, maxX - minX, maxY - minY}
}

// Free title placement above the fixed play/follow/audience controls.
// Keep the full transparent image in the usable area at all window sizes.
func artistTitleGeometry(w, h, pad float32, iw, ih int, p artistPlacement, rtl bool) layerGeometry {
	if iw <= 0 || ih <= 0 || w <= 0 || h <= 0 {
		return layerGeometry{}
	}
	p = artistPlacementOrDefault(p, true)
	usableW, usableH := max(1, w-2*pad), max(1, h-100-pad*.35)
	base := min(min(570, max(60, w*.62))/float32(iw), min(112, artistTitleSize(w, h)*1.35)/float32(ih))
	fit := min(base*float32(p.Scale), min(usableW/float32(iw), usableH/float32(ih)))
	rw, rh := float32(iw)*fit, float32(ih)*fit
	tx, ty := max(0, usableW-rw), max(0, usableH-rh)
	x := float32(p.X)
	if rtl {
		x = 1 - x
	}
	return layerGeometry{ui.Rect{X: pad + tx*x, Y: pad*.35 + ty*float32(p.Y), W: rw, H: rh}, tx, ty}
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
func artistPositionedTitle(c *ui.Context, bmp *ui.Bitmap, ink, surface ui.Color, high bool, rect ui.Rect, title string) bool {
	if bmp == nil || rect.W < 10 || rect.H < 10 {
		return false
	}
	// A small backing on conflicting surfaces retains the PNG's alpha and
	// branding without moving its content; backing and image share bounds.
	bg := ui.Color{}
	if high || paletteContrast(ink, surface) < 3.5 {
		bg = paletteReadableOn(ink)
	}
	box := ui.Box(c.Key("placed-artist-title")).Absolute().Left(rect.X).Top(rect.Y).Size(rect.W, rect.H).Background(bg).Radius(4).Role(ui.RoleHeading).Level(1).Label(title).Tooltip(title).PassThrough()
	box.Children(func() { ui.Image(c, bmp).FillWidth().FillHeight().Fit(ui.Contain).PassThrough().AccessHidden(true) })
	return true
}
