package app

import (
	"bytes"
	"fmt"
	"image"
	"os"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

type listCoverPreview struct {
	open             bool
	title, cover     string
	zoom, x, y       float32
	origin           ui.Rect
	started, closing time.Time
	progress         float32
}

func (a *app) openListCoverPreview(title, cover string, origin ui.Rect) {
	a.coverPreview = listCoverPreview{open: true, title: title, cover: cover, zoom: 1, origin: origin}
	a.redraw()
}

func coverPreviewEase(x float32) float32 {
	x = max(0, min(1, x))
	return x * x * (3 - 2*x)
}

const coverPreviewDuration = 300 * time.Millisecond

func (d *listCoverPreview) transition(now time.Time, reduced bool) float32 {
	if !d.open || (reduced && !d.closing.IsZero()) {
		return 0
	}
	if reduced {
		return 1
	}
	if !d.closing.IsZero() {
		return d.progress * (1 - coverPreviewEase(float32(now.Sub(d.closing))/float32(coverPreviewDuration)))
	}
	if d.started.IsZero() {
		return 0
	}
	return coverPreviewEase(float32(now.Sub(d.started)) / float32(coverPreviewDuration))
}
func (a *app) coverPreviewLayer(c *ui.Context) {
	d := &a.coverPreview
	if !d.open || d.cover == "" || a.art == nil {
		return
	}
	now := c.Now()
	if d.started.IsZero() {
		d.started = now
	}
	reduced := c.Preferences().ReduceMotion
	t := d.transition(now, reduced)
	if !d.closing.IsZero() && (reduced || now.Sub(d.closing) >= coverPreviewDuration) {
		*d = listCoverPreview{}
		c.After(1 * time.Millisecond)
		return
	}
	if t < 1 {
		c.PacedAnimationFrame(activePaintFPS)
	}
	dialog := true
	ui.DialogBase(c.Key("album-cover-preview"), &dialog, func(backdrop, panel ui.Element) {
		w, h := c.Size()
		side := max(float32(48), min(660, w-52, h-52))
		origin := d.origin
		if origin.W <= 0 || origin.H <= 0 {
			origin = ui.Rect{X: (w - side) / 2, Y: (h - side) / 2, W: side, H: side}
		}
		size := origin.W + (side-origin.W)*t
		x := (origin.X + origin.W/2 - w/2) * (1 - t)
		y := (origin.Y + origin.H/2 - h/2) * (1 - t)
		backdrop.Background(ui.RGBA(0, 0, 0, .66*t))
		panel.Size(size, size).Translate(x, y).Center()
		pixels := max(1400, artPixels(side*2, c.PixelScale()))
		preview := a.art.getOriginalCover(d.cover, pixels, false)
		bmp := bitmap(preview)
		if bmp == nil {
			fallback := a.art.getCover(d.cover, 600, false)
			bmp = bitmap(fallback)
			// Cache completions invalidate the window through app.post.
			// A still loading preview doesn't need its own poll timer.
		}
		zoom := func(mult float32) {
			d.zoom = min(4, max(1, d.zoom*mult))
			if d.zoom == 1 {
				d.x, d.y = 0, 0
			}
			a.redraw()
		}
		viewport := ui.Box(c.Key("cover-image-viewport")).Size(size, size).Clip().Center().Radius(10).
			Label(l10n.T("Cover preview"))
		viewport.ContextMenu(func(m *ui.Menu) {
			if m.Item(l10n.T("Save image as.")).Chosen() {
				a.saveListCover(d.title, d.cover)
			}
			if m.Item(l10n.T("Zoom in")).Chosen() {
				zoom(1.25)
			}
			if m.Item(l10n.T("Zoom out")).Chosen() {
				zoom(0.8)
			}
		})
		if bmp == nil {
			return
		}
		z := 1 + (d.zoom-1)*t
		limit := size * (z - 1) / 2
		if dx, dy, dragged := viewport.Dragged(); dragged && d.closing.IsZero() {
			d.x, d.y = d.x+dx, d.y+dy
			a.redraw()
		}
		xPan, yPan := max(-limit, min(limit, d.x*t)), max(-limit, min(limit, d.y*t))
		if t == 1 {
			d.x, d.y = xPan, yPan
		}
		viewport.Children(func() {
			ui.Image(c.Key("cover-preview-image"), bmp).Size(size, size).Fit(ui.Contain).
				Scale(z, z).Translate(xPan, yPan).PassThrough()
		})
	})
	if !dialog && d.closing.IsZero() {
		d.closing, d.progress = now, t
		if reduced {
			c.After(time.Millisecond)
		} else {
			c.PacedAnimationFrame(activePaintFPS)
		}
	}
}
func (a *app) saveListCover(title, source string) {
	parent := a.win
	dir := appearanceDir(a.settings.path)
	go func() {
		var data []byte
		var format string
		for _, url := range spotify.CoverSources(spotify.Sized(source, 2304), source) {
			var pixels []byte
			var err error
			if strings.HasPrefix(url, appearancePrefix) {
				pixels, err = appearancePictureBytes(dir, url)
			} else {
				pixels, err = spotify.Fetch(url)
			}
			if err != nil {
				continue
			}
			_, kind, err := image.DecodeConfig(bytes.NewReader(pixels))
			if err == nil {
				data, format = pixels, kind
				break
			}
		}
		if len(data) == 0 {
			mygo.RunOnMain(func() { a.toast = l10n.T("Could not load cover art to save."); a.redraw() })
			return
		}
		ext := format
		if ext == "jpeg" {
			ext = "jpg"
		}
		name := strings.Map(func(r rune) rune {
			if r < 32 || strings.ContainsRune("<>:\"/\\|?*", r) {
				return '-'
			}
			return r
		}, title)
		name = strings.Trim(name, " .")
		if name == "" {
			name = "cover"
		}
		path, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
			Parent: parent, Title: l10n.T("Save image as…"), DefaultPath: fmt.Sprintf("%s.%s", name, ext),
		})
		if err == nil && path == "" {
			return
		}
		if err == nil {
			err = os.WriteFile(path, data, 0600)
		}
		message := l10n.T("Cover image saved.")
		if err != nil {
			message = l10n.T("Could not save cover image.")
		}
		mygo.RunOnMain(func() { a.toast = message; a.redraw() })
	}()
}
