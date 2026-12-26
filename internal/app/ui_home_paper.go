package app

import (
	"strings"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

func (a *app) paperHomeActive() bool {
	return a.settings.AppTheme == "studio-paper" && a.homeFacet == ""
}

func (a *app) paperHome(c *ui.Context) {
	p := a.pal
	width, height := c.Size()
	narrow := width-a.sidebarSize()-2*pagePad < 560
	feature, ok := a.paperFeature()
	ui.Column(c).FillWidth().Gap(14).Margin(0, 0, 20, 0).Children(func() {
		ui.Row(c.Key("imprint")).FillWidth().AlignItems(ui.Center).Gap(12).Children(func() {
			brandMark(c.Key("brand-mark"), 13)
			ui.Text(c, "VYNERO").FontSize(11).FontWeight(800).LetterSpacing(1.8).TextColor(p.accent).Direction(ui.LeftToRight)
			ui.Box(c).Grow(1).Height(1).Background(p.hairline)
		})
		titleSize := float32(48)
		if narrow {
			titleSize = 34
		}
		p.identityHeading(c, ui.Text(c.Key("masthead"), l10n.T("Record room")), titleSize, 750).TextColor(p.text).MaxLines(2)
		if ok {
			a.paperSpread(c.Key("feature"), feature, narrow, width-a.sidebarSize()-2*pagePad, height)
		}
	})
}

func (a *app) paperFeature() (spotify.HomeItem, bool) {
	// Choose from existing visible shortcuts, including the saved Resume
	// pointer. Never promote hidden shortcuts or scan the user's library.
	if !a.settings.HideHomeShortcuts {
		for _, it := range a.gridItems() {
			if it.List == nil || strings.TrimSpace(itemName(&it)) == "" {
				continue
			}
			if strings.HasPrefix(it.ID(), "spotify:album:") || strings.HasPrefix(it.ID(), "spotify:playlist:") {
				return it, true
			}
		}
	}
	return spotify.HomeItem{}, false
}

func (a *app) paperSpread(c *ui.Context, it spotify.HomeItem, narrow bool, available, viewportHeight float32) {
	p := a.pal
	sample := max(100, min(210, available*.27))
	spread := ui.Row(c).Gap(22).AlignItems(ui.Center)
	if narrow {
		/* A short window also has less room above the player. Keep the
		primary action in view instead of reserving it for the artwork. */
		sample = max(80, min(152, available*.57, (viewportHeight-playerBarHeight)*.20))
		spread = ui.Column(c).Gap(14).AlignItems(ui.Start)
	}
	surface := p.sidebar
	if p.identity != nil {
		surface = p.identity.raised
	}
	spread.FillWidth().Padding(15).Background(surface).Radius(4).Border(1, p.hairline).Children(func() {
		cover, art := a.paperSleeve(c.Key("sleeve"), it.List.CoverURL, sample)
		ui.Column(c.Key("feature-copy")).Grow(1).MinWidth(0).Gap(7).AlignItems(ui.Start).Children(func() {
			kind, action := "Playlist", "Open playlist"
			if strings.HasPrefix(it.ID(), "spotify:album:") {
				kind, action = "Album", "Open release"
			}
			ui.Text(c, l10n.T("In the sleeve")+" · "+l10n.T(kind)).TextColor(p.accent).FontSize(12).FontWeight(700).MaxLines(2)
			title := itemName(&it)
			p.identityHeading(c, metadataText(c.Key("title"), title), 29, 700).TextColor(p.text).MaxLines(2).Tooltip(title)
			var names []string
			for i, artist := range it.List.Artists {
				if i >= 3 {
					break
				}
				names = append(names, artist.Name)
			}
			by := strings.Join(names, ", ")
			if by == "" {
				by = it.List.Creator.Nickname
			}
			if by != "" {
				metadataText(c, by).TextColor(p.muted).FontSize(13).MaxLines(2)
			}
			clicked := motionPrimaryButton(c.Key("open"), l10n.T(action)).Label(l10n.T(action) + ": " + title).FocusRing(true).Clicked()
			handled := bitmap(art) != nil && a.collectionOpenFromArtwork(c, it.List, cover, 2, clicked, art, false, false)
			if clicked && !handled {
				a.openItem(&it)
			}
		})
	})
}

// Look at a few known renditions already owned by normal Home art.
// Unlike coverFill this never downloads, decodes, blurs or queues work.
func (a *app) paperSleeve(c *ui.Context, url string, size float32) (ui.Element, *artwork) {
	p := a.pal
	paper := ui.Box(c).Size(size, size).Shrink(0).Center().Background(p.sidebar).Border(1, p.hairline)
	var art *artwork
	paper.Children(func() {
		if url != "" && a.art != nil {
			for _, pixels := range []int{640, 300, 160, artPixels(a.homeShortcutHeight(), c.PixelScale()), 64} {
				key := regularCoverRequest(url, pixels)
				candidate := a.art.cached(key)
				if bitmap(candidate) == nil {
					candidate = a.art.cached(key + "#backdrop")
				}
				if bitmap(candidate) != nil {
					art = candidate
					artImage(c, bitmap(art), 2, 1)
					return
				}
			}
		}
		// A quiet printed sleeve on a cache miss, not an empty image box.
		ui.Box(c).Size(size*.62, size*.62).Radius(size).Center().Border(1, p.accent.Alpha(.46)).Children(func() {
			ui.Box(c).Size(size*.42, size*.42).Radius(size).Center().Border(1, p.accent.Alpha(.33)).Children(func() {
				ui.Box(c).Size(size*.11, size*.11).Radius(size).Background(p.accent)
			})
		})
	})
	return paper, art
}
