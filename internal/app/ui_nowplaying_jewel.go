package app

import (
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

const jewelCaseMode = "jewel-case"

var iconJewelCase = strokeIcon(`<rect x="2" y="5" width="20" height="14" rx="1"/><path d="M10 5v14M4 9h4m-4 3h4m-4 3h4"/><circle cx="16" cy="12" r="4.3"/><circle cx="16" cy="12" r="1.1"/>`)

// The opt-in experiment takes over only where the actual open case fits.
// Stage, video, portrait and compact views retain their existing layouts.
func (a *app) jewelCaseActive(w, h float32) bool {
	return a.lyricsVisualizerMode() == jewelCaseMode && w >= 1040 && h >= 580 &&
		a.npPane != paneStage && a.pl.Current() != nil && !a.pl.Current().Episode &&
		!(a.pl.ShowsVideo() && a.mvPage() != nil)
}

type jewelTones struct {
	bed, plate, paper, rim, shine, action, ink, muted ui.Color
	solid                                             bool
}

func jewelCaseColors(tint ui.Color, prefs ui.Preferences) jewelTones {
	d := jewelTones{
		bed:    ui.Hex("#090e17").Mix(tint, .18),
		plate:  ui.Hex("#13202c").Mix(tint, .29),
		paper:  ui.Hex("#161b23").Mix(tint, .13),
		rim:    ui.Hex("#8bacbf").Mix(tint, .25),
		shine:  ui.Hex("#e2f5ff").Mix(tint, .12),
		action: ui.Hex("#e2f5ff").Mix(tint, .36),
		ink:    white, muted: ui.Hex("#bac9d6"),
		solid: prefs.HighContrast || prefs.ReduceTransparency,
	}
	if prefs.HighContrast {
		d.bed, d.plate, d.paper = ui.Hex("#080808"), ui.Hex("#141414"), ui.Hex("#111111")
		d.rim, d.shine, d.action, d.ink, d.muted = white, white, white, white, white
	}
	return d
}

func jewelCaseBackdrop(c *ui.Context, tint ui.Color) {
	d := jewelCaseColors(tint, c.Preferences())
	bed := ui.Box(c.Key("jewel-case-backdrop")).Absolute().Top(0).Left(0).Right(0).Bottom(0).
		Background(d.bed).PassThrough().AccessHidden(true)
	if !d.solid {
		bed.LinearGradient(ui.LinearGradient{Angle: 139, Stops: []ui.GradientStop{
			{Color: d.bed.Mix(tint, .18), At: 0},
			{Color: d.bed.Mix(d.plate, .52), At: .46},
			{Color: d.bed, At: 1},
		}})
	}
}

type jewelLayout struct{ width, reader, side, spine, gap float32 }

func jewelCaseLayout(w, h float32) jewelLayout {
	inset := min(64, max(19, w*.03))
	width := min(1740, w-2*inset)
	gap := min(28, max(16, w*.018))
	reader := min(535, max(300, width*.32))
	spine := float32(22)
	side := min(530, (width-reader-gap-spine)*.5, max(180, h-235))
	return jewelLayout{width, reader, side, spine, gap}
}

// Only use catalog data already cached for this exact album. Without that
// list, the booklet identifies the actual matching queue tracks and can
// explicitly ask for the normal album metadata request. Never fabricate
// track names/order or replace the queue when merely opening the view.
type jewelListState struct {
	list   ui.ListState
	album  string
	full   bool
	active int
}

type jewelBooklet struct {
	tracks       []spotify.Track
	queueIndices []int
	album        *spotify.Playlist
	active       int
}

func (a *app) jewelBook(tr *spotify.Track) jewelBooklet {
	book := jewelBooklet{active: -1}
	if tr.Album.ID != "" {
		if album := a.playlists[tr.Album.ID]; album != nil && album.ID == tr.Album.ID && len(album.Tracks) > 0 {
			book.album, book.tracks = album, album.Tracks
			for i := range book.tracks {
				if sameJewelTrack(tr, &book.tracks[i]) {
					book.active = i
					break
				}
			}
			return book
		}
	}
	// Queue indexes (not play-order offsets) are retained for Jump. This
	// preserves the real queue even in shuffled playlists and duplicates.
	q := a.pl.Queue()
	order, at := a.pl.PlayOrder()
	activeQueue := -1
	if at >= 0 && at < len(order) {
		activeQueue = order[at]
	}
	for i := range q {
		song := &q[i]
		if tr.Album.ID == "" && i != activeQueue || tr.Album.ID != "" && song.Album.ID != tr.Album.ID {
			continue
		}
		if i == activeQueue {
			book.active = len(book.tracks)
		}
		book.tracks = append(book.tracks, *song)
		book.queueIndices = append(book.queueIndices, i)
	}
	if len(book.tracks) == 0 {
		book.tracks = []spotify.Track{*tr}
		book.queueIndices = []int{-1}
		book.active = 0
	}
	return book
}

func sameJewelTrack(a, b *spotify.Track) bool {
	return a.ID != "" && a.ID == b.ID || a.LinkedFrom != "" && (a.LinkedFrom == b.ID || a.LinkedFrom == b.LinkedFrom) || b.LinkedFrom != "" && b.LinkedFrom == a.ID
}

func (a *app) jewelPlayTrack(book jewelBooklet, index int) {
	if index < 0 || index >= len(book.tracks) || !book.tracks[index].Playable() {
		return
	}
	if index == book.active {
		a.pl.TogglePlay()
		return
	}
	if book.album != nil {
		// If there is a matching track in the existing queue, jumping keeps
		// shuffle and Up Next. A track outside the queue explicitly starts
		// its actual album using the existing app collection flow.
		for i, song := range a.pl.Queue() {
			if sameJewelTrack(&book.tracks[index], &song) && song.Playable() {
				a.pl.Jump(i)
				return
			}
		}
		a.playCollection(spotify.HomeItem{List: book.album}, book.tracks, index)
		return
	}
	if i := book.queueIndices[index]; i >= 0 {
		a.pl.Jump(i)
	}
}

func (a *app) jewelCaseContent(c *ui.Context, tr *spotify.Track, art *artwork, tint ui.Color, w, h float32) {
	d := jewelCaseColors(tint, c.Preferences())
	l := jewelCaseLayout(w, h)
	book := a.jewelBook(tr)
	ui.Row(c.Key("jewel-case-content")).Grow(1).MinHeight(0).Width(l.width).AlignSelf(ui.Center).Gap(l.gap).Padding(12, 0, 0, 0).AlignItems(ui.Stretch).Children(func() {
		stage := ui.Column(c.Key("jewel-stage")).Grow(1).Basis(0).MinWidth(0).Center().Gap(14).Clip()
		if !d.solid {
			stage.Draw(func(p *ui.Painter, r ui.Rect) { paintJewelStack(p, r, d, l.side) })
		}
		stage.Children(func() {
			ui.Row(c.Key("open-jewel-case")).Size(l.side*2+l.spine, l.side).AlignItems(ui.Stretch).
				Role(ui.RoleGroup).Label(l10n.T("CD case")).Children(func() {
				a.jewelLid(c, tr, book, d, l.side)
				a.jewelSpine(c, tr, d, l.spine, l.side)
				a.jewelTray(c, bitmap(art), d, l.side)
			})
			// A small physical catalog tag, not a second transport bar.
			ui.Row(c.Key("jewel-catalog-tag")).AlignSelf(ui.Center).MaxWidth(l.side*1.9).AlignItems(ui.Center).Gap(9).Padding(7, 12).Radius(999).
				Border(1, d.rim.Alpha(.48)).Background(d.paper).Children(func() {
				ui.Box(c).Size(6, 6).Radius(3).Background(d.action)
				ui.Text(c, l10n.T("CD case (experimental)")).FontSize(11).FontWeight(650).TextColor(d.action).Shrink(0)
				ui.Box(c).Width(1).Height(15).Background(d.rim.Alpha(.38)).Shrink(0)
				metadataText(c.Key("playing-title"), tr.Name).FontSize(11).FontWeight(650).TextColor(d.ink).SingleLine().MinWidth(0).Shrink(1)
			})
		})
		reader := ui.Column(c.Key("jewel-companion")).Width(l.reader).Shrink(0).MinHeight(0).
			Padding(12, 14, 0, 11).Radius(20).Clip().Border(1, d.rim.Alpha(.49)).
			Background(d.paper)
		if !d.solid {
			reader.LinearGradient(ui.LinearGradient{Angle: 160, Stops: []ui.GradientStop{
				{Color: d.plate.Mix(d.shine, .06), At: 0},
				{Color: d.paper, At: .48},
				{Color: d.bed.Mix(d.plate, .22), At: 1},
			}})
		}
		reader.Children(func() {
			label := l10n.T("Up next")
			if a.npPane == paneLyrics {
				label = lyricsName(tr)
			}
			ui.Row(c.Key("jewel-readout-title")).Gap(7).AlignItems(ui.Center).Height(30).PaddingX(5).Children(func() {
				ui.Box(c).Size(5, 5).Radius(2.5).Background(d.action)
				ui.Text(c, label).TextColor(d.action).FontSize(15).FontWeight(700).Role(ui.RoleHeading).Level(2)
			})
			ui.Divider(c).Background(d.rim.Alpha(.33))
			ui.Column(c.Key(a.npPane)).Grow(1).MinHeight(0).Clip().PaddingTop(4).Children(func() {
				if a.npPane == paneLyrics {
					a.lyricsPaneStyled(c, tr, h, true)
				} else {
					a.queuePane(c)
				}
			})
		})
	})
	// Use the real seek/transport/volume and Connect affordances already
	// shared by the listening view. Track switching never creates a player.
	dock := deepGlassColors(tint, c.Preferences())
	dock.ink, dock.action, dock.secondary, dock.reader, dock.bed, dock.rim = d.ink, d.action, d.muted, d.paper, d.bed, d.rim.Alpha(.5)
	a.deepGlassDock(c.Key("jewel-transport"), tr, tint, dock, l.width)
}

func (a *app) jewelLid(c *ui.Context, tr *spotify.Track, book jewelBooklet, d jewelTones, side float32) {
	lid := ui.Column(c.Key("jewel-case-lid")).Size(side, side).Shrink(0).Radius(5).Padding(11).
		Background(d.plate).Border(1.2, d.rim).DrawOver(func(p *ui.Painter, r ui.Rect) { paintJewelFrame(p, r, d) })
	if !d.solid {
		lid.Shadow(0, 9, 15, -3, d.bed.Alpha(.68))
	}
	// The booklet pivots around the physical hinge for one short entrance;
	// it does not rebuild continuously after settling. The transform
	// carries hit testing with the visible flap.
	if !c.Preferences().ReduceMotion {
		entered := ui.Local(lid, "hinge-entered", func() bool { return false })
		target := float32(0)
		if !*entered {
			target, *entered = -72, true
			c.AnimationFrame()
		}
		origin := float32(1)
		if c.Direction() == ui.RightToLeft {
			origin, target = 0, -target
		}
		angle := lid.AnimateTo("hinge-angle", target, ui.Animation{Duration: 440 * time.Millisecond, Ease: ui.EaseInOut})
		lid.TransformOrigin(origin, .5).Transform(ui.RotationY(angle).Then(ui.Perspective(1050)))
	}
	lid.Children(func() {
		// A matte dark paper insert inside the glossy transparent lid.
		insert := ui.Column(c.Key("jewel-booklet")).Fill().Padding(13, 13, 8, 13).Gap(6).Clip().
			Background(d.paper).Border(.7, d.rim.Alpha(.32))
		if !d.solid {
			insert.LinearGradient(ui.LinearGradient{Angle: 120, Stops: []ui.GradientStop{
				{Color: d.paper.Mix(d.shine, .07), At: 0}, {Color: d.paper, At: .38}, {Color: d.bed, At: 1},
			}})
		}
		insert.Children(func() {
			albumName := tr.Album.Name
			if albumName == "" {
				albumName = tr.Name
			}
			metadataText(c.Key("jewel-album-title"), albumName).FontSize(min(23, max(15, side*.05))).FontWeight(760).TextColor(d.ink).MaxLines(2)
			artist := tr.ArtistNames()
			if book.album != nil && len(book.album.Artists) > 0 {
				names := make([]string, len(book.album.Artists))
				for i, a := range book.album.Artists {
					names[i] = a.Name
				}
				artist = strings.Join(names, ", ")
			}
			if artist != "" {
				metadataText(c, artist).FontSize(12).TextColor(d.muted).SingleLine()
			}
			label := l10n.T("Album tracks")
			if book.album == nil {
				label = l10n.T("Tracks in queue")
			}
			ui.Row(c.Key("jewel-booklet-label")).AlignItems(ui.Center).Gap(5).Children(func() {
				ui.Text(c, label).Grow(1).MinWidth(0).SingleLine().FontSize(11).TextColor(d.muted)
				ui.Text(c, fmt.Sprint(len(book.tracks))).FontSize(11).FontFeatures("tnum").TextColor(d.action)
			})
			ui.Divider(c).Background(d.rim.Alpha(.4))
			// Retain the real cached album order. The fallback names only
			// matching entries from the queue, not a purported full release.
			// Virtual rows keep a long catalog out of the paint path. Follow
			// a changed current song only; manual scrolling stays untouched.
			state := ui.Local(insert, "jewel-index", func() jewelListState { return jewelListState{active: -1} })
			if state.album != tr.Album.ID || state.full != (book.album != nil) {
				*state = jewelListState{album: tr.Album.ID, full: book.album != nil, active: -1}
			}
			if state.active != book.active && book.active >= 0 {
				state.list.ScrollIntoView(book.active)
			}
			state.active = book.active
			ui.List(c.Key("jewel-track-scroll"), &state.list, len(book.tracks), func(i int) {
				song := book.tracks[i]
				active := i == book.active
				row := ui.ButtonBase(c.Key(i)).Height(27).FillWidth().Gap(7).Radius(4).PaddingX(4).
					AlignItems(ui.Center).Label(song.Name).AccessSelected(active).FocusRing(true).Disabled(!song.Playable())
				if active {
					row.Background(d.action.Alpha(.16))
				} else if row.Hovered() || row.FocusVisible() {
					row.Background(d.rim.Alpha(.12))
				}
				row.Children(func() {
					ui.Box(c).Width(2).Height(17).Radius(1).Background(func() ui.Color {
						if active {
							return d.action
						}
						return ui.Transparent
					}())
					ui.Box(c).Width(19).Height(18).Center().Children(func() {
						if active {
							icon := iconPlay
							if a.pl.Playing() {
								icon = iconPause
							}
							identityIconAt(c, icon, 13).TextColor(d.action)
						} else {
							ui.Text(c, fmt.Sprint(i+1)).FontSize(10).FontFeatures("tnum").TextColor(d.muted)
						}
					})
					metadataText(c.Key("jewel-track"), song.Name).Grow(1).MinWidth(0).SingleLine().FontSize(12.5).TextColor(d.ink)
					ui.Text(c, clock(song.Length())).FontSize(10.5).FontFeatures("tnum").TextColor(d.muted)
				})
				if row.Clicked() {
					a.jewelPlayTrack(book, i)
				}
			}).Grow(1).MinHeight(0).Gap(1)
			if book.album == nil && validVisualizerAlbum(tr.Album.ID) {
				if a.loadingPl[tr.Album.ID] {
					ui.Text(c, l10n.T("Loading…")).FontSize(11).TextColor(d.muted)
				} else {
					b := ui.ButtonBase(c.Key("jewel-load-album")).Label(l10n.T("Load album tracks")).AlignSelf(ui.Start).Radius(4).Padding(4, 7).Background(d.rim.Alpha(.16))
					b.Children(func() { ui.Text(c, l10n.T("Load album tracks")).FontSize(11).TextColor(d.action) })
					if b.Clicked() {
						a.loadPlaylist(tr.Album.ID, false)
					}
				}
			}
		})
	})
}

func (a *app) jewelSpine(c *ui.Context, tr *spotify.Track, d jewelTones, width, side float32) {
	spine := ui.Box(c.Key("jewel-hinge")).Size(width, side).Shrink(0).Background(d.bed.Mix(d.plate, .5)).
		Border(1, d.rim.Alpha(.7)).Center()
	if !d.solid {
		spine.LinearGradient(ui.LinearGradient{Angle: 90, Stops: []ui.GradientStop{
			{Color: d.rim.Alpha(.9), At: 0}, {Color: d.bed, At: .13}, {Color: d.plate, At: .5}, {Color: d.shine.Alpha(.73), At: .88}, {Color: d.bed, At: 1},
		}})
	}
	spine.Children(func() {
		name := tr.Album.Name
		if name == "" {
			name = tr.Name
		}
		metadataText(c, name).SingleLine().Width(side - 40).FontSize(10.5).FontWeight(720).TextColor(d.ink).
			TextAlign(ui.Center).Transform(ui.Rotation(-90))
	})
}

// Two unprinted acrylic cases frame the open album as a quiet shelf motif.
// They contain no fabricated albums or background photos and neither
// fetches artwork or participates in input or the playback animation.
func paintJewelStack(p *ui.Painter, r ui.Rect, d jewelTones, side float32) {
	cy := r.Y + r.H*.47
	n := side * .67
	for i, angle := range []float32{-14, 17} {
		x, y := r.X+side*.07, cy-side*.71
		if i == 1 {
			x, y = r.X+r.W-n-side*.035, cy+side*.045
		}
		b := ui.Rect{X: x, Y: y, W: n, H: n}
		p.Transform(ui.Rotation(angle), b.X+n*.5, b.Y+n*.5, func() {
			p.Fill(b, d.bed.Mix(d.plate, .76).Alpha(.86), 5)
			p.Stroke(b, d.rim.Alpha(.61), 5, 1.3)
			p.Stroke(insetLiquidRect(b, 4), d.shine.Alpha(.36), 3, .9)
			disc := insetLiquidRect(b, n*.06)
			p.FillConicGradient(disc, ui.ConicGradient{Center: ui.Point{X: .5, Y: .5}, Stops: []ui.GradientStop{
				{Color: d.rim.Alpha(.45), At: 0}, {Color: d.shine.Alpha(.58), At: .18},
				{Color: d.plate, At: .36}, {Color: d.shine.Alpha(.38), At: .61},
				{Color: d.rim.Alpha(.29), At: 1},
			}}, disc.W*.5)
			p.Stroke(disc, d.shine.Alpha(.37), disc.W*.5, 1)
			hub := insetLiquidRect(b, n*.42)
			p.Fill(hub, d.bed, hub.W*.5)
			p.Stroke(hub, d.shine.Alpha(.53), hub.W*.5, 1)
		})
	}
}

func paintJewelFrame(p *ui.Painter, r ui.Rect, d jewelTones) {
	p.Stroke(insetLiquidRect(r, 2), d.shine.Alpha(.43), 4, .9)
	p.Stroke(insetLiquidRect(r, 7), d.rim.Alpha(.35), 2, 1)
	if !d.solid {
		p.FillGradient(ui.Rect{X: r.X + 6, Y: r.Y + 2, W: r.W - 12, H: 3}, ui.LinearGradient{Angle: 90, Stops: []ui.GradientStop{
			{Color: d.shine.Alpha(.55), At: 0}, {Color: d.rim.Alpha(.13), At: .36},
			{Color: d.shine.Alpha(.68), At: .72}, {Color: d.rim.Alpha(.17), At: 1},
		}}, 1)
		p.FillGradient(ui.Rect{X: r.X + 2, Y: r.Y + 6, W: 3, H: r.H - 12}, ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{
			{Color: d.shine.Alpha(.58), At: 0}, {Color: d.rim.Alpha(.15), At: .54}, {Color: d.shine.Alpha(.62), At: 1},
		}}, 1)
	}
	// Moulded locking tabs cast small dark seams, with specular lines.
	for _, y := range []float32{r.Y + 2, r.Y + r.H - 6} {
		for _, x := range []float32{r.X + r.W*.18, r.X + r.W*.76} {
			p.Fill(ui.Rect{X: x, Y: y, W: r.W * .065, H: 4}, d.bed, 1)
			p.Stroke(ui.Rect{X: x, Y: y, W: r.W * .065, H: 4}, d.shine.Alpha(.45), 1, .6)
		}
	}
}

func (a *app) jewelTray(c *ui.Context, cover *ui.Bitmap, d jewelTones, side float32) {
	tray := ui.Box(c.Key("jewel-case-tray")).Size(side, side).Shrink(0).Radius(5).Center().
		Background(d.plate).Border(1.2, d.rim).Draw(func(p *ui.Painter, r ui.Rect) {
		// Acrylic inner tray: circular retaining track and four moulded
		// thumb recesses; transparent tints use no live backdrop shader.
		p.Fill(insetLiquidRect(r, 7), d.bed.Mix(d.plate, .56), 3)
		recess := r.W * .21
		for _, y := range []float32{r.Y + 10, r.Y + r.H - recess - 10} {
			for _, x := range []float32{r.X + 10, r.X + r.W - recess - 10} {
				b := ui.Rect{X: x, Y: y, W: recess, H: recess}
				p.Stroke(b, d.rim.Alpha(.57), recess*.5, 1.3)
				p.Stroke(insetLiquidRect(b, 3), d.shine.Alpha(.35), recess*.5-3, .9)
			}
		}
		p.Stroke(insetLiquidRect(r, r.W*.035), d.shine.Alpha(.37), (r.W-r.W*.07)*.5, 1.1)
		if !d.solid {
			disc := insetLiquidRect(r, r.W*.047)
			p.Shadow(disc, disc.W*.5, 0, 3, 7, -1, d.bed.Alpha(.94))
		}
	}).DrawOver(func(p *ui.Painter, r ui.Rect) { paintJewelFrame(p, r, d) })
	if !d.solid {
		tray.Shadow(0, 10, 15, -3, d.bed.Alpha(.68))
		tray.LinearGradient(ui.LinearGradient{Angle: 135, Stops: []ui.GradientStop{
			{Color: d.shine.Alpha(.50), At: 0}, {Color: d.plate, At: .12}, {Color: d.plate.Mix(d.bed, .45), At: .79}, {Color: d.shine.Alpha(.53), At: 1},
		}})
	}
	tray.Children(func() {
		discSize := side * .91
		disc := ui.Box(c.Key("jewel-printed-disc")).Size(discSize, discSize).Radius(discSize * .5).
			Label(l10n.T("Album cover"))
		raster := ui.Local(disc, "jewel-disc-face", func() coverFaceRaster { return coverFaceRaster{} })
		hidden := c.WindowHidden()
		disc.Draw(func(p *ui.Painter, r ui.Rect) {
			// Cache the complete annular print at bounded resolution; rotation
			// is the sole running paint-only transform. No mask/texture rebuild.
			bmp := raster.bitmap(p, r, cover, d.plate, func(cp *ui.Painter, b ui.Rect) { paintJewelDisc(cp, b, cover, d) })
			angle := a.coverSpinAngle(p, 8*time.Second, true, hidden)
			p.Transform(ui.Rotation(angle), r.X+r.W*.5, r.Y+r.H*.5, func() {
				p.ImageRegion(bmp, ui.Rect{}, r, ui.ImageOptions{})
			})
			// The clear retaining collar and fixed dark hub sit on top
			// of the printed annulus, with a bright turned metal rim.
			collar := insetLiquidRect(r, r.W*.384)
			p.Fill(collar, d.plate.Alpha(.48), collar.W*.5)
			p.Stroke(collar, d.shine.Alpha(.60), collar.W*.5, 1.3)
			hub := insetLiquidRect(r, r.W*.413)
			p.Fill(hub, d.bed, hub.W*.5)
			if !d.solid {
				p.FillGradient(hub, ui.LinearGradient{Angle: 137, Stops: []ui.GradientStop{
					{Color: d.shine.Alpha(.47), At: 0}, {Color: d.plate, At: .12},
					{Color: d.bed, At: .78}, {Color: d.rim.Alpha(.55), At: 1},
				}}, hub.W*.5)
			}
			p.Stroke(hub, d.rim.Alpha(.75), hub.W*.5, 1)
			p.Stroke(insetLiquidRect(hub, 3), d.shine.Alpha(.46), hub.W*.5-3, .8)
			tip := insetLiquidRect(hub, hub.W*.29)
			p.Fill(tip, d.plate.Mix(d.shine, .39), tip.W*.5)
			p.Stroke(tip, d.shine.Alpha(.84), tip.W*.5, .9)
		})
	})
}

func paintJewelDisc(p *ui.Painter, r ui.Rect, cover *ui.Bitmap, d jewelTones) {
	side := min(r.W, r.H)
	centerX, centerY := r.X+r.W*.5, r.Y+r.H*.5
	var annulus ui.Path
	annulus.Circle(centerX, centerY, side*.5).Circle(centerX, centerY, side*.075).FillRule(ui.EvenOdd)
	p.ClipPath(&annulus, func() {
		p.FillConicGradient(r, ui.ConicGradient{Center: ui.Point{X: .5, Y: .5}, Stops: []ui.GradientStop{
			{Color: ui.Hex("#a8b7c8"), At: 0}, {Color: ui.Hex("#f0f3ff"), At: .12},
			{Color: ui.Hex("#afc3e6"), At: .29}, {Color: ui.Hex("#93a4b7"), At: .48},
			{Color: ui.Hex("#f2e9fa"), At: .66}, {Color: ui.Hex("#c0e0e0"), At: .82}, {Color: ui.Hex("#a8b7c8"), At: 1},
		}}, 0)
		print := insetLiquidRect(r, side*.022)
		p.Fill(print, d.plate, print.W*.5)
		if cover != nil {
			p.Clip(print, print.W*.5, func() { p.Image(cover, print, ui.Cover) })
		}
		// A clear photographic print with a narrow polished edge and
		// restrained reflected light; never recolor album artwork.
		p.FillGradient(print, ui.LinearGradient{Angle: 132, Stops: []ui.GradientStop{
			{Color: white.Alpha(.30), At: 0}, {Color: white.Alpha(.06), At: .17},
			{Color: ui.Transparent, At: .44}, {Color: ui.Transparent, At: .84}, {Color: white.Alpha(.18), At: 1},
		}}, print.W*.5)
		p.Stroke(print, d.shine.Alpha(.72), print.W*.5, 1.3)
		center := insetLiquidRect(r, side*.405)
		p.Stroke(center, d.shine.Alpha(.64), center.W*.5, 1.2)
	})
}
