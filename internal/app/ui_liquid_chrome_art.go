package app

import (
	"bytes"
	_ "embed"
	"image"
	"image/draw"
	"sync"

	"github.com/egoist/mygo/ui"
	"golang.org/x/image/webp"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

// These are static original decorations only. Metadata, cover art, buttons,
// sliders, text, menus, hit targets and semantics are drawn by the app.
//
//go:embed chrome/liquid-sleeve.webp
var liquidSleeveBytes []byte

//go:embed chrome/liquid-banner.webp
var liquidBannerBytes []byte

//go:embed chrome/liquid-button.webp
var liquidButtonBytes []byte

func chromeLazyBitmap(data []byte) func() *ui.Bitmap {
	return sync.OnceValue(func() *ui.Bitmap {
		pixels, err := webp.Decode(bytes.NewReader(data))
		if err != nil {
			return nil
		}
		return ui.NewBitmap(pixels)
	})
}

var (
	chromeSleeveImage = chromeLazyBitmap(liquidSleeveBytes)

	chromeBannerTint = chromeAdaptiveAsset(liquidBannerBytes)
	chromeSleeveTint = chromeAdaptiveAsset(liquidSleeveBytes)
	chromeButtonTint = chromeAdaptiveAsset(liquidButtonBytes)
)

func chromeDecoration(c *ui.Context, bmp *ui.Bitmap, fit ui.Fit) {
	if bmp != nil {
		ui.Image(c, bmp).Absolute().Top(0).Left(0).Right(0).Bottom(0).Fit(fit).
			PassThrough().AccessHidden(true)
	}
}

func (a *app) chromeLiquidButton(c *ui.Context, label string, icon *ui.SVG, size float32, playing *bool) ui.Element {
	p := a.pal
	hc := c.Preferences().HighContrast
	ink := p.onAccent
	b := ui.ButtonBase(c).Size(size, size).Shrink(0).Center().Label(label).Tooltip(label).Radius(size / 2).FocusRing(true).TextColor(ink)
	if hc {
		ink = p.text
		b.TextColor(ink).Background(p.sidebar).Border(2, ink)
	} else {
		b.Background(p.identity.selected)
		if b.Hovered() || b.FocusVisible() {
			b.Border(1, p.accent)
		}
	}
	b.Children(func() {
		if !hc {
			chromeDecoration(c.Key("specular"), chromeButtonTint(ui.Color{}), ui.Contain)
		}
		if b.Pressed() {
			ui.Box(c.Key("press")).Absolute().Top(1).Left(1).Right(1).Bottom(1).Radius(size / 2).Background(p.bg.Alpha(.12)).PassThrough()
		}
		ui.Box(c.Key("face-glyph")).Absolute().Top(0).Left(0).Right(0).Bottom(0).
			Center().ZIndex(2).PassThrough().AccessHidden(true).Children(func() {
			if playing == nil {
				identityIconAt(c.Key("glyph"), icon, size*.42).TextColor(ink).PassThrough()
			} else {
				mark := iconPlay
				if *playing {
					mark = iconPause
				}
				identityIconAt(c.Key("glyph"), mark, size*.48).TextColor(ink).PassThrough()
			}
		})
	})
	return b
}

func (a *app) chromeLiquidTransport(c *ui.Context, size float32) {
	pl := a.pl
	playing := pl.Playing()
	ui.Row(c).Direction(ui.LeftToRight).Gap(8).AlignItems(ui.Center).Justify(ui.Center).Children(func() {
		if a.chromeLiquidButton(c.Key("prev"), l10n.T("Previous"), iconPrev, size*.77, nil).Clicked() {
			pl.Prev()
		}
		if a.chromeLiquidButton(c.Key("play"), l10n.T("Play/Pause"), nil, size, &playing).Clicked() {
			pl.TogglePlay()
		}
		if a.chromeLiquidButton(c.Key("next"), l10n.T("Next"), iconNext, size*.77, nil).Clicked() {
			pl.Next()
		}
	})
}

// Shape contains a measured square opening. Artwork never contains or
// replaces the controls; the frame is hit-transparent.
func (a *app) chromeLiquidSleeve(c *ui.Context, tr *spotify.Track, art *artwork, width float32) {
	p := a.pal
	h := width * 4 / 3
	var sleeve *ui.Bitmap
	if !c.Preferences().HighContrast {
		tint := ui.Color{}
		if art != nil {
			tint = art.tint
		}
		sleeve = chromeSleeveTint(tint)
	}
	size := width * .608
	frame := ui.Box(c).Size(width, h).AlignSelf(ui.Center)
	if sleeve == nil {
		frame.Background(p.sidebar).Radius(12).Border(1, p.text)
	}
	frame.Children(func() {
		ui.Box(c.Key("square-album")).Absolute().Top(h*.145).Left(width*.193).Size(size, size).Center().
			Background(p.bg).Radius(6).Children(func() { a.npCoverTreatment(c, tr, art, size, true) })
		chromeDecoration(c.Key("sleeve-rim"), sleeve, ui.Contain)
		ui.Column(c.Key("live-controls")).Absolute().Top(h * .64).Left(width * .21).Right(width * .22).Bottom(h * .15).
			AlignItems(ui.Center).Justify(ui.Center).Gap(6).Children(func() {
			a.chromeLiquidTransport(c.Key("sleeve-transport"), min(60, width*.145))
			a.volumeSlider(c.Key("sleeve-volume"), p.text, p.hairline, min(110, width*.27))
		})
	})
}

func (a *app) chromeLiquidHomeHero(c *ui.Context, item *spotify.HomeItem, w float32) {
	p := a.pal
	name := itemName(item)
	h := min(328, max(191, w*.288))
	hero := ui.Box(c).FillWidth().Height(h).Radius(27).Background(p.bg).Clip()
	if c.Preferences().HighContrast {
		hero.Border(1, p.text)
	}
	hero.Children(func() {
		artSize := min(h*.59, w*.36)
		var artTint ui.Color
		cover := ui.Box(c.Key("cover-window")).Absolute().End(w*.115).Top((h-artSize)/2-h*.037).Size(artSize, artSize).
			Radius(14).Border(1, p.hairline).Clip().PassThrough()
		cover.Children(func() { artTint = a.itemArt(c.Key("cover"), item, 480, 14) })
		if !c.Preferences().HighContrast {
			chromeDecoration(c.Key("mercury-rim"), chromeBannerTint(artTint), ui.FillBox)
		}
		panel := ui.Column(c.Key("content")).Absolute().Start(max(20, w*.105)).End(w * .50).Top(h * .25).Bottom(h * .22).
			Justify(ui.Center).MinWidth(0).Gap(4)
		panel.Children(func() {
			ui.Text(c, l10n.T("Jump back in")).FontSize(12).TextColor(p.muted).SingleLine()
			open := ui.ButtonBase(c.Key("open")).Label(name).FocusRing(true).AlignItems(ui.Start).Radius(6)
			open.Children(func() {
				metadataText(c, name).FontSize(min(54, max(17, w*.056))).FontWeight(760).MinWidth(0).MaxLines(2).TextColor(p.text)
			})
			clicked := open.Clicked()
			if !a.collectionOpenFromArtwork(c, item.List, cover, 14, clicked, nil, false, false, 80) && clicked {
				a.openItem(item)
			}
		})
		ui.Row(c.Key("hero-actions")).Absolute().End(max(19, w*.072)).Bottom(max(19, h*.148)).Children(func() {
			if a.chromeLiquidButton(c.Key("play-feature"), l10n.T("Play"), iconPlay, min(69, max(44, w*.084)), nil).Clicked() {
				a.playItem(item)
			}
		})
	})
}

// Each asset retains one source and only its current variant. Color is
// reflected only into the authored blue accents, never the album image.
func chromeAdaptiveAsset(data []byte) func(ui.Color) *ui.Bitmap {
	source := sync.OnceValue(func() *image.NRGBA {
		img, err := webp.Decode(bytes.NewReader(data))
		if err != nil {
			return nil
		}
		raw := image.NewNRGBA(img.Bounds())
		draw.Draw(raw, raw.Bounds(), img, img.Bounds().Min, draw.Src)
		return raw
	})
	var mu sync.Mutex
	var last ui.Color
	var previous *ui.Bitmap
	return func(tint ui.Color) *ui.Bitmap {
		mu.Lock()
		defer mu.Unlock()
		if previous != nil && last == tint {
			return previous
		}
		raw := source()
		if raw == nil {
			return nil
		}
		dst := image.NewNRGBA(raw.Bounds())
		copy(dst.Pix, raw.Pix)
		r, g, b := float32(tint.R), float32(tint.G), float32(tint.B)
		t := .2126*r + .7152*g + .0722*b
		for i := 0; i < len(dst.Pix); i += 4 {
			c := dst.Pix[i : i+4]
			if c[3] == 0 || int(c[2])-int(c[0]) < 22 || int(c[2])-int(c[1]) < 10 {
				continue
			}
			y := .2126*float32(c[0]) + .7152*float32(c[1]) + .0722*float32(c[2])
			strength := min(.72, float32(int(c[2])-int(c[0]))/110)
			for k, v := range [3]float32{r, g, b} {
				c[k] = uint8(max(0, min(255, y+(v-t)*strength)) + .5)
			}
		}
		last, previous = tint, ui.NewBitmap(dst)
		return previous
	}
}
