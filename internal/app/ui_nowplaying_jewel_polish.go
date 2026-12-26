package app

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

type jewelBookChoiceState struct {
	context                    string
	album, initialized, chosen bool
}

func jewelFloatingSurface(e ui.Element, d jewelTones, radius float32) ui.Element {
	e.Radius(radius).Background(d.paper).Border(1, d.rim.Alpha(.72))
	if d.solid {
		return e
	}
	return e.Background(d.paper.Alpha(.78)).LinearGradient(ui.LinearGradient{Angle: 155, Stops: []ui.GradientStop{
		{Color: d.plate.Mix(d.shine, .10).Alpha(.90), At: 0},
		{Color: d.bed.Mix(d.plate, .21).Alpha(.79), At: .24},
		{Color: d.paper.Alpha(.87), At: .76},
		{Color: d.plate.Mix(d.shine, .09).Alpha(.85), At: 1},
	}}).Shadow(0, 11, 22, -4, ui.Hex("#00040b").Alpha(.68)).
		DrawOver(func(p *ui.Painter, r ui.Rect) {
			p.Stroke(insetLiquidRect(r, 1.4), d.shine.Alpha(.38), max(0, radius-1.4), .9)
			p.Stroke(insetLiquidRect(r, 3.8), d.rim.Alpha(.13), max(0, radius-3.8), 1)
			liquidEdgeLight(p, r, radius, d.shine, .81)
		})
}

func (a *app) jewelContextToggle(c *ui.Context, d jewelTones, choice *jewelBookChoiceState, side float32) {
	{
		sourceLabel := l10n.T("Queue")
		if jewelPlaylistContext(choice.context) {
			sourceLabel = l10n.T("Playlist")
		}
		ui.Row(c.Key("jewel-context-toggle")).AlignSelf(ui.Center).Shrink(0).Gap(2).Padding(2).Radius(999).
			Background(d.paper.Alpha(.84)).Border(.9, d.rim.Alpha(.42)).Children(func() {
			for i, label := range []string{sourceLabel, l10n.T("Album")} {
				selected := (i == 1) == choice.album
				pad := float32(7)
				if side < 340 {
					pad = 4
				}
				b := ui.ButtonBase(c.Key(i)).Padding(4, pad).Radius(999).FocusRing(true).Label(label).AccessSelected(selected)
				if selected {
					b.Background(d.action.Alpha(.19))
				} else if b.Hovered() {
					b.Background(d.rim.Alpha(.14))
				}
				b.Children(func() { ui.Text(c, label).FontSize(10).FontWeight(650).TextColor(d.ink) })
				if b.Clicked() {
					choice.album, choice.chosen = i == 1, true
				}
			}
		})
	}
}

func (a *app) jewelSwitchPane(pane int) {
	if a.npPane == pane {
		return
	}
	a.npPane, a.lyricAt = pane, -2
	a.npSongMenuOpen = false
	if pane == paneLyrics && a.settings.LyricsStage {
		a.settings.LyricsStage = false
		a.settings.save()
	}
}

func (a *app) jewelPaneButtons(c *ui.Context, d jewelTones) {
	// These are direct right-panel controls. They never alter the case,
	// its selected booklet source, playback, or underlying song position.
	for i, icon := range []*ui.SVG{iconQueue, iconLyrics} {
		pane, label := paneQueue, l10n.T("Show queue list")
		if i == 1 {
			pane, label = paneLyrics, l10n.T("Show lyrics")
		}
		on := a.npPane == pane
		ink := d.muted
		if on {
			ink = d.action
		}
		b := toggleIconButton(c.Key(i), icon, 16, ink, label, on).Radius(999)
		if on {
			b.Background(d.shine.Alpha(.14))
		}
		if b.Clicked() {
			a.jewelSwitchPane(pane)
		}
	}
}

func (a *app) jewelCompanionCard(c *ui.Context, tr *spotify.Track, book jewelBooklet, d jewelTones, l jewelLayout, h float32) {
	margin := min(50, max(17, h*.045))
	reader := ui.Column(c.Key("jewel-companion")).Width(l.reader).Shrink(0).MinHeight(0).Margin(margin, 0, margin, 0).
		Padding(13, 14, 13, 14).Gap(6).Clip()
	jewelFloatingSurface(reader, d, 24).Children(func() {
		q := a.pl.Queue()
		order, at := a.pl.PlayOrder()
		ui.Row(c.Key("jewel-companion-tools")).FillWidth().AlignItems(ui.Center).Gap(5).Children(func() {
			a.jewelPaneButtons(c.Key("panes"), d)
			ui.Box(c).Width(1).Height(19).Background(d.rim.Alpha(.39))
			shuffleInk := d.muted
			if a.pl.Shuffle() {
				shuffleInk = d.action
			}
			shuffle := toggleIconButton(c.Key("card-shuffle"), iconShuffle, 15, shuffleInk, l10n.T("Shuffle"), a.pl.Shuffle())
			if shuffle.PopoverMenu(a.shuffleMenu, a.frostedContextMenu()).Clicked() {
				a.toggleTransportShuffle()
			}
			repeatIcon, repeatInk := iconRepeat, d.muted
			if a.pl.Repeat() != 0 {
				repeatInk = d.action
			}
			if a.pl.Repeat() == 2 {
				repeatIcon = iconRepeat1
			}
			if toggleIconButton(c.Key("card-repeat"), repeatIcon, 15, repeatInk, l10n.T("Repeat"), a.pl.Repeat() != 0).Clicked() {
				a.pl.CycleRepeat()
			}
			count := fmt.Sprint(len(order))
			ui.Text(c, count).FontFeatures("tnum").FontSize(11).FontWeight(650).Padding(5, 9).Radius(999).Border(.9, d.rim.Alpha(.33)).TextColor(d.action)
			ui.Spacer(c)
			a.sleepTimerButton(c.Key("sleep"))
		})
		label := l10n.T("Up next")
		if a.npPane == paneLyrics {
			label = lyricsName(tr)
		}
		ui.Row(c.Key("jewel-readout-title")).AlignItems(ui.Center).FillWidth().Padding(10, 4, 1, 4).Gap(6).Children(func() {
			ui.Text(c, label).FontSize(19).FontWeight(720).TextColor(d.action).Grow(1).MinWidth(0).SingleLine().Role(ui.RoleHeading).Level(2)
			if a.npPane == paneQueue && at >= 0 && at < len(order) {
				ui.Text(c, fmt.Sprintf("%d / %d", at+1, len(order))).Direction(ui.LeftToRight).FontSize(11).FontFeatures("tnum").TextColor(d.action)
			}
		})
		if a.npPane == paneQueue {
			metadataText(c, book.name).FontSize(12).SingleLine().TextColor(d.muted).PaddingX(4)
		} else if a.translationEnabled() {
			ui.Row(c.Key("jewel-translation-status")).Height(16).Shrink(0).PaddingX(4).AlignItems(ui.Center).Children(func() {
				if status := a.lyricsTranslationNotice(); status != "" {
					ui.Text(c, l10n.T(status)).FontSize(11).TextColor(d.muted).SingleLine()
				}
			})
		}
		ui.Divider(c).Background(d.rim.Alpha(.27))
		ui.Column(c.Key(a.npPane)).Grow(1).MinHeight(0).Clip().Transition(nowPlayingPaneTransition).Children(func() {
			if a.npPane == paneLyrics {
				a.lyricsPaneSized(c, tr, h, true, l.reader-28)
			} else {
				a.queuePane(c)
			}
		})
		if a.npPane == paneQueue {
			// A measured sum of known remaining queue items only.
			remaining := ui.Local(reader, "jewel-duration", func() jewelDurationCache { return jewelDurationCache{} })
			duration, valid := remaining.get(q, order, at, a.pl.QueueOrderVersion())
			if valid && duration > 0 {
				ui.Row(c.Key("jewel-queue-footer")).AlignItems(ui.Center).Gap(6).Padding(5, 9).Radius(999).Border(.8, d.rim.Alpha(.25)).Children(func() {
					ui.Text(c, l10n.T("Queue time remaining")).FontSize(10).TextColor(d.muted).Grow(1).MinWidth(0).SingleLine()
					ui.Text(c, clock(duration)).FontFeatures("tnum").FontSize(11).TextColor(d.action)
				})
			}
		}
	})
}

func (a *app) jewelFloatingDock(c *ui.Context, tr *spotify.Track, tint ui.Color, d jewelTones, width float32) {
	w := min(1210, width*.79)
	dock := ui.Row(c.Key("jewel-transport")).Width(w).AlignSelf(ui.Center).Shrink(0).Height(63).Margin(6, 0, 15, 0).Padding(6, 13).Gap(10).AlignItems(ui.Center)
	jewelFloatingSurface(dock, d, 31).Children(func() {
		a.transport(c.Key("transport"), d.action, d.muted, d.action, 19)
		ui.Text(c, clock(a.pl.Position())).FontSize(10).FontFeatures("tnum").TextColor(d.muted).Shrink(0)
		ui.Column(c.Key("jewel-dock-track")).Grow(1).Basis(0).MinWidth(0).Gap(1).Padding(4, 8, 2, 8).Radius(7).
			Border(.7, d.rim.Alpha(.36)).Background(d.paper.Alpha(.46)).Children(func() {
			metadataText(c, tr.Name).FontSize(12).FontWeight(720).TextColor(d.action).SingleLine().MinWidth(0)
			metadataText(c, tr.ArtistNames()).FontSize(10).TextColor(d.muted).SingleLine().MinWidth(0)
			a.scrubber(c.Key("seek"), &a.npScrub, d.rim.Alpha(.32), d.action, 9, d.action).FillWidth().FocusRing(true)
		})
		a.likeButton(c.Key("like"), tr, 15, d.action)
		a.nowPlayingSongMenu(c.Key("more"), tr, 15, d.muted, tint)
		a.volumeSlider(c.Key("volume"), d.ink, d.rim.Alpha(.32), min(72, w*.07))
		a.jewelPaneButtons(c.Key("panes"), d)
		if a.connect != nil {
			a.nowPlayingConnectButton(c.Key("connect"), tint)
		}
	})
}

// Only the four exact adjacent queue occurrences are used. A real neighboring
// song may naturally have the same cover; its actual side is never fabricated.
func jewelStackQueueSlots(q []spotify.Track, order []int, at int) jewelStack {
	var stack jewelStack
	if at < 0 || at >= len(order) {
		return stack
	}
	// PlayOrder is the real context, including shuffle and queued
	// occurrences. Exact positions (even duplicate album artwork) retain
	// actual prior/next tracks; never fill a missing side from the other.
	for slot, delta := range []int{-1, -2, 1, 2} {
		p := at + delta
		if p >= 0 && p < len(order) {
			i := order[p]
			if i >= 0 && i < len(q) {
				stack.urls[slot] = q[i].Album.PicURL
				stack.present[slot] = q[i].ID != "" || q[i].Album.PicURL != ""
			}
		}
	}
	return stack
}

// Connect deliberately projects only current+upcoming into Player.Queue,
// resetting its cursor to zero each time the provider advances. The previous
// stack must instead use the provider's actual preceding occurrences. This
// is presentation-only: don't add history to the live queue or change what
// its skip/jump/reorder operations mean.
func (a *app) jewelStackSlots(tr *spotify.Track) jewelStack {
	if tr == nil {
		return jewelStack{}
	}
	order, at := a.pl.PlayOrder()
	stack := jewelStackQueueSlots(a.pl.Queue(), order, at)
	if at != 0 {
		return stack
	}
	previous := a.carouselProviderPrevious(tr)
	if previous[0].ID == "" {
		previous = a.jewelAcknowledgedSkipHistory(tr)
	}
	for i := range 2 {
		if previous[i].ID != "" {
			stack.urls[i], stack.present[i] = previous[i].Album.PicURL, true
		}
	}

	return stack
}

// A local Connect skip can acknowledge the new track before the updated
// cluster arrives. That short gap used to hide both previous cases even on
// same-art albums. A matching occurrence in the last observed adjacent slot
// proves the step; a URI alone cannot distinguish duplicates. This is
// presentation only and never feeds the live queue or the skip controls.
func (a *app) jewelAcknowledgedSkipHistory(tr *spotify.Track) [3]spotify.Track {
	var none [3]spotify.Track
	s := a.connect
	if tr == nil || tr.UID == "" || s == nil || s.client == nil || s.lost || s.ref == nil || a.pl.IsRemote() {
		return none
	}
	s.mu.RLock()
	cluster, history, blocked := s.cluster, s.previousCovers, s.previousCoversBlocked
	scope := s.clusterCollectionURI()
	s.mu.RUnlock()
	if blocked || cluster.Active == "" || cluster.Active != s.client.ID || scope == "" ||
		s.collectionSwitchURI != "" && s.collectionSwitchURI != scope ||
		s.user != "" && (a.profile == nil || s.user != a.profile.UserID) ||
		scope != a.activeCollectionURI() || cluster.Player.Track.UID == "" ||
		(cluster.Player.Track.UID == tr.UID && cluster.Player.Track.URI == tr.URI()) {
		return none
	}
	if history[0].ID == "" {
		history = cluster.PreviousThree()
	}
	if previousOccurrence(history[0], *tr) {
		return [3]spotify.Track{history[1], history[2]}
	}
	for _, item := range cluster.Player.Next {
		if item.Metadata["hidden"] == "true" || !(strings.HasPrefix(item.URI, "spotify:track:") || strings.HasPrefix(item.URI, "spotify:episode:")) {
			continue
		}
		if item.UID == tr.UID && item.URI == tr.URI() {
			return [3]spotify.Track{cluster.Track(), history[0], history[1]}
		}
		break // only a direct, explicitly observed next is evidence of a skip
	}
	return none
}

// Source identity is independent of bitmap readiness. A confirmed upcoming
// record with pending art still has a case; an absent record has neither.
type jewelStack struct {
	present [4]bool
	urls    [4]string
	bitmaps [4]*ui.Bitmap
}

func (a *app) jewelStackCovers(c *ui.Context, tr *spotify.Track, side float32) jewelStack {
	return a.jewelStackCoverArt(c, a.jewelStackSlots(tr), side)
}

func (a *app) jewelStackCoverArt(c *ui.Context, stack jewelStack, side float32) jewelStack {
	urls := stack.urls
	if a.art == nil {
		return stack
	}
	px := min(640, artPixels(side*.73, c.PixelScale()))
	// No four-way cold decode burst. A completed ordinary cover
	// request invalidates the view and gives the next missing slot its
	// turn. Already-decoded neighbors appear immediately.
	canRequest := true
	for _, url := range urls {
		if url != "" && a.art.busy[regularCoverRequest(url, px)] {
			canRequest = false
			break
		}
	}
	for _, i := range []int{0, 2, 1, 3} {
		url := urls[i]
		if url == "" {
			continue
		}
		art := a.homePreviewCover(url, px)
		if bmp := bitmap(art); bmp != nil {
			w, h := bmp.Size()
			if min(w, h) >= px {
				art.used = a.art.now()
				stack.bitmaps[i] = bmp
				continue
			}
		}
		key := regularCoverRequest(url, px)
		if sharp := a.art.art[key]; bitmap(sharp) != nil {
			sharp.used = a.art.now()
			art = sharp
		} else if sharp == nil && canRequest {
			canRequest = false
			if request := a.art.getCover(url, px, false); bitmap(request) != nil {
				art = request
			}
		}
		stack.bitmaps[i] = bitmap(art)
	}
	return stack
}

func paintJewelAcrylic(p *ui.Painter, r ui.Rect, d jewelTones, tray bool) {
	// Multiple transparent layers mimic clear injection-molded plastic
	// with thick edge facets, interior reflections, and dark rear bevel.
	inner := insetLiquidRect(r, 6)
	p.FillGradient(inner, ui.LinearGradient{Angle: 140, Stops: []ui.GradientStop{
		{Color: d.shine.Alpha(.33), At: 0}, {Color: d.rim.Alpha(.14), At: .16},
		{Color: d.plate.Alpha(.34), At: .42}, {Color: d.bed.Alpha(.37), At: .75},
		{Color: d.shine.Alpha(.20), At: 1},
	}}, 4)
	p.FillGradient(insetLiquidRect(r, 10), ui.LinearGradient{Angle: 116, Stops: []ui.GradientStop{
		{Color: d.shine.Alpha(.10), At: 0}, {Color: ui.Transparent, At: .23},
		{Color: d.shine.Alpha(.085), At: .32}, {Color: ui.Transparent, At: .55},
		{Color: d.bed.Alpha(.27), At: 1},
	}}, 3)
	if tray {
		track := insetLiquidRect(r, r.W*.048)
		p.Stroke(track, d.bed.Alpha(.78), track.W*.5, 4.1)
		p.Stroke(insetLiquidRect(track, 3), d.shine.Alpha(.44), track.W*.5-3, .9)
	}
}

func paintJewelArtworkStack(p *ui.Painter, r ui.Rect, d jewelTones, side float32, stack jewelStack, rasters *[4]jewelDecorRaster) {
	cy := r.Y + r.H*.46
	n := side * .73
	d = jewelPrismTones(d)
	budget := 1
	// Source faces are immutable, so the real neighbors that move to a
	// new position on a skip share the same plastic/art/shadow texture.
	// Retain the final tilted image as well: warm disc damage remains a
	// simple axis-aligned image, including on the software renderer.
	old := *rasters
	var next [4]jewelDecorRaster
	for _, i := range []int{1, 0, 3, 2} {
		art := stack.bitmaps[i]
		if art == nil && !stack.present[i] {
			continue
		}
		angle := []float32{-21, -12, 23, 34}[i]
		x, y := r.X+side*.035+float32(i)*side*.105, cy-side*.78-float32(i)*side*.035
		if i >= 2 {
			x = r.X + r.W - n - side*.02 - float32(i-2)*side*.14
			y = cy + side*.13 + float32(i-2)*side*.045
		}
		sin, cos := math.Sincos(float64(angle) * math.Pi / 180)
		const margin = 22
		extent := n*float32(math.Abs(sin)+math.Abs(cos)) + 2*margin
		outer := ui.Rect{X: x + (n-extent)*.5, Y: y + (n-extent)*.5, W: extent, H: extent}
		key := jewelDecorKey{tones: d, arts: [4]*ui.Bitmap{art}, measure: n}
		if old[i].ready(p, outer, key) {
			next[i] = old[i]
			p.ImageRegion(next[i].canvas.Bitmap(), ui.Rect{}, outer, ui.ImageOptions{})
			continue
		}
		faceRect := ui.Rect{W: n + 2*margin, H: n + 2*margin}
		var shared *jewelDecorRaster
		for _, bank := range [2][4]jewelDecorRaster{next, old} {
			for _, slot := range bank {
				if slot.face != nil && slot.face.ready(p, faceRect, key) {
					shared = slot.face
					break
				}
			}
			if shared != nil {
				break
			}
		}
		if shared == nil {
			if budget == 0 {
				// Deferring a cold raster must not erase the entire disc and
				// case. If the slot was painted already, hold that physical
				// pose for this one-shot handoff, otherwise draw its shell.
				if old[i].ready(p, outer, old[i].key) && !p.Preferences().ReduceMotion {
					next[i] = old[i]
					p.ImageRegion(old[i].canvas.Bitmap(), ui.Rect{}, outer, ui.ImageOptions{})
				} else {
					b := ui.Rect{X: x, Y: y, W: n, H: n}
					p.Transform(ui.Rotation(angle), x+n*.5, y+n*.5, func() {
						p.Fill(b, d.plate.Alpha(.75), 4)
						p.Stroke(b, d.rim, 4, 1)
						disc := insetLiquidRect(b, n*.055)
						p.Fill(disc, d.shine, disc.W*.5)
						hub := insetLiquidRect(b, n*.414)
						p.Fill(hub, d.bed, hub.W*.5)
					})
				}
				p.After(12 * time.Millisecond)
				continue
			}
			budget--
			shared = &jewelDecorRaster{}
		}
		face := shared.bitmap(p, faceRect, key, func(cp *ui.Painter, _ ui.Rect) {
			b := ui.Rect{X: margin, Y: margin, W: n, H: n}
			cp.Shadow(b, 5, 4, 8, 10, -3, ui.Hex("#00070d").Alpha(.67))
			paintJewelStackFace(cp, b, art, d)
		})
		next[i] = old[i]
		next[i].face = shared
		next[i].paint(p, outer, key, func(cp *ui.Painter, b ui.Rect) {
			draw := ui.Rect{X: (b.W - faceRect.W) * .5, Y: (b.H - faceRect.H) * .5, W: faceRect.W, H: faceRect.H}
			cp.Transform(ui.Rotation(angle), b.W*.5, b.H*.5, func() {
				cp.ImageRegion(face, ui.Rect{}, draw, ui.ImageOptions{})
			})
		})
	}
	*rasters = next
}

func paintJewelStackFace(p *ui.Painter, b ui.Rect, art *ui.Bitmap, d jewelTones) {
	n := b.W
	p.Fill(b, d.plate.Alpha(.62), 4)
	paintJewelAcrylic(p, b, d, true)
	print := insetLiquidRect(b, n*.055)
	p.Fill(print, ui.Hex("#ced9e1"), print.W*.5)
	p.Clip(print, print.W*.5, func() {
		if art != nil {
			p.Image(art, print, ui.Cover)
		}
		p.FillGradient(print, ui.LinearGradient{Angle: 138, From: d.shine.Alpha(.10), To: d.bed.Alpha(.39)}, print.W*.5)
	})
	p.Stroke(print, d.shine.Alpha(.88), print.W*.5, 1.4)
	hub := insetLiquidRect(b, n*.414)
	p.Fill(hub, ui.Hex("#11161c"), hub.W*.5)
	p.Stroke(hub, d.shine.Alpha(.7), hub.W*.5, 1.1)
	paintJewelFrame(p, b, d)
}

func paintJewelDiscReflection(p *ui.Painter, r ui.Rect, d jewelTones) {
	// A fixed highlight over the rotating photographic print: broad
	// soft overhead sheen plus a narrow bright perpendicular glint.
	s := insetLiquidRect(r, r.W*.023)
	p.FillGradient(s, ui.LinearGradient{Angle: 128, Stops: []ui.GradientStop{
		{Color: ui.Transparent, At: 0}, {Color: ui.Transparent, At: .16},
		{Color: d.shine.Alpha(.08), At: .25}, {Color: d.shine.Alpha(.25), At: .34},
		{Color: d.shine.Alpha(.10), At: .38}, {Color: ui.Transparent, At: .50},
		{Color: ui.Transparent, At: .81}, {Color: d.shine.Alpha(.13), At: .94}, {Color: ui.Transparent, At: 1},
	}}, s.W*.5)
	// A restrained spectrum in a narrow oblique band. The actual
	// photographic print remains dominant and never gets hue-shifted.
	p.FillGradient(s, ui.LinearGradient{Angle: 128, Stops: []ui.GradientStop{
		{Color: ui.Transparent, At: 0}, {Color: ui.Transparent, At: .26},
		{Color: ui.Hex("#f0a5ba").Alpha(.10), At: .29},
		{Color: ui.Hex("#ffe7a0").Alpha(.09), At: .32},
		{Color: ui.Hex("#94e8c8").Alpha(.11), At: .35},
		{Color: ui.Hex("#9cc9ff").Alpha(.12), At: .38},
		{Color: ui.Hex("#c5afff").Alpha(.09), At: .41},
		{Color: ui.Transparent, At: .45}, {Color: ui.Transparent, At: 1},
	}}, s.W*.5)
	p.FillGradient(s, ui.LinearGradient{Angle: 38, Stops: []ui.GradientStop{
		{Color: ui.Transparent, At: 0}, {Color: ui.Transparent, At: .52},
		{Color: d.shine.Alpha(.095), At: .57}, {Color: ui.Transparent, At: .62}, {Color: ui.Transparent, At: 1},
	}}, s.W*.5)
}
