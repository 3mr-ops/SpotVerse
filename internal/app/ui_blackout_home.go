package app

import (
	"image"
	"image/color"
	"math"
	"math/rand/v2"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

func (a *app) blackoutShell() bool {
	// Both Nothing Home layouts share the same shell; switching the
	// listening dashboard does not move the search or playback controls.
	return a.carbonActive() && a.route.page == pageHome && a.homeFacet == "" && a.sidebarViewport >= 900
}

const blackoutPrintCount = 4
const blackoutFade = 760 * time.Millisecond

type blackoutArtwork struct {
	current, prior int
	at, next       time.Time
}

func (a *app) blackoutArtworkAt(c *ui.Context) (current, prior int, from time.Time) {
	st := &a.blackoutArtwork
	now := c.Now()
	reduced := c.Preferences().ReduceMotion
	assign := func(exclude int) int {
		if exclude < 1 || exclude > blackoutPrintCount {
			return rand.IntN(blackoutPrintCount) + 1
		}
		n := rand.IntN(blackoutPrintCount-1) + 1
		if n >= exclude {
			n++
		}
		return n
	}
	if st.current == 0 {
		st.current = assign(a.settings.BlackoutArtwork)
		st.next = now.Add(time.Duration(24+rand.IntN(29)) * time.Second)
		a.settings.BlackoutArtwork = st.current
		a.settings.save()
	} else if !reduced && !c.WindowHidden() && !now.Before(st.next) {
		st.prior, st.current = st.current, assign(st.current)
		st.at, st.next = now, now.Add(time.Duration(24+rand.IntN(29))*time.Second)
		a.settings.BlackoutArtwork = st.current
		a.settings.save()
	}
	if !reduced && !c.WindowHidden() {
		c.After(max(time.Millisecond, st.next.Sub(now)))
		if st.prior != 0 && now.Before(st.at.Add(blackoutFade)) {

			return st.current, st.prior, st.at
		}
	}
	return st.current, 0, time.Time{}
}

var blackoutPrints = [blackoutPrintCount]func() *ui.Bitmap{
	blackoutPrintVariant(1), blackoutPrintVariant(2), blackoutPrintVariant(3), blackoutPrintVariant(4),
}

func blackoutPrintVariant(style int) func() *ui.Bitmap {
	return sync.OnceValue(func() *ui.Bitmap {
		const w, h = 640, 410
		im := image.NewNRGBA(image.Rect(0, 0, w, h))
		for y := 2; y < h-2; y += 5 {
			for x := 2; x < w-2; x += 5 {
				dx, dy := float64(x-279), float64(y-152)
				r, angle := math.Hypot(dx, dy), math.Atan2(dy, dx)
				var wave float64
				switch style {
				case 1: // Record-groove crescent.
					if r < 73 || r > 353 || angle < -.65 || angle > 2.1 {
						continue
					}
					wave = math.Mod(r+11*math.Sin(angle*1.6)+7*math.Sin(float64(y)*.028), 21)
				case 2: // Two radio fields interleaving diagonally.
					u := math.Hypot(float64(x-540), float64(y+30)*1.24)
					v := math.Hypot(float64(x-220), float64(y-350)*.75)
					if u > 490 || v > 455 || x+y/4 < 120 {
						continue
					}
					wave = math.Mod(u+.31*v+17*math.Sin(v*.045), 25)
				case 3: // Elliptical satellite rings, double center.
					u := .85*dx + .53*dy
					v := -.53*dx + .85*dy
					r = math.Hypot(u*.75, v*1.45)
					if r < 50 || r > 292 || (v < 0 && x < 198) {
						continue
					}
					wave = math.Mod(r+14*math.Sin(v*.032), 24)
				case 4: // Sloping relief contours across a broad folded fan.
					u, v := float64(x-418), float64(y-190)
					if math.Hypot(u*.82, v) > 287 || x+y/2 < 141 {
						continue
					}
					wave = math.Mod(560+.62*u+.92*v+66*math.Sin(u*.013)+23*math.Sin(v*.024), 22)
				}
				if wave > 11 {
					continue
				}
				ink := color.NRGBA{R: 199, G: 194, B: 175, A: uint8(142 + 55*math.Cos(r*.012)*math.Cos(r*.012))}
				for iy := -2; iy <= 2; iy++ {
					for ix := -2; ix <= 2; ix++ {
						if absBlackout(ix)+absBlackout(iy) <= 2 {
							im.SetNRGBA(x+ix, y+iy, ink)
						}
					}
				}
			}
		}
		return ui.NewBitmap(im)
	})
}
func absBlackout(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func (a *app) blackoutTop(c *ui.Context) {
	p := a.pal
	bar := ui.Row(c.Key("blackout-top")).Absolute().Top(0).Left(0).Right(0).
		Height(topBar(c)).Background(p.bg).BorderWidth(0, 0, 1, 0).BorderColor(p.hairline).
		Padding(0, max(18, c.TitleBar().Right+9), 0, max(18, c.TitleBar().Left+9)).AlignItems(ui.Center).Gap(12).DragWindow()
	bar.Children(func() {
		brandMark(c.Key("signal"), 22)
		ui.Text(c.Key("brand"), l10n.T("Vynero")).FontSize(15).FontWeight(760).TextColor(p.text).Shrink(0)
		current := ui.ButtonBase(c.Key("home")).MinHeight(34).Padding(3, 10).Radius(6).FocusRing(true).
			Label(l10n.T("Made for you")).Selected(true).Current(ui.CurrentPage).Background(p.identity.raised).Border(1, p.text)
		a.tour.anchor(tourLibrary, current)
		current.Children(func() { ui.Text(c, l10n.T("Home")).FontSize(13).SingleLine().TextColor(p.text) })
		if a.carbonChoice(c.Key("library"), l10n.T("Your Library"), false, ui.Color{}) {
			a.open(route{page: pagePlaylistFolders})
		}
		if a.carbonChoice(c.Key("now-playing"), l10n.T("Now Playing"), false, ui.Color{}) {
			a.nowPlaying, a.npPane = true, a.defaultNowPlayingPane()
			a.redraw()
		}
		field := ui.Row(c.Key("blackout-search")).Grow(1).MinWidth(80).MaxWidth(365).Height(30).Radius(4).
			Background(p.sidebar).Border(1, p.hairline).AlignItems(ui.Center).PaddingX(8).Gap(6)
		a.tour.anchor(tourSearch, field)
		focused := c.Focused(a.searchBox)
		if focused {
			field.Border(1, p.accent)
		}
		field.Children(func() {
			identityIcon(c, iconSearch).Size(13, 13).TextColor(p.muted)
			a.sidebarSearchInput(c)
		})
		a.suggest(c, field, focused)
		ui.Box(c).Grow(1).MinWidth(0)
		a.compactUpdateBadge(c)
		if a.tour.anchor(tourSettings, iconButton(c.Key("blackout-settings"), iconSettings, 16, p.text, l10n.T("Settings"))).Clicked() {
			a.openSettings()
		}
	})
}

func (a *app) blackoutFeature(c *ui.Context, item *spotify.HomeItem, width float32, resume bool) {
	p := a.pal
	_, h := c.Size()
	compact := width < 600
	height := min(float32(540), max(float32(276), h*.51))
	if compact {
		height = min(340, height)
	}
	frame := ui.Box(c).FillWidth().Height(height).Clip().Background(p.bg.Mix(p.sidebar, .64))
	if c.Preferences().HighContrast {
		frame.Border(1, p.text)
	}
	frame.Children(func() {
		if !c.Preferences().HighContrast && !compact {
			ui.Box(c.Key("print-bed")).Absolute().End(0).Top(0).Bottom(0).Width(width * .54).Background(p.sidebar).PassThrough()
			current, prior, from := a.blackoutArtworkAt(c)
			print := blackoutPrints[current-1]()
			var prev *ui.Bitmap
			if prior != 0 {
				prev = blackoutPrints[prior-1]()
			}
			ui.Box(c.Key("graphic")).Absolute().End(0).Top(0).Bottom(0).Width(width * .54).
				PassThrough().AccessHidden(true).Draw(func(paint *ui.Painter, r ui.Rect) {
				if prev == nil {
					paint.Image(print, r, ui.Cover)
					return
				}
				f := smoothWordRamp(float32(paint.Now().Sub(from)) / float32(blackoutFade))
				if f < 1 {
					drawBlackoutPrint(paint, prev, r, 1-f)
					paint.AnimationFrameRate(activePaintFPS)
				}
				drawBlackoutPrint(paint, print, r, f)
			})
			signal := min(50, height*.115)
			ui.Box(c.Key("print-signal")).Absolute().End(width*.17).Top(height*.16).Size(signal, signal).Radius(signal * .5).Background(p.accent.Mix(p.bg, .26)).PassThrough()
		}
		cw := width * .48
		if compact {
			cw = width - 24
		}
		inset := min(34, width*.035)
		ui.Column(c.Key("blackout-copy")).Absolute().Start(inset).Top(0).Bottom(0).Width(max(155, cw-inset)).
			AlignItems(ui.Start).Justify(ui.Center).Gap(15).Children(func() {
			label := l10n.T("Featured collection")
			if resume {
				label = l10n.T("Jump back in")
			}
			ui.Text(c.Key("eyebrow"), label).FontSize(12).TextColor(p.muted)
			// Keep the approved editorial headline; stream the user's real lead item below it.
			carbonTitle(c.Key("editorial"), l10n.T("Listen after midnight."), max(29, min(72, min(width*.065, height*.175))), p.text).
				Role(ui.RoleHeading).Level(2).Label(l10n.T("Your shortcuts"))
			metadataText(c.Key("feature-name"), itemName(item)).FontSize(17).MinWidth(0).SingleLine().TextColor(p.muted)
			ui.Row(c.Key("feature-actions")).Wrap().Gap(8).Children(func() {
				if a.homeCollectionPlaying(item) {
					ui.Text(c.Key("playing"), l10n.T("Playing")).FontSize(13).TextColor(p.accent).Padding(7, 9)
				} else if a.carbonChoice(c.Key("play"), l10n.T("Play"), true, p.accent) {
					a.playItem(item)
				}
				open := l10n.T("Open playlist")
				if item.Artist != nil {
					open = l10n.T("Open")
				} else if item.Episode != nil {
					open = l10n.T("Open")
				} else if item.List != nil && strings.HasPrefix(item.List.ID, "spotify:album:") {
					open = l10n.T("Open album")
				}
				if a.carbonChoice(c.Key("open"), open, false, ui.Color{}) {
					a.openItem(item)
				}
			})
		})
	})
}

func (a *app) blackoutCard(c *ui.Context, item *spotify.HomeItem) {
	p := a.pal
	name := itemName(item)
	b := ui.ButtonBase(c).Row().AlignItems(ui.Center).FillWidth().Height(68).MinWidth(0).Padding(7).Gap(9).Radius(4).FocusRing(true).Label(name).Tooltip(name)
	bg := p.sidebar
	if b.Hovered() {
		bg = p.hover
	}
	if c.Preferences().ReduceMotion {
		b.Background(bg)
	} else {
		b.Background(b.AnimateColor("blackout-hover", bg, ui.Animation{Duration: 140 * time.Millisecond}))
	}
	clicked, handled := b.Clicked(), false
	b.Children(func() {
		cover := ui.Box(c.Key("album")).Size(52, 52).Shrink(0)
		handled = a.collectionOpenFromArtwork(c, item.List, cover, 4, clicked, nil, false, false, 20)
		cover.Children(func() { a.itemArt(c.Key("art"), item, 120, 4) })
		ui.Column(c.Key("labels")).Grow(1).MinWidth(0).Gap(3).Children(func() {
			metadataText(c, name).FontSize(13).FontWeight(700).SingleLine().MinWidth(0).TextColor(p.text)

		})
		_, next := navChevrons(c)
		identityIconAt(c.Key("open"), next, 10).TextColor(p.muted).PassThrough().AccessHidden(true).Shrink(0)
	})
	if clicked && !handled {
		a.openItem(item)
	}
}

func drawBlackoutPrint(p *ui.Painter, art *ui.Bitmap, r ui.Rect, alpha float32) {
	w, h := art.Size()
	if alpha <= 0 || w == 0 || h == 0 || r.H <= 0 || r.W <= 0 {
		return
	}
	scale := max(r.W/float32(w), r.H/float32(h))
	x, y := r.W/scale, r.H/scale
	src := ui.Rect{X: (float32(w) - x) / 2, Y: (float32(h) - y) / 2, W: x, H: y}
	p.ImageRegion(art, src, r, ui.ImageOptions{Tint: white.Alpha(alpha)})
}

// Aliased Liked Songs cards in the feed and Library point to the same
// collection. Keep the canonical entry and leave other collections alone.
func blackoutCollections(items []spotify.HomeItem) []spotify.HomeItem {
	likedTitle := ""
	for i := range items {
		if items[i].ID() == spotify.LikedURI {
			likedTitle = itemName(&items[i])
			break
		}
	}
	if likedTitle == "" {
		return items
	}
	out := make([]spotify.HomeItem, 0, len(items))
	for _, it := range items {
		if it.List == nil || it.ID() == spotify.LikedURI || !strings.EqualFold(itemName(&it), likedTitle) {
			out = append(out, it)
		}
	}
	return out
}

func (a *app) blackoutCards(c *ui.Context, items []spotify.HomeItem, rest []int, columns int) {
	rows := (len(rest) + columns - 1) / columns
	ui.Column(c).FillWidth().Gap(10).Children(func() {
		for row := range rows {
			n := len(rest)
			count := (n + rows - row - 1) / (rows - row)
			line := rest[:count]
			ui.Grid(c.Key(row)).FillWidth().Columns(count).Gap(10).Children(func() {
				for _, i := range line {
					a.blackoutCard(c.Key(items[i].ID()), &items[i])
				}
			})
			rest = rest[count:]
		}
	})
}
