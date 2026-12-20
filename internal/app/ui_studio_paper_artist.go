package app

import (
	"github.com/egoist/mygo/ui"

	"vinyl/internal/spotify"
)

// studioPaperArtist is a magazine masthead, not a tinted banner: the
// artist's name occupies the lead column, the press photo sits on the
// other page edge, and the same actions run in a separate band below.
func (a *app) studioPaperArtist(c *ui.Context, pg *spotify.ArtistPage, stats []string, kind func(ui.Color)) {
	p := a.pal
	w, _ := c.Size()
	width := max(0, w-a.sidebarSize()-2*(pagePad-12))
	wide := width >= 724
	paper, mat, rule := ui.Hex("#fff6e8"), ui.Hex("#fffaf3"), ui.Hex("#b7a08a")
	ink, quiet, accent := studioPaperInk, studioPaperMuted, p.accent
	if c.Preferences().HighContrast {
		paper, mat, rule, ink, quiet, accent = p.bg, p.bg, p.text, p.text, p.text, p.text
	}
	photo := pg.Banner != "" || pg.Avatar != ""
	titleSize := min(66, max(34, width*.07))
	if !wide {
		titleSize = min(44, titleSize)
	}
	words := func() {
		kind(accent)
		title := metadataText(c, pg.Name).FontSize(titleSize).FontWeight(700).LineHeight(1.13).TextColor(ink).
			Role(ui.RoleHeading).Level(1)
		if c.Direction() != ui.RightToLeft && lyricDirection(pg.Name) != ui.RightToLeft {
			title.Font("Georgia, Times New Roman, " + appFont()).LetterSpacing(-.65)
		}
		if len(stats) > 0 {
			ui.Row(c.Key("paper-artist-audience")).FillWidth().Wrap().Gap(8).Children(func() {
				for _, stat := range stats {
					ui.Box(c).Padding(3, 8).Radius(4).Background(mat).Border(.7, rule).Children(func() {
						ui.Text(c, stat).Direction(lyricDirection(stat)).FontSize(12).TextColor(quiet).FontFeatures("tnum")
					})
				}
			})
		}
	}
	picture := func(imageWidth, imageHeight float32) {
		ui.Box(c.Key("paper-artist-mat")).Size(imageWidth+16, imageHeight+16).Shrink(0).Padding(8).
			Radius(4).Background(mat).Border(1, rule).Children(func() {
			a.studioPaperArtistPhoto(c, pg, width, imageWidth, imageHeight)
		})
	}
	inset := float32(19)
	if wide {
		inset = 24
	}
	ui.Column(c.Key("paper-artist-profile")).FillWidth().Margin(0, 0, 20, 0).Gap(12).
		Radius(7).Background(paper).Border(1, rule).Children(func() {
		// This quiet colored rule and the split are static; no blur, shader
		// layer, texture, animation, or new assets are needed.
		ui.Column(c).FillWidth().Padding(1, inset, 0, inset).PassThrough().Children(func() {
			ui.Box(c).FillWidth().Height(3).Background(accent)
		})
		if photo && width >= 392 {
			pw, ph := float32(116), float32(116)
			if wide {
				pw = min(306, width*.33)
				ph = min(214, pw*.77)
			}
			ui.Row(c.Key("paper-artist-spread")).FillWidth().Padding(2, inset, 4, inset).Gap(inset).
				AlignItems(ui.Center).Children(func() {
				ui.Column(c.Key("paper-artist-name")).Grow(1).Basis(0).MinWidth(0).Gap(9).Children(words)
				picture(pw, ph)
			})
		} else {
			ui.Column(c.Key("paper-artist-compact")).FillWidth().Padding(2, inset, 4, inset).Gap(9).Children(func() {
				words()
				if photo {
					picture(min(160, max(72, width-2*inset-16)), 108)
				}
			})
		}
		ui.Column(c.Key("paper-artist-actions")).FillWidth().Padding(0, inset, 13, inset).Gap(10).Children(func() {
			ui.Box(c).FillWidth().Height(1).Background(rule).PassThrough()
			a.artistHeaderActions(c, pg, true)
		})
	})
}

// Request just the same one cached image as the standard page. A cropped
// press photo still uses the standard banner rendition (or the same 200-DIP
// avatar's 600-pixel rendition), never both and never an original.
func (a *app) studioPaperArtistPhoto(c *ui.Context, pg *spotify.ArtistPage, standardWidth, width, height float32) {
	var bmp *ui.Bitmap
	if pg.Banner != "" {
		bmp = bitmap(a.art.getCover(pg.Banner, artPixels(max(300, standardWidth), c.PixelScale()), false))
	} else if pg.Avatar != "" {
		bmp = bitmap(a.art.get(spotify.Sized(pg.Avatar, 600), false))
	}
	if bmp == nil {
		ui.Box(c).Size(width, height).Radius(3).Background(a.pal.hover).PassThrough()
		return
	}
	ui.Image(c, bmp).Size(width, height).Fit(ui.Cover).Radius(3).PassThrough()
}
