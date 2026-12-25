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

// Use only the active playback collection, never a playlist inferred from
// track membership. An actual album remains an album; a playlist or Liked
// Songs uses the exact known collection and its occurrence IDs.
type jewelListState struct {
	list    ui.ListState
	context string
	full    bool
	active  int
}

type jewelBooklet struct {
	tracks            []spotify.Track
	queueIndices      []int
	collection        *spotify.Playlist
	context, name, by string
	playlist, canLoad bool
	active            int
}

func jewelPlaylistContext(uri string) bool {
	return uri == spotify.LikedURI || strings.HasPrefix(uri, "spotify:playlist:") && len(strings.TrimPrefix(uri, "spotify:playlist:")) > 0
}

func validJewelCollection(uri string) bool {
	if uri == spotify.LikedURI {
		return true
	}
	if id, ok := strings.CutPrefix(uri, "spotify:playlist:"); ok {
		return validVisualizerAlbum("spotify:album:" + id)
	}
	return validVisualizerAlbum(uri)
}

// A lightweight recent/sidebar item can name the active playlist, but
// only its already-loaded detail may supply catalog rows.
func (a *app) jewelPlaylistMetadata(id string) *spotify.Playlist {
	if pl := a.playlists[id]; pl != nil && pl.ID == id {
		return pl
	}
	for _, items := range [][]spotify.HomeItem{a.playedFrom, a.homeShortcuts} {
		for _, it := range items {
			if it.List != nil && it.ID() == id {
				return it.List
			}
		}
	}
	for _, lists := range [][]spotify.Playlist{a.mine, a.saved, a.recentLists} {
		for i := range lists {
			if lists[i].ID == id {
				return &lists[i]
			}
		}
	}
	for _, section := range a.homeSections {
		for _, it := range section.Items {
			if it.List != nil && it.ID() == id {
				return it.List
			}
		}
	}
	return nil
}

// Match track identity across relinks but not between separate episodes
// and songs. Occurrence identity is a second, independent check.
func sameJewelTrack(a, b *spotify.Track) bool {
	return a.Episode == b.Episode && (a.ID != "" && a.ID == b.ID || a.LinkedFrom != "" && (a.LinkedFrom == b.ID || a.LinkedFrom == b.LinkedFrom) || b.LinkedFrom != "" && b.LinkedFrom == a.ID)
}

func jewelUIDCompatible(a, b *spotify.Track) bool {
	return a.UID == "" || b.UID == "" || a.UID == b.UID
}

type jewelIdentity struct {
	id      string
	episode bool
}
type jewelIdentityIndex map[jewelIdentity]int

func jewelAliases(t *spotify.Track) [2]jewelIdentity {
	return [2]jewelIdentity{{t.ID, t.Episode}, {t.LinkedFrom, t.Episode}}
}

func jewelPutIndex(m jewelIdentityIndex, k jewelIdentity, i int) {
	if k.id == "" {
		return
	}
	if old, ok := m[k]; ok && old != i {
		m[k] = -1
	} else {
		m[k] = i
	}
}

func jewelIndexTracks(tracks []spotify.Track) (jewelIdentityIndex, jewelIdentityIndex) {
	byID, byUID := make(jewelIdentityIndex, len(tracks)), make(jewelIdentityIndex, len(tracks))
	for i := range tracks {
		t := &tracks[i]
		for _, k := range jewelAliases(t) {
			jewelPutIndex(byID, k, i)
		}
		jewelPutIndex(byUID, jewelIdentity{t.UID, t.Episode}, i)
	}
	return byID, byUID
}

func jewelUniqueIndex(m jewelIdentityIndex, t *spotify.Track) int {
	index := -1
	for _, k := range jewelAliases(t) {
		if k.id == "" {
			continue
		}
		if i, ok := m[k]; ok {
			if i < 0 || index >= 0 && i != index {
				return -1
			}
			index = i
		}
	}
	return index
}

// The locally installed collection's original queue is kept in catalog
// order; shuffle only changes PlayOrder. Verify the whole prefix before
// using positions (also disambiguates no-UID duplicate entries). A sliced
// or remote queue instead uses unique exact UID matches, then unambiguous
// identities. Unknown occurrences must never jump to the first duplicate.
func jewelQueueIndices(catalog, q []spotify.Track, local bool) []int {
	out := make([]int, len(catalog))
	for i := range out {
		out[i] = -1
	}
	if local && len(q) >= len(catalog) {
		exact := true
		for i := range catalog {
			if !sameJewelTrack(&catalog[i], &q[i]) || !jewelUIDCompatible(&catalog[i], &q[i]) {
				exact = false
				break
			}
		}
		if exact {
			for i := range out {
				out[i] = i
			}
			return out
		}
	}
	catalogID, catalogUID := jewelIndexTracks(catalog)
	queueID, queueUID := jewelIndexTracks(q)
	for i := range catalog {
		song := &catalog[i]
		if song.UID != "" {
			key := jewelIdentity{song.UID, song.Episode}
			if j, ok := catalogUID[key]; ok && j == i {
				if k, ok := queueUID[key]; ok && k >= 0 && sameJewelTrack(song, &q[k]) {
					out[i] = k
					continue
				}
			}
		}
		if jewelUniqueIndex(catalogID, song) != i {
			continue
		}
		if k := jewelUniqueIndex(queueID, song); k >= 0 && sameJewelTrack(song, &q[k]) && jewelUIDCompatible(song, &q[k]) {
			out[i] = k
		}
	}
	// Two catalog rows must never share one real queue occurrence,
	// including unusual alias/relink collisions.
	owners := make(map[int]int, len(q))
	for i, k := range out {
		if k < 0 {
			continue
		}
		if j, ok := owners[k]; ok {
			out[i] = -1
			if j >= 0 {
				out[j] = -1
			}
			owners[k] = -1
		} else {
			owners[k] = i
		}
	}
	return out
}

func (a *app) jewelBook(tr *spotify.Track) jewelBooklet {
	uri := a.activeCollectionURI()
	playlist := jewelPlaylistContext(uri)
	if !playlist {
		uri = tr.Album.ID
	}
	book := jewelBooklet{active: -1, context: uri, playlist: playlist, name: tr.Album.Name, by: tr.ArtistNames()}
	detail := a.playlists[uri]
	if detail != nil && detail.ID != uri {
		detail = nil
	}
	if playlist {
		book.name, book.by = l10n.T("Playlist"), ""
		if uri == spotify.LikedURI {
			book.name = l10n.T("Liked Songs")
		}
		if meta := a.jewelPlaylistMetadata(uri); meta != nil {
			if n := strings.TrimSpace(meta.DisplayName()); n != "" {
				book.name = n
			}
			book.by = meta.Creator.Nickname
		}
	} else {
		if book.name == "" {
			book.name = tr.Name
		}
		if detail != nil && len(detail.Artists) > 0 {
			names := make([]string, len(detail.Artists))
			for i, a := range detail.Artists {
				names[i] = a.Name
			}
			book.by = strings.Join(names, ", ")
		}
	}
	book.canLoad = validJewelCollection(uri) && a.playlists[uri] == nil
	q := a.pl.Queue()
	order, at := a.pl.PlayOrder()
	activeQueue := -1
	if at >= 0 && at < len(order) && order[at] >= 0 && order[at] < len(q) {
		activeQueue = order[at]
	}
	if detail != nil && len(detail.Tracks) > 0 {
		indices := jewelQueueIndices(detail.Tracks, q, !a.isRemote())
		for i, k := range indices {
			if k >= 0 && k == activeQueue {
				book.collection, book.tracks, book.queueIndices, book.active = detail, detail.Tracks, indices, i
				return book
			}
		}
		// If a duplicate/moved or manually queued song cannot be tied to
		// a catalog occurrence, don't highlight a fictional row. Use the
		// actual queue, whose current row and every click remain exact.
	}
	appendQueue := func(i int) {
		if i < 0 || i >= len(q) {
			return
		}
		if i == activeQueue {
			book.active = len(book.tracks)
		}
		book.tracks = append(book.tracks, q[i])
		book.queueIndices = append(book.queueIndices, i)
	}
	if playlist {
		// As a fallback this is the actual playback order, including
		// manual and suggested songs. The label explicitly says queue.
		for _, i := range order {
			appendQueue(i)
		}
	} else {
		// Retain the former album subset behavior for album listening.
		for i := range q {
			if uri == "" && i == activeQueue || uri != "" && q[i].Album.ID == uri {
				appendQueue(i)
			}
		}
	}
	if len(book.tracks) == 0 {
		book.tracks, book.queueIndices, book.active = []spotify.Track{*tr}, []int{-1}, 0
	}
	return book
}

func (a *app) jewelPlayTrack(book jewelBooklet, index int) {
	if index < 0 || index >= len(book.tracks) || !book.tracks[index].Playable() {
		return
	}
	if index == book.active {
		a.pl.TogglePlay()
		return
	}
	if index < len(book.queueIndices) {
		i := book.queueIndices[index]
		if i >= 0 && i < len(a.pl.Queue()) && sameJewelTrack(&book.tracks[index], &a.pl.Queue()[i]) && jewelUIDCompatible(&book.tracks[index], &a.pl.Queue()[i]) {
			a.pl.Jump(i)
			return
		}
	}
	if book.collection != nil {
		// A catalog occurrence not uniquely present in this queue can
		// be explicitly selected via the exact collection and row index.
		a.playCollection(spotify.HomeItem{List: book.collection}, book.tracks, index)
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
				a.jewelSpine(c, book.name, d, l.spine, l.side)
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
			metadataText(c.Key("jewel-album-title"), book.name).FontSize(min(23, max(15, side*.05))).FontWeight(760).TextColor(d.ink).MaxLines(2)
			if book.by != "" {
				metadataText(c, book.by).FontSize(12).TextColor(d.muted).SingleLine()
			}
			label := l10n.T("Album tracks")
			if book.playlist {
				label = l10n.T("Playlist tracks")
			}
			if book.collection == nil {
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
			if state.context != book.context || state.full != (book.collection != nil) {
				*state = jewelListState{context: book.context, full: book.collection != nil, active: -1}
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
			if book.collection == nil && book.canLoad {
				if a.loadingPl[book.context] {
					ui.Text(c, l10n.T("Loading…")).FontSize(11).TextColor(d.muted)
				} else {
					loadLabel := l10n.T("Load album tracks")
					if book.playlist {
						loadLabel = l10n.T("Load playlist tracks")
					}
					b := ui.ButtonBase(c.Key("jewel-load-album")).Label(loadLabel).AlignSelf(ui.Start).Radius(4).Padding(4, 7).Background(d.rim.Alpha(.16))
					b.Children(func() { ui.Text(c, loadLabel).FontSize(11).TextColor(d.action) })
					if b.Clicked() {
						a.loadPlaylist(book.context, false)
					}
				}
			}
		})
	})
}

func (a *app) jewelSpine(c *ui.Context, name string, d jewelTones, width, side float32) {
	spine := ui.Box(c.Key("jewel-hinge")).Size(width, side).Shrink(0).Background(d.bed.Mix(d.plate, .5)).
		Border(1, d.rim.Alpha(.7)).Center()
	if !d.solid {
		spine.LinearGradient(ui.LinearGradient{Angle: 90, Stops: []ui.GradientStop{
			{Color: d.rim.Alpha(.9), At: 0}, {Color: d.bed, At: .13}, {Color: d.plate, At: .5}, {Color: d.shine.Alpha(.73), At: .88}, {Color: d.bed, At: 1},
		}})
	}
	spine.Children(func() {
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
