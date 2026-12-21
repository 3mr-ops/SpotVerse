package app

import (
	"fmt"
	"slices"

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
	top, bottom := ui.Hex("#333438").Alpha(.83), ui.Hex("#262629").Alpha(.90)
	edge := white.Alpha(.15)
	prefs := c.Preferences()
	high := prefs.HighContrast
	if high {
		top, bottom, edge = ui.Hex("#232326"), ui.Hex("#232326"), white.Alpha(.80)
	} else if prefs.ReduceTransparency {
		top.A, bottom.A = 255, 255
	}
	if card.Hovered() || card.FocusVisible() {
		edge = white.Alpha(.32)
		if high {
			edge = white
		}
	}
	rtl := c.Direction() == ui.RightToLeft
	card.Children(func() {
		covers, n, front := a.folderGalleryStack(f, known)
		bed := ui.Box(c.Key("sleeves")).FillWidth().AspectRatio(1).Radius(15).Clip().PassThrough().AccessHidden(true)
		if !high && !prefs.ReduceTransparency && a.settings.GlassIntensity > 0 {
			a.folderGlassBed(bed, front.art, edge)
		} else {
			bed.Gradient(top, bottom, 173).Border(1, edge)
		}
		if n == 0 {
			bed.Center().Children(func() {
				ink := white.Alpha(.36)
				if high {
					ink = white
				}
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
			bed.Draw(func(p *ui.Painter, r ui.Rect) { paintFolderGallerySleeves(p, r, covers, n, rtl, high) })
		}
		if !high && !prefs.ReduceTransparency {
			frost := backdrop(front.art)
			if a.settings.AppTheme == chromeThemeID {
				chromeTrim(card, 14, false)
			}
			bed.DrawOver(func(p *ui.Painter, r ui.Rect) { paintFolderFrontFlap(p, r, frost, covers[0], rtl) })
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

func paintFolderGallerySleeves(p *ui.Painter, r ui.Rect, covers [3]*ui.Bitmap, n int, rtl, high bool) {
	side := min(r.W, r.H)
	if side <= 0 {
		return
	}
	// Cover occupies 56% of the square and never tilts. Rear sleeves
	// cross at opposite angles, with symmetric margins around the cluster.
	// Work in normalized DIPs so the arrangement doesn't stretch on resize.
	type pose struct{ x, y, scale, angle float32 }
	poses := [3]pose{
		{folderFrontInset, folderFrontInset, folderFrontFraction, 0},
		{.132, .243, .543, -9},
		{.320, .203, .543, 9},
	}
	// The artwork is flat paper: a diffuse cast under the whole stack,
	// with no per-cover rim, dark extrusion, or raised border.
	x0, y0 := r.X+(r.W-side)*.5, r.Y+(r.H-side)*.5
	if !high {
		shadow := ui.Rect{X: x0 + side*.23, Y: y0 + side*.28, W: side * .54, H: side * .46}
		p.Shadow(shadow, side*.063, 0, side*.047, side*.078, 0, ui.Hex("#08090b").Alpha(.44))
	}
	for i := n - 1; i >= 0; i-- {
		a := poses[i]
		if rtl {
			a.x = 1 - a.x - a.scale
			a.angle = -a.angle
		}
		dst := ui.Rect{X: x0 + side*a.x, Y: y0 + side*a.y, W: side * a.scale, H: side * a.scale}
		corner := max(3, side*.018)
		cx, cy := dst.X+dst.W/2, dst.Y+dst.H/2
		p.Transform(ui.Rotation(a.angle), cx, cy, func() {
			p.Clip(dst, corner, func() { p.Image(covers[i], dst, ui.Cover) })
		})
	}
}

// The outline is in front of the existing paper sleeves. Reuse the
// artwork's already blurred companion only inside the flap; do not make
// a live backdrop filter, or change which artwork the folder requests.
func paintFolderFrontFlap(p *ui.Painter, r ui.Rect, frost, front *ui.Bitmap, rtl bool) {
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
	if frost != nil || front != nil {
		face := folderFrontBounds(r)
		p.ClipPath(f, func() {
			p.Clip(face, max(3, side*.018), func() {
				if frost != nil {
					p.Image(frost, face, ui.Cover)
				} else {
					p.ImageSoftened(front, face, 12)
				}
			})
		})
	}
	p.FillPathGradient(f, ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{
		{Color: ui.Hex("#D7E6F3").Alpha(.28), At: 0},
		{Color: ui.Hex("#526A83").Alpha(.35), At: .46},
		{Color: ui.Hex("#101C32").Alpha(.78), At: 1},
	}})
	p.StrokePathGradient(f, max(.8, side*.006), ui.LinearGradient{Angle: 180,
		From: ui.Hex("#E1EEFA").Alpha(.92), To: ui.Hex("#638BC4").Alpha(.63)})
}
