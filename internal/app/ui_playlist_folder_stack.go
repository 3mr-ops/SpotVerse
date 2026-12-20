package app

import (
	"fmt"
	"slices"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

const folderGalleryGap = 18
const folderGalleryMinimum = 182
const folderGalleryMaximum = 268

// Full-size sleeves should not collapse into the same six-column grid
// as generic library cards. Leave the last short row at the leading edge.
func (a *app) playlistFolderGallery(c *ui.Context, folders []playlistFolder, known map[string]*spotify.Playlist) {
	w, _ := c.Size()
	if !a.materialShell() {
		w -= a.sidebarSize()
	}
	w = max(0, w-2*pagePad)
	columns := max(1, min(4, int((w+folderGalleryGap)/(folderGalleryMinimum+folderGalleryGap))))
	galleryWidth := min(w, float32(columns*folderGalleryMaximum+(columns-1)*folderGalleryGap))
	ui.Grid(c.Key("folder-cards")).Width(galleryWidth).MaxWidthPercent(100).AlignSelf(ui.Start).Columns(columns).
		Gap(folderGalleryGap).AlignItems(ui.Start).Children(func() {
		for _, f := range folders {
			a.playlistFolderCard(c.Key(f.ID), f, known)
		}
	})
}

func (a *app) playlistFolderCard(c *ui.Context, f playlistFolder, known map[string]*spotify.Playlist) {
	card := ui.ButtonBase(c).FillWidth().Column().FocusRing(true).Label(f.Name).Direction(c.Direction()).
		Description(fmt.Sprintf(l10n.T("Playlists: %d"), len(f.Playlists))).Justify(ui.Start).AlignItems(ui.Stretch).
		MinWidth(0).Gap(9).Radius(14).Tooltip(f.Name)
	if a.folders.returnCard == f.ID {
		card.Focus(ui.FocusOptions{})
		a.folders.returnCard = 0
	}
	top, bottom := ui.Hex("#39393d").Alpha(.86), ui.Hex("#26262a").Alpha(.96)
	edge := white.Alpha(.16)
	high := c.Preferences().HighContrast
	if high {
		top, bottom, edge = ui.Hex("#232326"), ui.Hex("#232326"), white.Alpha(.80)
	}
	if card.Hovered() || card.FocusVisible() {
		edge = white.Alpha(.32)
		if high {
			edge = white
		}
	}
	rtl := c.Direction() == ui.RightToLeft
	card.Children(func() {
		covers, n := a.folderGalleryImages(f, known)
		bed := ui.Box(c.Key("sleeves")).FillWidth().AspectRatio(1).Radius(15).Clip().
			Gradient(top, bottom, 160).Border(1, edge).PassThrough().AccessHidden(true)
		if n == 0 {
			bed.Center().Children(func() {
				ui.Box(c.Key("empty-sleeve")).Size(66, 66).Center().Radius(11).
					Background(white.Alpha(.055)).Border(1, white.Alpha(.11)).Children(func() {
					ink := white.Alpha(.49)
					if high {
						ink = white
					}
					mark := folderIcon
					if len(f.Playlists) > 0 {
						mark = iconCoverMode
					}
					ui.Icon(c, mark).Size(30, 30).TextColor(ink)
				})
			})
		} else {
			bed.Draw(func(p *ui.Painter, r ui.Rect) { paintFolderGallerySleeves(p, r, covers, n, rtl, high) })
		}
		metadataText(c.Key("name"), f.Name).FontSize(15).FontWeight(560).SingleLine().MinWidth(0).
			TextColor(a.pal.text).AccessHidden(true)
	})
	if card.Clicked() {
		a.selectPlaylistFolder(f.ID)
	}
}

// Never substitute a different playlist's art, generate fake covers, or
// start a loader. The first six entries give recent cache misses a few
// chances but bound the brush work for every folder.
func (a *app) folderGalleryImages(f playlistFolder, known map[string]*spotify.Playlist) ([3]*ui.Bitmap, int) {
	var covers [3]*ui.Bitmap
	n := 0
	for _, entry := range f.Playlists[:min(len(f.Playlists), 6)] {
		if pl := known[entry.URI]; pl != nil {
			if bmp := a.cachedFolderCover(pl.CoverURL); bmp != nil && !slices.Contains(covers[:n], bmp) {
				covers[n] = bmp
				n++
				if n == len(covers) {
					break
				}
			}
		}
	}
	return covers, n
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
		{.220, .220, .560, 0},
		{.132, .243, .543, -9},
		{.320, .203, .543, 9},
	}
	for i := n - 1; i >= 0; i-- {
		a := poses[i]
		if rtl {
			a.x = 1 - a.x - a.scale
			a.angle = -a.angle
		}
		x0, y0 := r.X+(r.W-side)*.5, r.Y+(r.H-side)*.5
		dst := ui.Rect{X: x0 + side*a.x, Y: y0 + side*a.y, W: side * a.scale, H: side * a.scale}
		corner := max(3, side*.018)
		cx, cy := dst.X+dst.W/2, dst.Y+dst.H/2
		p.Transform(ui.Rotation(a.angle), cx, cy, func() {
			if !high {
				p.Shadow(dst, corner, 0, side*.018, side*.035, 0, ui.Hex("#000000").Alpha(.45))
			}
			p.Fill(dst, ui.Hex("#242428"), corner)
			p.Clip(dst, corner, func() { p.Image(covers[i], dst, ui.Cover) })
			stroke := white.Alpha(.11)
			if high {
				stroke = white.Alpha(.9)
			}
			p.Stroke(dst, stroke, corner, 1)
		})
	}
}
