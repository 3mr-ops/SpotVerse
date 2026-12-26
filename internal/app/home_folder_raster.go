package app

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
)

// A Home row has no more than twelve cards. At typical 1x each 178px
// texture costs about 124 KiB; the DPI cap avoids retaining huge textures.
// A high-DPI tile above this bound simply retains the original renderer.
const homeFolderRasterLimit = 12
const homeFolderRasterMaxSide = 512

// A layer's appearance depends on artwork identity, direction and the actual
// flap colors. In particular it does not depend on the card's hover border,
// window position, scroll offset or the live glass material behind it.
type folderRasterArt struct {
	covers                   [3]*ui.Bitmap
	n                        int
	rtl, high, flap          bool
	top, bottom, glint, edge ui.Color
}

type folderRasterKey struct {
	art                  folderRasterArt
	width, height, scale float32
	inner                ui.Rect
	pw, ph               int
}

func folderRasterKeyFor(art folderRasterArt, r, inner ui.Rect, scale float32) (folderRasterKey, bool) {
	if art.n <= 0 || r.W <= 0 || r.H <= 0 || scale <= 0 {
		return folderRasterKey{}, false
	}
	w, h := int(math.Round(float64(r.W*scale))), int(math.Round(float64(r.H*scale)))
	if min(w, h) <= 0 || max(w, h) > homeFolderRasterMaxSide {
		return folderRasterKey{}, false
	}
	return folderRasterKey{art: art, width: r.W, height: r.H, scale: scale, inner: inner, pw: w, ph: h}, true
}

func (art folderRasterArt) paint(p *ui.Painter, r, inner ui.Rect) {
	inner.X += r.X
	inner.Y += r.Y
	paintFolderGallerySleeves(p, inner, art.covers, art.n, art.rtl, art.high, [3]float32{})
	if art.flap {
		paintFolderFrontFlap(p, r, art.covers, art.n, art.rtl, [3]float32{}, folderStackStyle{top: art.top, bottom: art.bottom, glint: art.glint, flapEdge: art.edge})
	}
}

type folderRasterEntry struct {
	key    folderRasterKey
	canvas *ui.Canvas
}

type folderRasterRequest struct {
	id  int
	key folderRasterKey
}

type homeFolderRasterCache struct {
	entries  map[int]*folderRasterEntry
	requests [homeFolderRasterLimit]folderRasterRequest
	n        int
	shelf    bool
	cardSize float32
	moving   bool
	warmedAt time.Time
}

func (v *homeFolderRasterCache) beginFrame() {
	clear(v.requests[:v.n])
	v.n = 0
	v.shelf = false
	v.cardSize = 0
}

func (v *homeFolderRasterCache) beginShelf(selected []playlistFolder, size float32) {
	v.shelf, v.cardSize = true, size
	// Retain only the current shelf page; unrelated pages and signed-out
	// account state never pin old source bitmaps or GPU textures.
	for id := range v.entries {
		keep := false
		for _, f := range selected {
			if f.ID == id {
				keep = true
				break
			}
		}
		if !keep {
			delete(v.entries, id)
		}
	}
}

func (v *homeFolderRasterCache) request(id int, art folderRasterArt, r, inner ui.Rect, scale float32) {
	key, ok := folderRasterKeyFor(art, r, inner, scale)
	if !ok {
		return
	}
	for i := 0; i < v.n; i++ {
		if v.requests[i].id == id {
			v.requests[i].key = key
			return
		}
	}
	if v.n < len(v.requests) {
		v.requests[v.n] = folderRasterRequest{id: id, key: key}
		v.n++
	}
}

func (v *homeFolderRasterCache) cached(id int, key folderRasterKey) *ui.Canvas {
	if entry := v.entries[id]; entry != nil && entry.key == key {
		return entry.canvas
	}
	return nil
}

// Use a single preparation budget across the page's prewarm callback and
// visible-card callbacks if a late measured size differs from the estimate.
// This also bounds paint-only frames and avoids simultaneous cold work.
func (v *homeFolderRasterCache) prepare(p *ui.Painter, id int, key folderRasterKey) *ui.Canvas {
	if canvas := v.cached(id, key); canvas != nil {
		return canvas
	}
	if v.moving || v.warmedAt == p.Now() {
		return nil
	}
	if v.entries == nil {
		v.entries = make(map[int]*folderRasterEntry, homeFolderRasterLimit)
	}
	entry := v.entries[id]
	if entry == nil {
		if len(v.entries) >= homeFolderRasterLimit {
			return nil
		}
		entry = &folderRasterEntry{}
		v.entries[id] = entry
	}
	if entry.canvas == nil || entry.key.pw != key.pw || entry.key.ph != key.ph {
		entry.canvas = ui.NewCanvas(key.pw, key.ph)
	}
	v.warmedAt = p.Now()
	entry.key = key
	entry.canvas.DrawAtScale(p, key.scale, func(cp *ui.Painter) {
		key.art.paint(cp, ui.Rect{W: key.width, H: key.height}, key.inner)
	})
	return entry.canvas
}

// Warm at most one expensive texture per idle repaint, from the Home page
// itself, so artwork below the viewport is ready before the listener scrolls
// there. No warmup is triggered by moving scroll frames. A missed texture
// falls through to the original paint; nothing goes blank or stale.
func (v *homeFolderRasterCache) warmOne(p *ui.Painter) {
	if v.moving {
		return
	}
	for _, req := range v.requests[:v.n] {
		if v.cached(req.id, req.key) != nil {
			continue
		}
		v.prepare(p, req.id, req.key)
		break
	}
	for _, req := range v.requests[:v.n] {
		if v.cached(req.id, req.key) == nil {
			p.After(30 * time.Millisecond)
			return
		}
	}
}

// The original sleeve painter uses the child rectangle, which excludes the
// bed's border; the original flap painter uses the bed rectangle itself.
// Preserve both local geometries when combining them into a single texture.
func folderRasterInner(outer, inner ui.Rect) ui.Rect {
	return ui.Rect{X: inner.X - outer.X, Y: inner.Y - outer.Y, W: inner.W, H: inner.H}
}

func (v *homeFolderRasterCache) paint(p *ui.Painter, id int, art folderRasterArt, r, inner ui.Rect, scale float32) {
	if key, ok := folderRasterKeyFor(art, r, inner, scale); ok {
		if canvas := v.cached(id, key); canvas != nil {
			p.Image(canvas.Bitmap(), r, ui.FillBox)
			return
		}
		// Measured bounds are authoritative after resize or a fractional
		// content zoom. Record them for the next idle warmup.
		v.request(id, art, r, inner, scale)
		if !v.moving {
			if canvas := v.prepare(p, id, key); canvas != nil {
				p.Image(canvas.Bitmap(), r, ui.FillBox)
				return
			}
			p.After(30 * time.Millisecond)
		}
	}
	art.paint(p, r, inner)
}
