package app

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/l10n"
)

type appearanceEditButton func(key, label string, primary, disabled bool) bool

// Draft bitmaps are from the picker or the same bounded local cache used
// by the artist page. No source path, provider writes, or network request
// is needed to move a layer.
func (a *app) artistCompositionBitmaps(c *ui.Context, d *appearanceEditor) (picture, title *ui.Bitmap, ink, tint ui.Color, inkBounds ui.Rect, provider artistPanorama) {
	picture, title = d.thumb, d.wordmarkThumb
	ink = d.wordmarkInk
	inkBounds = d.wordmarkBounds
	tint = a.pal.accent
	if a.art == nil {
		return
	}
	a.art.appearanceDir = appearanceDir(a.settings.path)
	if picture == nil && d.picture != "" {
		ar := a.art.getCover(appearancePrefix+d.picture, 640, false)
		picture = bitmap(ar)
		if ar != nil && ar.tint.A != 0 {
			tint = ar.tint
		}
	}
	if picture == nil && d.picture == "" && len(d.picked) == 0 {
		// If only the title is being edited, preview the exact cached
		// provider panorama/portrait. The provider layer is not draggable.
		provider = a.cachedArtistPanorama(a.artists[d.uri])
		picture = bitmap(provider.art)
		if provider.art != nil && provider.art.tint.A != 0 {
			tint = provider.art.tint
		}
	}
	if title == nil && d.wordmark != "" {
		ar := a.art.getCover(appearanceWordmarkPrefix+d.wordmark, 640, false)
		title = bitmap(ar)
		if ar != nil {
			ink = ar.wordmarkInk
			inkBounds = ar.wordmarkBounds
		}
	}
	if ink.A == 0 {
		ink = ui.RGB(255, 255, 255)
	}
	return
}

// Image and PNG use the precise same geometry helpers as the actual
// spotlight page. Selected layer handles both drag and keyboard sliders;
// nothing persists until the existing appearance Save button is chosen.
func (a *app) artistCompositionEditor(c *ui.Context, d *appearanceEditor, button appearanceEditButton) {
	p := a.pal
	photo, title, ink, tint, inkBounds, provider := a.artistCompositionBitmaps(c, d)
	hasPhoto := d.picture != "" || len(d.picked) > 0
	hasTitle := d.wordmark != "" || len(d.wordmarkPicked) > 0
	if !hasPhoto {
		d.layoutTitle = true
	} else if !hasTitle {
		d.layoutTitle = false
	}
	ui.Row(c.Key("layer-picker")).Gap(6).Wrap().Children(func() {
		if button("select-photo", "Move picture", !d.layoutTitle, !hasPhoto) {
			d.layoutTitle = false
		}
		if button("select-title", "Move title image", d.layoutTitle, !hasTitle) {
			d.layoutTitle = true
		}
	})
	ui.Text(c, l10n.T("Drag the selected layer to reposition it.")).FontSize(12).TextColor(p.muted)
	winW, winH := c.Size()
	heroW := max(1, winW-a.sidebarSize()-a.materialCompanion.width)
	pg := a.artists[d.uri]
	heroH := artistHeaderHeight(heroW, winH, hasPhoto || pg != nil && (pg.Banner != "" || pg.Avatar != ""))
	pad := min(float32(38), max(14, heroW*.034))
	previewW := min(float32(588), max(148, winW-74))
	// Preview scales uniformly, even in narrow RTL windows.
	k := min(previewW/heroW, max(72, winH*.36)/heroH)
	previewW = heroW * k
	previewH := heroH * k
	rtl := c.Direction() == ui.RightToLeft
	photoPose, titlePose := artistPlacementOrDefault(d.photoLayout, false), artistPlacementOrDefault(d.titleLayout, true)
	var photoG, titleG layerGeometry
	if photo != nil {
		iw, ih := photo.Size()
		photoG = artistPhotoGeometry(heroW, heroH, iw, ih, photoPose, rtl)
	}
	if title != nil {
		iw, ih := title.Size()
		top, _ := a.insets(c)
		titleG = artistTitleGeometry(heroW, heroH, top, iw, ih, titlePose, rtl, inkBounds, artistTitleControlRegion(c, a.artists[d.uri], heroW, heroH, pad))
	}
	bed := paletteSurface(p.bg, tint, p.text, .24)
	if c.Preferences().HighContrast {
		bed = p.bg
	}
	canvas := ui.Box(c.Key("artist-layout-preview")).Width(previewW).Height(previewH).AlignSelf(ui.Center).Radius(8).Clip().Background(bed).Border(1, p.hairline)
	canvas.Children(func() {
		if photo != nil {
			if provider.portrait && !hasPhoto {
				paintArtistPortraitPanorama(c, photo, backdrop(provider.art), bed, previewW, previewH, rtl)
			} else {
				paintArtistLayer(c.Key("preview-photo"), photo, scaledLayerRect(photoG.rect, k))
			}
		}
		angle := float32(90)
		if rtl {
			angle = 270
		}
		shade := ui.RGB(4, 9, 15)
		if paletteReadableOn(bed).R == 0 {
			shade = ui.RGB(248, 249, 250)
		}
		overlay := func(stops []ui.GradientStop, angle float32) {
			ui.Box(c).Absolute().Top(0).Left(0).Bottom(0).Right(0).LinearGradient(ui.LinearGradient{Angle: angle, Stops: stops}).PassThrough()
		}
		overlay([]ui.GradientStop{{Color: shade.Alpha(.72), At: 0}, {Color: shade.Alpha(.38), At: .4}, {Color: shade.Alpha(0), At: .82}}, angle)
		if provider.portrait && !hasPhoto {
			overlay([]ui.GradientStop{{Color: bed.Alpha(0), At: 0}, {Color: bed.Alpha(.08), At: .42}, {Color: bed.Alpha(.70), At: .84}, {Color: bed, At: 1}}, 180)
		} else {
			overlay([]ui.GradientStop{{Color: bed.Alpha(0), At: 0}, {Color: bed.Alpha(.08), At: .26}, {Color: bed.Alpha(.78), At: .79}, {Color: bed, At: 1}}, 180)
		}
		name := d.title
		if name == "" {
			name = d.original
		}
		if title != nil {
			artistPositionedTitle(c.Key("preview-title"), title, ink, bed, c.Preferences().HighContrast, scaledTitleGeometry(titleG, k), name)
		} else {
			metadataText(c, name).Absolute().Start(pad * k).End(pad * k).Bottom(100 * k).FontSize(max(12, artistTitleSize(heroW, heroH)*k)).FontWeight(700).MaxLines(1).TextColor(paletteReadableOn(bed)).PassThrough()
		}
		// Preview the real titlebar exclusion as a dimmed overlay; title
		// positioning begins just below it, not underneath app chrome.
		top, _ := a.insets(c)
		ui.Box(c.Key("titlebar-guide")).Absolute().Top(0).Left(0).Right(0).Height(top * k).Background(bed.Alpha(.75)).PassThrough()
		// Non-interactive cue for the control strip reserved on the actual page.
		ui.Row(c.Key("controls-guide")).Absolute().Start(pad * k).Bottom(16 * k).Gap(max(3, 8*k)).PassThrough().Children(func() {
			for i := range 5 {
				ui.Box(c.Key(i)).Size(max(9, 36*k), max(9, 36*k)).Radius(999).Background(paletteReadableOn(bed).Alpha(.18)).PassThrough()
			}
		})
		g := photoG
		if d.layoutTitle {
			g = titleG
		}
		r := scaledLayerRect(g.rect, k)
		if r.W > 0 && r.H > 0 {
			// Outline is deliberately clipped with the preview, not persisted.
			ui.Box(c.Key("selected-layer-outline")).Absolute().Left(r.X).Top(r.Y).Size(r.W, r.H).Border(1, p.accent).PassThrough()
		}
		drag := ui.Box(c.Key("composition-drag")).Absolute().Top(0).Bottom(0).Left(0).Right(0).Cursor(ui.CursorGrab).Label(l10n.T("Artist layout preview"))
		if drag.Dragging() {
			drag.Cursor(ui.CursorGrabbing)
		}
		if dx, dy, ok := drag.Dragged(); ok && k > 0 && (dx != 0 || dy != 0) {
			if d.layoutTitle && hasTitle {
				d.titleLayout = dragArtistPlacement(titlePose, titleG, dx/k, dy/k, rtl)
			}
			if !d.layoutTitle && hasPhoto {
				d.photoLayout = dragArtistPlacement(photoPose, photoG, dx/k, dy/k, rtl)
			}
			a.redraw()
		}
	})
	pose := photoPose
	available := hasPhoto && photo != nil
	if d.layoutTitle {
		pose = titlePose
		available = hasTitle && title != nil
	}
	set := func() {
		pose.Set = true
		if d.layoutTitle {
			d.titleLayout = pose
		} else {
			d.photoLayout = pose
		}
	}
	slider := func(key, label string, v *float64, lo, hi, step float64) {
		ui.Row(c.Key(key)).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
			ui.Text(c, l10n.T(label)).Width(135).FontSize(12).TextColor(p.muted)
			if ui.Slider(c.Key("value"), v, lo, hi).Step(step).Grow(1).MinWidth(0).Label(l10n.T(label)).Disabled(!available).Changed() {
				set()
				a.redraw()
			}
			ui.Text(c, fmt.Sprintf("%d%%", int(*v*100+.5))).FontSize(12).Width(44).SingleLine()
		})
	}
	slider("scale", "Size", &pose.Scale, .35, 4, .025)
	slider("horizontal", "Horizontal position", &pose.X, 0, 1, .01)
	slider("vertical", "Vertical position", &pose.Y, 0, 1, .01)
	if button("reset-placement", "Reset placement", false, !available) {
		if d.layoutTitle {
			d.titleLayout = artistPlacement{}
		} else {
			d.photoLayout = artistPlacement{}
		}
	}
}
