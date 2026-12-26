package app

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"math"
	"sync"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"golang.org/x/image/draw"
)

// Native surfaces have no ui.Context. Use the same pack precedence, with
// the desktop's cached contrast preference only once a real app exists.
type nativeIconStyle struct {
	pack         string
	highContrast bool
}

func (a *app) nativeIcons() nativeIconStyle {
	style := nativeIconStyle{pack: effectiveIconPack(&a.settings)}
	if a.win != nil {
		style.highContrast = mygo.Theme.Preferences().HighContrast
	}
	return style
}

type nativeMenuIconKey struct {
	style nativeIconStyle
	id    IconID
	mark  *ui.SVG // external or otherwise non-app-owned artwork
}

var nativeMenuIcons sync.Map

func (a *app) menuIcon(mark *ui.SVG) *mygo.MenuIcon {
	return a.nativeIcons().menuIcon(mark)
}

func (s nativeIconStyle) use() iconUse {
	return iconUse{native: true, highContrast: s.highContrast}
}

func (s nativeIconStyle) menuIcon(mark *ui.SVG) *mygo.MenuIcon {
	if mark == nil {
		return nil
	}
	key := nativeMenuIconKey{style: s}
	if id, ok := iconIDForSVG(mark); ok {
		key.id = id
	} else {
		// Brand marks never change with a pack; reuse their old template.
		key = nativeMenuIconKey{mark: mark}
	}
	if cached, ok := nativeMenuIcons.Load(key); ok {
		return cached.(func() *mygo.MenuIcon)()
	}
	create := sync.OnceValue(func() *mygo.MenuIcon {
		if key.mark != nil {
			result, _ := mygo.NewMenuIconSVG(key.mark, true)
			return result
		}
		icon := resolveAppIcon(s.pack, key.id, s.use())
		if icon.raster != nil {
			result, err := mygo.NewMenuIcon(nativeIconPNG(icon.raster), false)
			if err == nil {
				return result
			}
		}
		if icon.svg == nil {
			return nil
		}
		result, _ := mygo.NewMenuIconSVG(icon.svg, true)
		return result
	})
	cached, _ := nativeMenuIcons.LoadOrStore(key, create)
	return cached.(func() *mygo.MenuIcon)()
}

func nativeIconPNG(src image.Image) []byte {
	var encoded bytes.Buffer
	if png.Encode(&encoded, src) != nil {
		return nil
	}
	return encoded.Bytes()
}

const (
	nativeThumbPixels   = 32
	nativeThumbGlyphBox = 24
)

func fitNativeThumbGlyph(w, h float64) image.Rectangle {
	if w <= 0 || h <= 0 || math.IsNaN(w+h) || math.IsInf(w+h, 0) {
		return image.Rectangle{}
	}
	s := nativeThumbGlyphBox / max(w, h)
	width, height := max(1, int(math.Round(w*s))), max(1, int(math.Round(h*s)))
	x, y := (nativeThumbPixels-width)/2, (nativeThumbPixels-height)/2
	return image.Rect(x, y, x+width, y+height)
}

func (s nativeIconStyle) thumbnailPNG(id IconID, ink color.NRGBA) []byte {
	icon := resolveAppIcon(s.pack, id, s.use())
	dst := image.NewNRGBA(image.Rect(0, 0, nativeThumbPixels, nativeThumbPixels))
	switch {
	case icon.raster != nil:
		bounds := icon.raster.Bounds()
		rect := fitNativeThumbGlyph(float64(bounds.Dx()), float64(bounds.Dy()))
		if rect.Empty() {
			return nil
		}
		draw.CatmullRom.Scale(dst, rect, icon.raster, bounds, draw.Over, nil)
	case icon.svg != nil:
		w, h := icon.svg.Size()
		rect := fitNativeThumbGlyph(float64(w), float64(h))
		if rect.Empty() {
			return nil
		}
		ink.A = 255
		draw.Draw(dst, rect, icon.svg.Image(rect.Dx(), rect.Dy(), ink), image.Point{}, draw.Src)
	default:
		return nil
	}
	return nativeIconPNG(dst)
}
