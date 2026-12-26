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
		bed:    ui.Hex("#07111f").Mix(tint, .19),
		plate:  ui.Hex("#111c2c").Mix(tint, .33),
		paper:  ui.Hex("#080d15").Mix(tint, .12),
		rim:    ui.Hex("#b4c6cf").Mix(tint, .19),
		shine:  ui.Hex("#f4fcff").Mix(tint, .07),
		action: ui.Hex("#e3f5ff").Mix(tint, .34),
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
		bed.LinearGradient(ui.LinearGradient{Angle: 141, Stops: []ui.GradientStop{
			{Color: d.bed, At: 0},
			{Color: d.bed.Mix(tint, .38), At: .43},
			{Color: d.bed.Mix(tint, .18), At: .72},
			{Color: d.bed.Mix(ui.Hex("#252b32"), .28), At: 1},
		}}).Draw(func(p *ui.Painter, r ui.Rect) {
			p.FillRadialGradient(r, ui.RadialGradient{Center: ui.Point{X: .59, Y: .12}, Stops: []ui.GradientStop{
				{Color: tint.Mix(d.shine, .16).Alpha(.12), At: 0}, {Color: ui.Transparent, At: 1},
			}}, 0)
		})
	}
}

type jewelLayout struct{ width, reader, side, spine, gap float32 }

func jewelCaseLayout(w, h float32) jewelLayout {
	inset := min(64, max(19, w*.03))
	width := min(1740, w-2*inset)
	gap := min(28, max(16, w*.018))
	reader := min(655, max(295, width*.35))
	spine := float32(28)
	side := min(560, (width*.595-spine)*.5, (width-reader-gap-spine)*.5, max(180, h-218))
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
	updating          bool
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
	return a.jewelBookChoice(tr, false)
}

func (a *app) jewelBookChoice(tr *spotify.Track, albumOnly bool) jewelBooklet {
	return a.jewelBookAtScope(tr, albumOnly, a.activeCollectionURI())
}

func (a *app) jewelBookAtScope(tr *spotify.Track, albumOnly bool, uri string) jewelBooklet {
	return a.jewelBookForView(tr, albumOnly, uri, false)
}
func (a *app) jewelBookForView(tr *spotify.Track, albumOnly bool, uri string, queueOnly bool) jewelBooklet {
	if queueOnly {
		uri = ""
	}
	playlist := !albumOnly && jewelPlaylistContext(uri)
	unknownQueue := queueOnly || !albumOnly && !playlist && uri == "" && a.carouselProviderControlled()
	if !playlist && !unknownQueue {
		uri = tr.Album.ID
	}
	book := jewelBooklet{active: -1, context: uri, playlist: playlist, name: tr.Album.Name, by: tr.ArtistNames()}
	detail := a.playlists[uri]
	if detail != nil && detail.ID != uri {
		detail = nil
	}
	if unknownQueue {
		book.name, book.by = l10n.T("Queue"), ""
	} else if playlist {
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
		// A user inspecting the current album while a playlist has
		// multiple copies of the song can still identify its unique
		// album occurrence. That album entry maps to the actual playing
		// queue occurrence; other unresolved entries require explicit
		// selection of the album, never a guess at a duplicate.
		if !playlist {
			ids, _ := jewelIndexTracks(detail.Tracks)
			if i := jewelUniqueIndex(ids, tr); i >= 0 && sameJewelTrack(&detail.Tracks[i], tr) {
				indices[i] = activeQueue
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
	if playlist || unknownQueue {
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
	if book.updating || index < 0 || index >= len(book.tracks) || !book.tracks[index].Playable() {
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
	body := ui.Row(c.Key("jewel-case-content")).Grow(1).MinHeight(0).Width(l.width).AlignSelf(ui.Center).Gap(l.gap).Padding(12, 0, 0, 0).AlignItems(ui.Stretch)
	choice := ui.Local(body, "jewel-book-choice", func() jewelBookChoiceState { return jewelBookChoiceState{} })
	presentation := a.jewelPresentation(c, tr)
	context := presentation.scope
	if !choice.initialized || !choice.chosen && context != "" && choice.context != context {
		choice.album = !jewelPlaylistContext(context) && (context != "" || !a.carouselProviderControlled())
		choice.initialized = true
	}
	// A temporary missing URI must not reset the user's selected side.
	choice.context = context
	queueOnly := !choice.album && !jewelPlaylistContext(context)
	book := a.jewelCachedBook(body, tr, choice.album, context, queueOnly)
	book.updating = presentation.updating && !choice.album
	rear := ui.Local(body, "jewel-rear-observations", func() jewelRearHistory { return jewelRearHistory{} })
	presentation.stack = a.jewelRetainRear(tr, presentation.stack, rear)
	if book.updating && book.collection == nil {
		// If an incomplete provider projection cannot map a duplicate,
		// retain the real cached catalog as a noninteractive booklet.
		if detail := a.playlists[book.context]; detail != nil && detail.ID == book.context && len(detail.Tracks) > 0 {
			book.collection, book.tracks, book.queueIndices, book.active = detail, detail.Tracks, nil, -1
		}
	}
	body.Children(func() {
		stage := ui.Column(c.Key("jewel-stage")).Grow(1).Basis(0).MinWidth(0).Center().Gap(14).Clip()
		rasters := ui.Local(stage, "jewel-stack-motion", func() jewelStackMotion { return jewelStackMotion{} })
		seen := ui.Local(stage, "jewel-visible-prints", func() jewelVisiblePrints { return jewelVisiblePrints{} })
		if !d.solid {
			stack := a.jewelStackCoverArt(c, presentation.stack, l.side)
			art = seen.handoff(tr.Album.PicURL, art, &stack)
			hidden := c.WindowHidden()
			stage.Draw(func(p *ui.Painter, r ui.Rect) {
				paintJewelArtworkStackMotion(p, r, d, l.side, stack, rasters, !hidden && !p.Preferences().ReduceMotion)
			})
		} else {
			*rasters = jewelStackMotion{}
			*seen = jewelVisiblePrints{}
		}
		stage.Children(func() {
			ui.Row(c.Key("open-jewel-case")).Size(l.side*2+l.spine, l.side).AlignItems(ui.Stretch).
				Role(ui.RoleGroup).Label(l10n.T("CD case")).Children(func() {
				a.jewelLid(c, tr, book, d, l.side, true, choice)
				spineName := tr.Album.Name
				if spineName == "" {
					spineName = book.name
				}
				a.jewelSpine(c, spineName, d, l.spine, l.side)
				a.jewelTray(c, tr, art, d, l.side)
			})
		})
		a.jewelCompanionCard(c, tr, book, d, l, h)
	})
	a.jewelFloatingDock(c, tr, tint, d, l.width)
}

// Match the disc and carousel cadence rather than rebuilding the entire
// semantic view 180 times/s during the one-shot perspective motion.
var jewelHingeMotion = ui.Animation{Duration: 440 * time.Millisecond, Ease: ui.EaseInOut, PacedFPS: activePaintFPS}

func (a *app) jewelLid(c *ui.Context, tr *spotify.Track, book jewelBooklet, d jewelTones, side float32, cacheHinge bool, choice ...*jewelBookChoiceState) {
	lid := ui.Column(c.Key("jewel-case-lid")).Size(side, side).Shrink(0).Radius(5).Padding(11).
		Background(d.plate).Border(1.2, d.rim).DrawOver(func(p *ui.Painter, r ui.Rect) { paintJewelFrame(p, r, d) })
	if !d.solid {
		lid.Background(d.plate.Alpha(.34)).Border(.8, d.shine.Alpha(.71)).
			Shadow(2, 14, 23, -5, ui.Hex("#000000").Alpha(.86)).
			Draw(func(p *ui.Painter, r ui.Rect) { paintJewelAcrylic(p, r, d, false) })
	}
	// The booklet pivots around the physical hinge for one short entrance;
	// it does not rebuild continuously after settling. The transform
	// carries hit testing with the visible flap.
	if !c.Preferences().ReduceMotion {
		entered := ui.Local(lid, "hinge-entered", func() bool { return false })
		target := float32(0)
		if !*entered {
			target, *entered = -72, true
			c.PacedAnimationFrame(activePaintFPS)
		}
		origin := float32(1)
		if c.Direction() == ui.RightToLeft {
			origin, target = 0, -target
		}
		angle := lid.AnimateTo("hinge-angle", target, jewelHingeMotion)
		if angle != 0 {
			lid.TransformOrigin(origin, .5).Transform(ui.RotationY(angle).Then(ui.Perspective(1050)))
			// The perspective turns the whole physical booklet, not
			// every individual clip, shadow and glyph independently.
			// Retain its unchanged contents only during the one-shot
			// hinge; at rest the original crisp native controls render
			// directly and no extra layer is retained.
			if cacheHinge {
				lid.Cache()
			}
		}
	}
	lid.Children(func() {
		// A matte dark paper insert inside the glossy transparent lid.
		insert := ui.Column(c.Key("jewel-booklet")).Fill().Padding(17, 15, 11, 15).Gap(6).Clip().
			Background(d.paper).Border(.7, d.rim.Alpha(.32))
		if !d.solid {
			insert.LinearGradient(ui.LinearGradient{Angle: 120, Stops: []ui.GradientStop{
				{Color: d.paper.Mix(d.shine, .08).Alpha(.93), At: 0}, {Color: d.paper.Alpha(.94), At: .32}, {Color: d.paper.Mix(d.plate, .20).Alpha(.92), At: 1},
			}})
		}
		insert.Children(func() {
			ui.Row(c.Key("jewel-booklet-heading")).FillWidth().AlignItems(ui.Center).Gap(6).Children(func() {
				metadataText(c.Key("jewel-album-title"), book.name).Grow(1).MinWidth(0).FontSize(min(23, max(15, side*.05))).FontWeight(760).TextColor(d.ink).MaxLines(2)
				if len(choice) > 0 && choice[0] != nil {
					a.jewelContextToggle(c, d, choice[0], side)
				}
			})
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
			if book.updating {
				label = l10n.T("Loading…")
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
					AlignItems(ui.Center).Label(song.Name).AccessSelected(active).FocusRing(true).Disabled(book.updating || !song.Playable()).DimDisabled(!book.updating)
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
			if !book.updating && book.collection == nil && book.canLoad {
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
		metadataText(c, name).SingleLine().Width(side - 28).FontSize(min(16, max(13, side*.039))).FontWeight(800).TextColor(d.ink).
			TextAlign(ui.Center).Transform(ui.Rotation(-90))
	})
}

func paintJewelFrame(p *ui.Painter, r ui.Rect, d jewelTones) {
	if d.solid {
		p.Stroke(insetLiquidRect(r, 2), d.rim, 4, 1.3)
		return
	}
	// The dark rear edge and clear polished front layer are distinct;
	// specular rails catch light at different depths.
	p.Stroke(insetLiquidRect(r, 1.5), ui.Hex("#040910").Alpha(.79), 5, 3)
	p.Stroke(insetLiquidRect(r, 3), d.rim.Alpha(.56), 4, 2.1)
	p.Stroke(insetLiquidRect(r, 5.3), d.shine.Alpha(.67), 3.4, .95)
	p.Stroke(insetLiquidRect(r, 8), d.rim.Alpha(.27), 2, 1.1)
	edge := func(b ui.Rect, angle float32, bright bool) {
		stops := []ui.GradientStop{
			{Color: d.shine.Alpha(.10), At: 0}, {Color: d.shine.Alpha(.94), At: .18},
			{Color: d.rim.Alpha(.28), At: .40}, {Color: d.shine.Alpha(.79), At: .68},
			{Color: d.rim.Alpha(.19), At: 1}}
		if !bright {
			stops = []ui.GradientStop{{Color: d.bed.Alpha(.91), At: 0}, {Color: d.rim.Alpha(.44), At: .50}, {Color: d.shine.Alpha(.53), At: 1}}
		}
		p.FillGradient(b, ui.LinearGradient{Angle: angle, Stops: stops}, 1.6)
	}
	edge(ui.Rect{X: r.X + 6, Y: r.Y + 2, W: r.W - 12, H: 5}, 90, true)
	edge(ui.Rect{X: r.X + 2, Y: r.Y + 8, W: 4.7, H: r.H - 16}, 180, true)
	edge(ui.Rect{X: r.X + 7, Y: r.Y + r.H - 6, W: r.W - 14, H: 4}, 90, false)
	edge(ui.Rect{X: r.X + r.W - 5, Y: r.Y + 8, W: 3.6, H: r.H - 16}, 180, false)
	for _, y := range []float32{r.Y + 1.6, r.Y + r.H - 7} {
		for _, x := range []float32{r.X + r.W*.18, r.X + r.W*.76} {
			b := ui.Rect{X: x, Y: y, W: r.W * .065, H: 5.8}
			p.Fill(b, d.bed.Alpha(.81), 1.2)
			p.Stroke(b, d.shine.Alpha(.71), 1, .8)
			p.Fill(ui.Rect{X: x + 2, Y: y + 1, W: b.W - 4, H: 1}, d.shine.Alpha(.66), .5)
		}
	}
}

func (a *app) jewelTray(c *ui.Context, tr *spotify.Track, art *artwork, d jewelTones, side float32) {
	tray := ui.Box(c.Key("jewel-case-tray")).Size(side, side).Shrink(0).Radius(5).Center().
		Background(d.plate).Border(1.2, d.rim).Draw(func(p *ui.Painter, r ui.Rect) {
		// Acrylic inner tray: circular retaining track and four moulded
		// thumb recesses; transparent tints use no live backdrop shader.
		if d.solid {
			p.Fill(insetLiquidRect(r, 7), d.plate, 3)
		} else {
			paintJewelAcrylic(p, r, d, true)
		}
		recess := r.W * .21
		for _, y := range []float32{r.Y + 10, r.Y + r.H - recess - 10} {
			for _, x := range []float32{r.X + 10, r.X + r.W - recess - 10} {
				b := ui.Rect{X: x, Y: y, W: recess, H: recess}
				if !d.solid {
					p.FillRadialGradient(b, ui.RadialGradient{Center: ui.Point{X: .42, Y: .34}, Stops: []ui.GradientStop{
						{Color: ui.Transparent, At: 0}, {Color: d.shine.Alpha(.08), At: .62}, {Color: d.bed.Alpha(.79), At: .84}, {Color: d.shine.Alpha(.70), At: .95}, {Color: d.rim.Alpha(.30), At: 1},
					}}, recess*.5)
				}
				p.Stroke(b, d.rim.Alpha(.72), recess*.5, 2.2)
				p.Stroke(insetLiquidRect(b, 3), d.shine.Alpha(.62), recess*.5-3, 1.15)
			}
		}
		p.Stroke(insetLiquidRect(r, r.W*.033), d.shine.Alpha(.72), (r.W-r.W*.066)*.5, 2.2)
		p.Stroke(insetLiquidRect(r, r.W*.044), d.bed.Alpha(.78), (r.W-r.W*.088)*.5, 1.6)
		if !d.solid {
			disc := insetLiquidRect(r, r.W*.047)
			p.Shadow(disc, disc.W*.5, 0, 3, 7, -1, d.bed.Alpha(.94))
		}
	}).DrawOver(func(p *ui.Painter, r ui.Rect) { paintJewelFrame(p, r, d) })
	if !d.solid {
		tray.Background(d.plate.Alpha(.32)).Border(.8, d.shine.Alpha(.78)).
			Shadow(2, 14, 24, -5, ui.Hex("#02050a").Alpha(.76))
	}
	tray.Children(func() {
		discSize := side * .91
		disc := ui.Box(c.Key("jewel-printed-disc")).Size(discSize, discSize).Radius(discSize * .5).
			Label(l10n.T("Album cover"))
		a.nowPlayingHero(c, tr, disc, ui.ElementTransition{})
		motion := ui.Local(disc, "jewel-disc-motion", func() jewelDiscMotion { return jewelDiscMotion{} })
		reflection := ui.Local(disc, "jewel-disc-reflection", func() coverFaceRaster { return coverFaceRaster{} })
		hidden := c.WindowHidden()
		disc.Draw(func(p *ui.Painter, r ui.Rect) {
			// Cache the complete annular print at bounded resolution; rotation
			// is the sole running paint-only transform. No mask/texture rebuild.
			a.paintJewelDiscMotion(p, r, tr.Album.PicURL, art, d, hidden, motion)
			if !d.solid {
				neutral := jewelPrismTones(d)
				glint := reflection.bitmap(p, r, nil, neutral.shine, func(cp *ui.Painter, b ui.Rect) { paintJewelDiscReflection(cp, b, neutral) })
				p.ImageRegion(glint, ui.Rect{}, r, ui.ImageOptions{})
			}
			// The clear retaining collar and fixed dark hub sit on top
			// of the printed annulus, with a bright turned metal rim.
			collar := insetLiquidRect(r, r.W*.377)
			p.Fill(collar, d.plate.Alpha(.48), collar.W*.5)
			p.Stroke(collar, d.shine.Alpha(.60), collar.W*.5, 1.3)
			hub := insetLiquidRect(r, r.W*.405)
			p.Fill(hub, ui.Hex("#07090d"), hub.W*.5)
			if !d.solid {
				p.FillGradient(hub, ui.LinearGradient{Angle: 137, Stops: []ui.GradientStop{
					{Color: d.shine.Alpha(.40), At: 0}, {Color: ui.Hex("#1a1b20"), At: .12},
					{Color: ui.Hex("#05060a"), At: .78}, {Color: d.rim.Alpha(.55), At: 1},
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

// A CD is circular, but the cached annulus occupies a square texture.
// Its transparent corners must not widen the dirty rectangle as it rotates.
// Keep the clip in frame coordinates (scissor, not a rotated mask) and
// leave room for subpixel reconstruction along the rim.
func paintJewelSpinningPrint(p *ui.Painter, r ui.Rect, bmp *ui.Bitmap, angle float32) {
	paintJewelSpinningTint(p, r, bmp, angle, 1)
}

func paintJewelSpinningTint(p *ui.Painter, r ui.Rect, bmp *ui.Bitmap, angle, alpha float32) {
	const filterMargin = 2
	bounds := ui.Rect{X: r.X - filterMargin, Y: r.Y - filterMargin, W: r.W + 2*filterMargin, H: r.H + 2*filterMargin}
	p.Clip(bounds, 0, func() {
		p.Transform(ui.Rotation(angle), r.X+r.W*.5, r.Y+r.H*.5, func() {
			opts := ui.ImageOptions{}
			if alpha < 1 {
				opts.Tint = white.Alpha(alpha)
			}
			p.ImageRegion(bmp, ui.Rect{}, r, opts)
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
			{Color: white.Alpha(.15), At: 0}, {Color: white.Alpha(.03), At: .17},
			{Color: ui.Transparent, At: .44}, {Color: ui.Transparent, At: .84}, {Color: white.Alpha(.09), At: 1},
		}}, print.W*.5)
		p.Stroke(print, d.shine.Alpha(.72), print.W*.5, 1.3)
		center := insetLiquidRect(r, side*.405)
		p.Stroke(center, d.shine.Alpha(.64), center.W*.5, 1.2)
	})
}
