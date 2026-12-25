package app

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

type jewelBookChoiceState struct {
	context string
	album   bool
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

func (a *app) jewelContextPill(c *ui.Context, tr *spotify.Track, book jewelBooklet, d jewelTones, l jewelLayout, choice *jewelBookChoiceState) {
	if jewelPlaylistContext(choice.context) {
		ui.Row(c.Key("jewel-context-toggle")).AlignSelf(ui.Center).Gap(2).Padding(3).Radius(999).
			Background(d.paper.Alpha(.84)).Border(.9, d.rim.Alpha(.42)).Children(func() {
			for i, label := range []string{l10n.T("Playlist"), l10n.T("Album")} {
				selected := (i == 1) == choice.album
				b := ui.ButtonBase(c.Key(i)).Padding(4, 11).Radius(999).FocusRing(true).Label(label).AccessSelected(selected)
				if selected {
					b.Background(d.action.Alpha(.19))
				} else if b.Hovered() {
					b.Background(d.rim.Alpha(.14))
				}
				b.Children(func() { ui.Text(c, label).FontSize(11).FontWeight(650).TextColor(d.ink) })
				if b.Clicked() {
					choice.album = i == 1
				}
			}
		})
	}
	pill := ui.Row(c.Key("jewel-context-pill")).AlignSelf(ui.Center).Width(min(460, l.side*1.80)).MinHeight(36).Padding(4, 8).Gap(7).AlignItems(ui.Center)
	jewelFloatingSurface(pill, d, 19).Children(func() {
		backIcon, _ := navChevrons(c)
		back := ui.ButtonBase(c.Key("case-back")).Label(l10n.T("Back")).Gap(3).Padding(4, 6).Radius(12).AlignItems(ui.Center)
		if back.Hovered() {
			back.Background(d.shine.Alpha(.12))
		}
		back.Children(func() {
			identityIconAt(c, backIcon, 14).TextColor(d.ink)
			ui.Text(c, l10n.T("Back")).FontSize(11).TextColor(d.ink)
		})
		if back.Clicked() {
			a.nowPlaying = false
			if validJewelCollection(book.context) {
				a.goTo(route{page: pagePlaylist, playlist: book.context})
			}
		}
		ui.Box(c).Width(1).Height(20).Background(d.rim.Alpha(.37))
		ui.Column(c.Key("case-metadata")).Grow(1).Basis(0).MinWidth(0).Gap(1).Children(func() {
			metadataText(c, book.name).FontSize(11).FontWeight(700).SingleLine().MinWidth(0).TextColor(d.action)
			metadataText(c, tr.Name).FontSize(10).SingleLine().MinWidth(0).TextColor(d.muted)
		})
		ui.Box(c).Width(1).Height(20).Background(d.rim.Alpha(.37))
		close := ui.ButtonBase(c.Key("case-close")).Label(l10n.T("Close Now Playing")).Padding(4, 6).Radius(12)
		close.Children(func() { ui.Text(c, l10n.T("Close")).FontSize(11).TextColor(d.ink) })
		if close.Clicked() {
			a.nowPlaying = false
		}
		label, icon := l10n.T("Playing"), iconPause
		if !a.pl.Playing() {
			label, icon = l10n.T("Paused"), iconPlay
		}
		play := ui.ButtonBase(c.Key("case-play")).Label(l10n.T("Play/Pause")).Gap(4).Padding(4, 8).Radius(999).Background(d.action).AlignItems(ui.Center).Shrink(0)
		play.Children(func() {
			identityIconAt(c, icon, 12).TextColor(ui.Hex("#0a1a2a"))
			ui.Text(c, label).FontSize(11).FontWeight(650).TextColor(ui.Hex("#0a1a2a"))
		})
		if play.Clicked() {
			a.pl.TogglePlay()
		}
	})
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
				ui.Text(c, fmt.Sprintf("%d / %d", at+1, len(order))).FontSize(11).FontFeatures("tnum").TextColor(d.action)
			}
		})
		if a.npPane == paneQueue {
			metadataText(c, book.name).FontSize(12).SingleLine().TextColor(d.muted).PaddingX(4)
		}
		ui.Divider(c).Background(d.rim.Alpha(.27))
		ui.Column(c.Key(a.npPane)).Grow(1).MinHeight(0).Clip().Transition(nowPlayingPaneTransition).Children(func() {
			if a.npPane == paneLyrics {
				a.lyricsPaneStyled(c, tr, h, true)
			} else {
				a.queuePane(c)
			}
		})
		if a.npPane == paneQueue {
			// A measured sum of known remaining queue items only.
			var duration time.Duration
			valid := at >= 0 && at < len(order)
			for i := at + 1; valid && i < len(order); i++ {
				k := order[i]
				if k < 0 || k >= len(q) || q[k].Length() <= 0 {
					valid = false
					break
				}
				duration += q[k].Length()
			}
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
	dock := ui.Row(c.Key("jewel-transport")).Width(w).AlignSelf(ui.Center).Shrink(0).MinHeight(63).Margin(6, 0, 15, 0).Padding(6, 13).Gap(10).AlignItems(ui.Center)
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

// The finite selection contains only actual nearby queue covers. Keep the
// current cover out: a second copy would imply a different record. The
// previous and next source limits are fixed, no arbitrary catalog fetch.
func jewelStackURLs(q []spotify.Track, order []int, at int, current string) [4]string {
	var urls [4]string
	if at < 0 || at >= len(order) {
		return urls
	}
	seen := map[string]bool{current: true, "": true}
	var before, after []string
	near := func(start, step int) []string {
		var out []string
		for p, n := start, 0; p >= 0 && p < len(order) && n < 8 && len(out) < 4; p, n = p+step, n+1 {
			i := order[p]
			if i < 0 || i >= len(q) {
				continue
			}
			url := q[i].Album.PicURL
			if seen[url] {
				continue
			}
			seen[url] = true
			out = append(out, url)
		}
		return out
	}
	before, after = near(at-1, -1), near(at+1, 1)
	// Previous covers occupy the left, upcoming the right when both
	// are available. At an end of the queue, fill vacant decorative
	// slots with other nearby actual covers, never blank cases.
	for i := 0; i < 2 && i < len(before); i++ {
		urls[i] = before[i]
	}
	for i := 0; i < 2 && i < len(after); i++ {
		urls[i+2] = after[i]
	}
	leftOverflow, rightOverflow := before[min(2, len(before)):], after[min(2, len(after)):]
	for i := range urls {
		if urls[i] != "" {
			continue
		}
		if len(rightOverflow) > 0 {
			urls[i], rightOverflow = rightOverflow[0], rightOverflow[1:]
		} else if len(leftOverflow) > 0 {
			urls[i], leftOverflow = leftOverflow[0], leftOverflow[1:]
		}
	}
	if urls[0] == "" && urls[1] == "" && urls[2] != "" && urls[3] != "" {
		urls[0], urls[3] = urls[3], ""
	}
	if urls[2] == "" && urls[3] == "" && urls[0] != "" && urls[1] != "" {
		urls[2], urls[1] = urls[1], ""
	}
	return urls
}

func (a *app) jewelStackCovers(c *ui.Context, tr *spotify.Track) [4]*ui.Bitmap {
	order, at := a.pl.PlayOrder()
	urls := jewelStackURLs(a.pl.Queue(), order, at, tr.Album.PicURL)
	var stack [4]*ui.Bitmap
	for i, url := range urls {
		if url == "" {
			continue
		}
		px := artPixels(160, c.PixelScale())
		art := a.homePreviewCover(url, px)
		if bitmap(art) == nil {
			art = a.art.getCover(url, px, false)
		}
		stack[i] = bitmap(art)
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

func paintJewelArtworkStack(p *ui.Painter, r ui.Rect, d jewelTones, side float32, stack [4]*ui.Bitmap, rasters *[4]coverFaceRaster) {
	cy := r.Y + r.H*.46
	n := side * .73
	for i, art := range stack {
		if art == nil {
			continue
		} // no decorative blank or invented records
		angle := []float32{-21, -12, 23, 34}[i]
		x, y := r.X+side*.035+float32(i)*side*.105, cy-side*.78-float32(i)*side*.035
		if i >= 2 {
			x = r.X + r.W - n - side*.02 - float32(i-2)*side*.14
			y = cy + side*.13 + float32(i-2)*side*.045
		}
		b := ui.Rect{X: x, Y: y, W: n, H: n}
		// All clips and bevels bake once into a bounded static texture.
		// The tilted stacks do not re-mask images at the disc's refresh.
		bmp := rasters[i].bitmap(p, ui.Rect{W: n, H: n}, art, d.plate, func(cp *ui.Painter, box ui.Rect) {
			paintJewelStackFace(cp, box, art, d)
		})
		p.Transform(ui.Rotation(angle), b.X+n*.5, b.Y+n*.5, func() {
			p.Shadow(b, 5, 4, 8, 10, -3, ui.Hex("#00070d").Alpha(.67))
			p.ImageRegion(bmp, ui.Rect{}, b, ui.ImageOptions{})
		})
	}
}

func paintJewelStackFace(p *ui.Painter, b ui.Rect, art *ui.Bitmap, d jewelTones) {
	n := b.W
	p.Fill(b, d.plate.Alpha(.62), 4)
	paintJewelAcrylic(p, b, d, true)
	print := insetLiquidRect(b, n*.055)
	p.Fill(print, ui.Hex("#ced9e1"), print.W*.5)
	p.Clip(print, print.W*.5, func() {
		p.Image(art, print, ui.Cover)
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
	p.FillGradient(s, ui.LinearGradient{Angle: 38, Stops: []ui.GradientStop{
		{Color: ui.Transparent, At: 0}, {Color: ui.Transparent, At: .52},
		{Color: d.shine.Alpha(.095), At: .57}, {Color: ui.Transparent, At: .62}, {Color: ui.Transparent, At: 1},
	}}, s.W*.5)
}
