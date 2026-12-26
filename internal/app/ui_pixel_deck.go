package app

import (
	"image"
	"image/color"
	"math"
	"strconv"
	"sync"
	"time"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/l10n"
	"vinyl/internal/player"
	"vinyl/internal/spotify"
)

const etchedDeckMode = "pixel-deck"

var iconEtchedDeck = strokeIcon(`<path d="M2 5h20v14H2zM16 9l-3 3v3"/><circle cx="9" cy="12" r="4.5"/><path d="M8.8 12h.4"/>`)

// One navy instrument instead of an artwork filter. No glass, diffusion,
// extra timer, translucent blur, or speculative audio readout.
var (
	deckPlay  = fillIcon(`<path d="M6 3H9V5H12V7H15V9H18V11H21V13H18V15H15V17H12V19H9V21H6Z"/>`)
	deckPause = fillIcon(`<path d="M5 4h5v16H5zM14 4h5v16h-5z"/>`)
	deckNext  = fillIcon(`<path d="M4 5h3v2h3v2h3v2h3v2h-3v2h-3v2H7v2H4zM18 5h3v14h-3z"/>`)
	deckPrev  = fillIcon(`<g transform="matrix(-1 0 0 1 24 0)"><path d="M4 5h3v2h3v2h3v2h3v2h-3v2h-3v2H7v2H4zM18 5h3v14h-3z"/></g>`)
)

func (a *app) etchedDeckActive(w, h float32) bool {
	return a.lyricsVisualizerMode() == etchedDeckMode && w >= 860 && h >= 560 && a.npPane != paneStage && !(a.pl.ShowsVideo() && a.mvPage() != nil)
}

func deckFraction(pos, dur time.Duration) (float64, bool) {
	if dur <= 0 {
		return 0, false
	}
	return min(1, max(0, float64(pos)/float64(dur))), true
}

const deckGrid = 136
const deckDiscX, deckDiscY = 62, 68
const etchedSpinPeriod = 5 * time.Second // 12 RPM, a calmer visual speed

type etchedPrints struct {
	base, record, arm *ui.Bitmap
}

// Only the disc turns. The perforated board and stamped tonearm are
// independent, shared pixel textures at the same fixed design scale.
var etchedPrint = sync.OnceValue(func() etchedPrints {
	bounds := image.Rect(0, 0, deckGrid, deckGrid)
	base, record, arm := image.NewRGBA(bounds), image.NewRGBA(bounds), image.NewRGBA(bounds)
	bayer := [...]int{0, 8, 2, 10, 12, 4, 14, 6, 3, 11, 1, 9, 15, 7, 13, 5}
	for y := range deckGrid {
		for x := range deckGrid {
			dx, dy := float64(x-deckDiscX), float64(y-deckDiscY)
			r := math.Hypot(dx, dy)
			threshold := bayer[x%4+y%4*4]
			switch {
			case r <= 56:
				shine := 1 - min(1, math.Abs(dx*.82+dy*.57)/17)
				shine *= shine
				light := 2 + int(11*shine)
				b := uint8(24 + (int(r)/2%2)*9)
				if threshold < light {
					b += 31 + uint8(76*shine)
				}
				if r > 54 || r > 51.2 && r <= 52.3 {
					b += 49
				}
				record.SetRGBA(x, y, color.RGBA{b, b, b, 255})
			case r > 60 && r <= 61 && (x+y)%3 == 0:
				base.SetRGBA(x, y, color.RGBA{116, 116, 116, 255})
			case x > 2 && y > 3 && x%4 == 2 && y%4 == 2:
				b := uint8(24 + y/9)
				base.SetRGBA(x, y, color.RGBA{b, b, b, 255})
			}
		}
	}
	plot := func(x, y, size int, ink color.RGBA) {
		for yy := y; yy < y+size; yy++ {
			for xx := x; xx < x+size; xx++ {
				arm.SetRGBA(xx, yy, ink)
			}
		}
	}
	metal := color.RGBA{207, 207, 207, 255}
	dim := color.RGBA{112, 112, 112, 255}
	plot(111, 16, 16, dim)
	plot(113, 18, 12, metal)
	plot(115, 20, 8, color.RGBA{71, 71, 71, 255})
	for x := 85; x < 120; x++ {
		y := 25 + (119-x)*43/34
		plot(x, y+1, 4, dim)
		plot(x, y, 2, metal)
	}
	for i := range 7 {
		plot(84-i, 68+i/2, 4, metal)
	}
	return etchedPrints{ui.NewBitmap(base).Pixelated(), ui.NewBitmap(record).Pixelated(), ui.NewBitmap(arm).Pixelated()}
})

func (a *app) pixelDeckPlatter(c *ui.Context, plate float32, cover *ui.Bitmap, tint, dim ui.Color) ui.Element {
	prints := etchedPrint()
	opts := ui.ImageOptions{Tint: tint}
	hidden, reduced := c.WindowHidden(), c.Preferences().ReduceMotion
	return ui.Box(c.Key("pixel-platter")).Size(plate, plate).Children(func() {
		printLayer := func(key string) ui.Element {
			return ui.Box(c.Key(key)).Absolute().Top(0).Bottom(0).Left(0).Right(0).PassThrough().AccessHidden(true)
		}
		printLayer("pixel-print").Draw(func(p *ui.Painter, r ui.Rect) {
			p.ImageRegion(prints.base, ui.Rect{}, r, opts)
		})
		printLayer("pixel-record").Draw(func(p *ui.Painter, r ui.Rect) {
			cx, cy := r.X+r.W*deckDiscX/deckGrid, r.Y+r.H*deckDiscY/deckGrid
			size, angle := r.W*.294, float32(0)
			label := ui.Rect{X: cx - size/2, Y: cy - size/2, W: size, H: size}
			if !reduced {
				angle = float32(a.pl.Position()%etchedSpinPeriod) * 360 / float32(etchedSpinPeriod)
				// Paint this drawing only. Lyrics, rack and controls keep
				// their existing timing rather than rebuilding for each paint.
				if !hidden && a.nowPlaying && a.pl.Playing() && a.pl.Ready() {
					p.AnimationFrameRate(activePaintFPS)
				}
			}
			p.Transform(ui.Rotation(angle), cx, cy, func() {
				p.ImageRegion(prints.record, ui.Rect{}, r, opts)
				p.Fill(label, ui.Hex("#20252c"), size/2)
				if cover != nil {
					p.Clip(label, size/2, func() { p.Image(cover, label, ui.Cover) })
				} else {
					p.Fill(ui.Rect{X: cx - 4.5, Y: cy - 4.5, W: 9, H: 9}, dim, 0)
				}
			})
		})
		printLayer("pixel-tonearm").Draw(func(p *ui.Painter, r ui.Rect) {
			p.ImageRegion(prints.arm, ui.Rect{}, r, opts)
		})
		label := plate * .294
		ui.Box(c.Key("pixel-label")).Label(l10n.T("Album cover")).Absolute().
			Left(plate*deckDiscX/deckGrid-label/2).Top(plate*deckDiscY/deckGrid-label/2).
			Size(label, label).PassThrough()
	})
}

func (a *app) etchedDeck(c *ui.Context, tr *spotify.Track, art *artwork, tint ui.Color, w, h float32) {
	inset := min(34, w*.023)
	width := min(1312, w-2*inset)
	left := width * .59
	plate := max(120, min(left-56, h-285, 600))
	palette := pixelDeckColors(a.settings.PixelDeckColor, tint, c.Preferences().HighContrast)
	ink, dim, line := palette.ink, palette.dim, palette.line
	ui.Column(c.Key("pixel-instrument")).AlignSelf(ui.Center).Grow(1).MinHeight(0).Width(width).Margin(4, 0, 14, 0).
		Background(palette.bed).TextColor(ink).Border(1, line).Clip().Children(func() {
		ui.Row(c.Key("pixel-bay")).Grow(1).MinHeight(0).AlignItems(ui.Stretch).Background(palette.stage).Children(func() {
			ui.Column(c.Key("pixel-engraving")).Width(left).MinHeight(0).Center().Children(func() {
				a.nowPlayingHero(c, tr, a.pixelDeckPlatter(c, plate, bitmap(art), palette.plate, dim), ui.ElementTransition{})
			})
			ui.Box(c.Key("pixel-divider")).Width(1).Background(line)
			ui.Column(c.Key("pixel-readout")).Grow(1).Basis(0).MinWidth(0).MinHeight(0).Clip().Padding(10, 16, 0, 16).Font(quoteMono).Children(func() {
				title := lyricsName(tr)
				if a.npPane == paneQueue {
					title = l10n.T("Up next")
				}
				ui.Row(c).Shrink(0).Height(23).Gap(7).AlignItems(ui.Center).Children(func() {
					ui.Box(c).Width(9).Height(2).Background(ink)
					ui.Text(c, title).Font(quoteFontFor(title, quoteMono)).FontSize(12).FontWeight(750).TextColor(dim)
				})
				ui.Column(c.Key(a.npPane)).Grow(1).MinHeight(0).Children(func() {
					if a.npPane == paneQueue {
						a.queuePane(c)
					} else {
						a.lyricsPane(c, tr, h)
					}
				})
			})
		})
		ui.Box(c.Key("pixel-seam")).FillWidth().Height(1).Background(line)
		a.pixelDeckControls(c, tr, tint, palette, left)
	})
}

func (a *app) pixelDeckControls(c *ui.Context, tr *spotify.Track, tint ui.Color, palette pixelDeckPalette, left float32) {
	ink, dim, line := palette.ink, palette.dim, palette.line
	pos, dur := a.pl.Position(), a.pl.Duration()
	percent := "-"
	if f, ok := deckFraction(pos, dur); ok {
		percent = strconv.Itoa(int(math.Round(f*100))) + "%"
	}
	ui.Column(c.Key("pixel-control-bank")).Shrink(0).FillWidth().Padding(7, 12, 9, 12).Gap(5).
		Background(palette.well).Children(func() {
		ui.Row(c.Key("pixel-metadata")).Gap(6).AlignItems(ui.Center).Children(func() {
			ui.Column(c.Key("pixel-credits")).Grow(1).Basis(0).MinWidth(0).Children(func() {
				title := func() {
					metadataText(c, tr.Name).MaxLines(1).Font(quoteFontFor(tr.Name, quoteMono)).FontSize(19).FontWeight(750).TextColor(ink)
				}
				if tr.Album.ID == "" {
					title()
				} else {
					link := ui.ButtonBase(c.Key("pixel-album-link")).AlignSelf(ui.Start).MaxWidthPercent(100).FocusRing(true).Label(tr.Name)
					if link.Hovered() || link.FocusVisible() {
						link.Background(palette.stage)
					}
					link.Children(title)
					if link.Clicked() {
						a.nowPlaying = false
						a.goTo(route{page: pagePlaylist, playlist: tr.Album.ID})
					}
				}
				a.artistLinks(c.Key("by"), tr.Artists, 12, dim, ink)
			})
			if a.pl.HasVideo() {
				a.mvButton(c)
			}
			a.likeButton(c.Key("favorite"), tr, 17, ink)
			a.nowPlayingSongMenu(c.Key("more"), tr, 17, ink, tint)
		})
		ui.Row(c.Key("pixel-seek")).Direction(ui.LeftToRight).AlignItems(ui.Center).Gap(9).Children(func() {
			deckNumber(c, clock(pos), ink)
			a.drawScrubber(c.Key("position"), &a.npScrub, line, ink, 19, ui.Transparent, false).Grow(1).FocusRing(true)
			deckNumber(c, clock(dur), dim)
			ui.Box(c).Width(41).Height(19).Center().Background(palette.stage).Border(1, line).Children(func() {
				deckNumber(c, percent, ink)
			})
		})
		ui.Row(c.Key("pixel-commands")).AlignItems(ui.Center).Gap(7).Children(func() {
			ui.Row(c.Key("pixel-transport")).Direction(ui.LeftToRight).Gap(2).AlignItems(ui.Center).Children(func() {
				if tr.Episode && !a.isRemote() {
					a.rateButton(c.Key("rate"), dim, ink, 26)
				} else {
					icon, label := iconShuffle, l10n.T("Shuffle")
					if a.pl.SmartShuffleActive() && a.smartShuffleAvailable() {
						icon, label = iconSmartShuffle, l10n.T("Smart Shuffle")
					}
					if deckKey(c.Key("shuffle"), icon, nil, label, 40, palette, a.pl.Shuffle()).
						PopoverMenu(a.shuffleMenu, a.frostedContextMenu()).Clicked() {
						a.toggleTransportShuffle()
					}
				}
				if deckKey(c.Key("previous"), iconPrev, deckPrev, l10n.T("Previous"), 50, palette, false).Clicked() {
					a.pl.Prev()
				}
				icon, pixelIcon, label := iconPlay, deckPlay, l10n.T("Play")
				if a.pl.Playing() {
					icon, pixelIcon, label = iconPause, deckPause, l10n.T("Pause")
				}
				if deckKey(c.Key("play"), icon, pixelIcon, label, 64, palette, true).Clicked() {
					a.pl.TogglePlay()
				}
				if deckKey(c.Key("next"), iconNext, deckNext, l10n.T("Next"), 50, palette, false).Clicked() {
					a.pl.Next()
				}
				repeat := iconRepeat
				if a.pl.Repeat() == player.RepeatOne {
					repeat = iconRepeat1
				}
				if deckKey(c.Key("repeat"), repeat, nil, l10n.T("Repeat"), 40, palette, a.pl.Repeat() != 0).Clicked() {
					a.pl.CycleRepeat()
				}
			})
			ui.Spacer(c)
			a.pixelDeckColorPicker(c, palette)
			ui.Spacer(c)
			a.pixelDeckVolume(c, ink, line, min(112, left*.2))
			if a.connect != nil {
				a.nowPlayingConnectButton(c, tint)
			}
		})
	})
}

func deckNumber(c *ui.Context, value string, ink ui.Color) {
	ui.Text(c, value).SingleLine().Font(quoteMono).FontFeatures("tnum").FontSize(12).FontWeight(650).TextColor(ink)
}

func deckKey(c *ui.Context, icon, variant *ui.SVG, label string, width float32, palette pixelDeckPalette, selected bool) ui.Element {
	ink, line := palette.ink, palette.line
	b := ui.ButtonBase(c).Size(width, 33).Shrink(0).Center().FocusRing(true).Label(label).Border(1, line)
	fg, bg := ink, palette.stage
	if selected {
		fg, bg = palette.bed, ink
	} else if b.Hovered() || b.FocusVisible() {
		bg = palette.stage.Mix(ink, .16)
	}
	if b.Pressed() {
		bg = bg.Mix(fg, .2)
	}
	b.Background(bg).TextColor(fg).Children(func() {
		mark := icon
		if variant != nil && c.Theme().IconPack == "" {
			mark = variant
		}
		identityIconAt(c, mark, 17)
	})
	return b
}

func (a *app) pixelDeckVolume(c *ui.Context, ink, line ui.Color, width float32) {
	ui.Row(c.Key("pixel-volume")).Direction(ui.LeftToRight).Gap(5).AlignItems(ui.Center).Children(func() {
		a.muteButton(c, ink)
		v := ui.SliderBase(c.Key("level"), &a.volume, 0, 1).Direction(ui.LeftToRight).Width(width).Height(29).
			FocusRing(true).Label(l10n.T("Volume")).Cursor(ui.CursorPointer)
		a.volumeSliderInput(v)
		if v.Changed() {
			a.setVolume(a.volume)
		}
		value := float32(a.volume)
		v.Draw(func(p *ui.Painter, r ui.Rect) {
			piece := r.W / 12
			for i := range 12 {
				h := float32(4 + i/2)
				fg := line
				if value*12 >= float32(i)+.5 {
					fg = ink
				}
				p.Fill(ui.Rect{X: r.X + float32(i)*piece, Y: r.Y + r.H/2 + 4 - h, W: max(1, piece-2), H: h}, fg, 0)
			}
		})
		deckNumber(c, strconv.Itoa(int(math.Round(a.volume*100)))+"%", ink)
	})
}
