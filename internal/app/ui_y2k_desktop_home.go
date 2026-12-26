package app

import (
	"github.com/egoist/mygo/ui"
	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

// The same source items remain in the regular Home sections controller.
// No placeholder lists, title-bar buttons without a function, or fake content.
func (a *app) y2kDesktopHome(c *ui.Context) {
	items := a.gridItems()
	if len(items) == 0 {
		return
	}
	w, _ := c.Size()
	inner := max(220, w-a.sidebarSize()-2*pagePad)
	hero := 0
	if resume, ok := a.homeResumeItem(); ok {
		for i := range items {
			if items[i].ID() == resume.ID() {
				hero = i
				break
			}
		}
	}
	wrap := ui.Column(c.Key("y2k-desktop-home")).FillWidth().Gap(14).Margin(4, 0, 18, 0)
	wrap.Children(func() {
		grid := ui.Row(c.Key("y2k-window-layout")).FillWidth().Gap(12).AlignItems(ui.Stretch)
		if inner < 690 {
			grid = grid.Column()
		}
		grid.Children(func() {
			panel := a.y2kWindow(c, ui.Column(c.Key("launch-window")).Grow(1).MinWidth(0).Padding(7).Gap(8), a.pal.identity.raised)
			panel.Children(func() {
				a.y2kTitleBar(c.Key("launch-caption"), l10n.T("Your shortcuts"), y2kPink, iconHome, nil)
				a.y2kLaunchFeature(c.Key("launch-feature"), &items[hero], inner)
			})
			links := ui.Column(c.Key("directory-window")).Padding(7).Gap(7)
			if inner >= 690 {
				links.Width(min(285, inner*.30)).Shrink(0)
			} else {
				links.FillWidth()
			}
			a.y2kWindow(c, links, a.pal.identity.raised).Children(func() {
				a.y2kTitleBar(c.Key("directory-caption"), l10n.T("Your Library"), y2kLime, folderIcon, nil)
				for _, link := range []struct {
					id   string
					icon *ui.SVG
					page pageKind
				}{
					{"Playlist folders", folderIcon, pagePlaylistFolders},
					{"Recently played", iconRecent, pageRecent},
					{"Browse", iconBrowse, pageBrowse},
				} {
					if a.y2kCommand(c.Key(link.id), l10n.T(link.id), link.icon, y2kAqua, false) {
						a.open(route{page: link.page})
					}
				}
			})
		})
		if len(items) > 1 {
			a.y2kWindow(c, ui.Column(c.Key("y2k-quick-folder")).FillWidth().Padding(7).Gap(8), a.pal.identity.raised).Children(func() {
				a.y2kTitleBar(c.Key("more-caption"), l10n.T("More for you"), y2kAqua, folderIcon, nil)
				ui.Grid(c.Key("y2k-collection-tiles")).FillWidth().Columns(min(4, max(1, int(inner/185)))).Gap(8).Children(func() {
					for i := range items {
						if i != hero {
							a.y2kFileCard(c.Key(items[i].ID()), &items[i])
						}
					}
				})
			})
		}
	})
}

func (a *app) y2kCommand(c *ui.Context, label string, icon *ui.SVG, s y2kSection, selected bool) bool {
	p := a.pal
	fg := p.text
	fill := y2kCaptionColor(s)
	b := ui.ButtonBase(c).Row().MinHeight(34).Padding(4, 9).Gap(7).AlignItems(ui.Center).
		Radius(3).TextColor(fg).FocusRing(true).Label(label).Selected(selected)
	if c.Preferences().HighContrast {
		fill = p.identity.raised
	} else if b.Pressed() || selected {
		fill = fill.Mix(p.accent, .20)
	} else if b.Hovered() {
		fill = fill.Mix(white, .12)
	}
	a.y2kWindow(c, b, fill).Children(func() {
		if icon != nil {
			identityIconAt(c.Key("action-icon"), icon, 15).AccessHidden(true).PassThrough().Shrink(0)
		}
		metadataText(c.Key("action-label"), label).SingleLine().MinWidth(0).FontSize(13).TextColor(fg)
	})
	return b.Clicked()
}

func (a *app) y2kLaunchFeature(c *ui.Context, item *spotify.HomeItem, width float32) {
	p := a.pal
	name := itemName(item)
	card := ui.Row(c).MinHeight(145).Padding(10).Gap(14).AlignItems(ui.Center)
	if width < 490 {
		card.Column().AlignItems(ui.Start)
	}
	a.y2kWindow(c, card, p.bg).Children(func() {
		const art = 126
		cover := ui.Box(c.Key("launch-art")).Size(art, art).Shrink(0).Radius(4).Clip()
		cover.Children(func() { a.itemArt(c.Key("cover"), item, 240, 4) })
		ui.Column(c.Key("launch-details")).Grow(1).MinWidth(0).Gap(8).AlignItems(ui.Start).Children(func() {
			ui.Text(c.Key("resume-label"), l10n.T("Jump back in")).FontSize(12).FontWeight(700).TextColor(p.muted)
			metadataText(c.Key("resume-title"), name).FontSize(min(30, max(21, width*.037))).FontWeight(780).MinWidth(0).
				MaxLines(2).TextColor(p.text).Role(ui.RoleHeading).Level(3)
			ui.Row(c.Key("launch-actions")).Wrap().Gap(7).Children(func() {
				clicked := a.y2kCommand(c.Key("open"), l10n.T("Open"), folderIcon, y2kAqua, false)
				if !a.collectionOpenFromArtwork(c, item.List, cover, 4, clicked, nil, false, false, 40) && clicked {
					a.openItem(item)
				}
				if a.y2kCommand(c.Key("play"), l10n.T("Play"), iconPlay, y2kLemon, false) && !a.homeCollectionPlaying(item) {
					a.playItem(item)
				}
			})
		})
	})
}

func (a *app) y2kFileCard(c *ui.Context, item *spotify.HomeItem) {
	p := a.pal
	name := itemName(item)
	b := ui.ButtonBase(c).Row().FillWidth().MinWidth(0).Height(53).Padding(5, 7).Gap(7).AlignItems(ui.Center).
		FocusRing(true).Label(name).Tooltip(name)
	fill := p.bg
	if b.Hovered() || b.FocusVisible() {
		fill = y2kCaptionColor(y2kPink)
	}
	clicked, handled := b.Clicked(), false
	a.y2kWindow(c, b, fill).Children(func() {
		cover := ui.Box(c.Key("file-cover")).Size(39, 39).Shrink(0).Clip()
		handled = a.collectionOpenFromArtwork(c, item.List, cover, 3, clicked, nil, false, false, 20)
		cover.Children(func() { a.itemArt(c.Key("cover"), item, 120, 3) })
		metadataText(c.Key("filename"), name).Grow(1).MinWidth(0).SingleLine().FontSize(13).FontWeight(650).TextColor(p.text)
	})
	if clicked && !handled {
		a.openItem(item)
	}
}

func (a *app) y2kPaneSurface(c *ui.Context, panel ui.Element) {
	p := a.pal
	a.y2kWindow(c, panel, p.identity.raised)
}
