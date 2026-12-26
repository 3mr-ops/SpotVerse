package app

import (
	"image"

	"github.com/egoist/mygo/ui"
)

// Calculate the mean ink using premultiplied channels, not transparent
// pixels' RGB. A fully empty image would hide the title; don't accept it.
func wordmarkColor(img image.Image) (ui.Color, bool) {
	ink, _, ok := wordmarkDetails(img)
	return ink, ok
}

// Include every nonzero alpha pixel in the movable image bounds, even a
// faint antialiased edge. The original bitmap and file are never cropped.
func wordmarkDetails(img image.Image) (ui.Color, ui.Rect, bool) {
	var r, g, b, alpha uint64
	bounds := img.Bounds()
	minX, minY := bounds.Max.X, bounds.Max.Y
	maxX, maxY := bounds.Min.X, bounds.Min.Y
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			pr, pg, pb, pa := img.At(x, y).RGBA()
			if pa > 0 {
				minX, minY = min(minX, x), min(minY, y)
				maxX, maxY = max(maxX, x+1), max(maxY, y+1)
			}
			if pa < 4096 {
				continue
			}
			r += uint64(pr)
			g += uint64(pg)
			b += uint64(pb)
			alpha += uint64(pa)
		}
	}
	if alpha < 65535*2 || bounds.Empty() {
		return ui.Color{}, ui.Rect{}, false
	}
	w, h := float32(bounds.Dx()), float32(bounds.Dy())
	inkRect := ui.Rect{X: float32(minX-bounds.Min.X) / w, Y: float32(minY-bounds.Min.Y) / h, W: float32(maxX-minX) / w, H: float32(maxY-minY) / h}
	return ui.RGB(uint8(min(r*255/alpha, 255)), uint8(min(g*255/alpha, 255)), uint8(min(b*255/alpha, 255))), inkRect, true
}

// Only the page heading uses the image. Navigation, cards, menus, screen
// readers and playback retain the same text and canonical provider IDs.
// Until the cached image loads, or if the local file is gone, the usual text
// heading remains. The image is never stretched or re-tinted.
func (a *app) collectionTitleWordmark(c *ui.Context, uri, title string, maxWidth, maxHeight float32, surface ui.Color) bool {
	if maxWidth < 40 || maxHeight < 20 {
		return false
	}
	art := a.collectionWordmarkArt(c, uri, maxWidth)
	bmp := bitmap(art)
	if bmp == nil || art.wordmarkInk.A == 0 {
		return false
	}
	iw, ih := bmp.Size()
	if iw <= 0 || ih <= 0 {
		return false
	}
	// A contrasting backing is used only when the chosen ink and theme
	// surface have low contrast (or a user explicitly uses high contrast).
	// It preserves the PNG's alpha and exactly the colors they supplied.
	bg := ui.Color{}
	pad := float32(0)
	if c.Preferences().HighContrast || paletteContrast(art.wordmarkInk, surface) < 3.5 {
		bg = paletteReadableOn(art.wordmarkInk)
		pad = 6
	}
	fit := min((maxWidth-2*pad)/float32(iw), (maxHeight-2*pad)/float32(ih))
	w, h := float32(iw)*fit, float32(ih)*fit
	if w < 10 || h < 10 {
		return false
	}
	box := ui.Box(c.Key("wordmark-heading")).Size(w+2*pad, h+2*pad).Shrink(1).MinWidth(0).AlignSelf(ui.Start).
		Padding(pad).Radius(6).Background(bg).Role(ui.RoleHeading).Level(1).Label(title).Tooltip(title)
	box.Children(func() {
		ui.Image(c.Key("title-png"), bmp).FillWidth().FillHeight().Fit(ui.Contain).PassThrough().AccessHidden(true)
	})
	return true
}

func (a *app) collectionWordmarkArt(c *ui.Context, uri string, maxWidth float32) *artwork {
	o := a.appearanceFor(uri)
	if o.Wordmark == "" || a.art == nil {
		return nil
	}
	if a.art.appearanceDir == "" {
		a.art.appearanceDir = appearanceDir(a.settings.path)
	}
	src := appearanceWordmarkPrefix + o.Wordmark
	if a.art.badAppearances[src] {
		return nil
	}
	return a.art.getCover(src, artPixels(maxWidth, c.PixelScale()), false)
}
