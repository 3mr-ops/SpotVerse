package app

import (
	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

// The artist portrait supports the name, metadata, and primary actions,
// rather than turning into a banner before the music on the same page.
func (a *app) studioPaperArtist(c *ui.Context, pg *spotify.ArtistPage, stats []string) {
	p := a.pal
	w, _ := c.Size()
	width := max(0, w-a.sidebarSize()-2*(pagePad-12))
	wide := width >= 724
	mat, rule := ui.Hex("#fffaf3"), p.hairline
	ink, quiet := studioPaperInk, studioPaperMuted
	if c.Preferences().HighContrast {
		mat, rule, ink, quiet = p.bg, p.text, p.text, p.text
	}
	photo := a.appearanceArt(pg.ID, pg.Banner) != "" || pg.Avatar != ""
	titleSize := min(49, max(32, width*.052))
	if pg.Verified {
		stats = append([]string{l10n.T("Verified")}, stats...)
	}
	actions := func() { a.artistHeaderActions(c, pg, true) }
	words := func() {
		titleWidth := width - 16
		if wide && photo {
			titleWidth -= min(242, width*.30) + 30
		}
		if !a.collectionTitleWordmark(c, pg.ID, a.appearanceTitle(pg.ID, pg.Name), min(530, max(64, titleWidth)), titleSize*1.45, mat) {
			studioPaperPageTitle(c, a.appearanceTitle(pg.ID, pg.Name), titleSize, ink)
		}
		studioPaperPageFacts(c, stats, quiet)
		if wide {
			actions()
		}
	}
	picture := func(w, h float32) {
		ui.Box(c.Key("paper-artist-mat")).Size(w+10, h+10).Shrink(0).Padding(5).
			Radius(4).Background(mat).Border(1, rule).Children(func() {
			a.studioPaperArtistPhoto(c, pg, width, w, h)
		})
	}
	ui.Column(c.Key("paper-artist-profile")).FillWidth().Padding(3, 0, 0, 0).Gap(8).
		Margin(0, 0, 4, 0).Children(func() {
		if photo && width >= 392 {
			pw, ph := float32(108), float32(108)
			if wide {
				pw = min(242, width*.30)
				ph = min(175, pw*.77)
			}
			ui.Row(c.Key("paper-artist-spread")).FillWidth().Gap(20).AlignItems(ui.Center).Children(func() {
				ui.Column(c.Key("paper-artist-name")).Grow(1).Basis(0).MinWidth(0).Gap(5).Children(words)
				picture(pw, ph)
			})
		} else {
			ui.Column(c.Key("paper-artist-compact")).FillWidth().Gap(5).Children(words)
			if photo {
				picture(min(140, max(72, width-16)), 102)
			}
		}
		if !wide {
			actions()
		}
		ui.Box(c.Key("paper-artist-rule")).FillWidth().Height(1).Background(rule).PassThrough()
	})
}

// Request just the same one cached image as the standard page. A cropped
// press photo still uses the standard banner rendition (or the same 200-DIP
// avatar's 600-pixel rendition), never both and never an original.
func (a *app) studioPaperArtistPhoto(c *ui.Context, pg *spotify.ArtistPage, standardWidth, width, height float32) {
	var bmp *ui.Bitmap
	if banner := a.appearanceArt(pg.ID, pg.Banner); banner != "" {
		bmp = bitmap(a.art.getCover(banner, artPixels(max(300, standardWidth), c.PixelScale()), false))
	} else if pg.Avatar != "" {
		bmp = bitmap(a.art.get(spotify.Sized(pg.Avatar, 600), false))
	}
	if bmp == nil {
		ui.Box(c).Size(width, height).Radius(3).Background(a.pal.hover).PassThrough()
		return
	}
	ui.Image(c, bmp).Size(width, height).Fit(ui.Cover).Radius(3).PassThrough()
}
