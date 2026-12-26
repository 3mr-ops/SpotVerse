package app

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

// The home page, as Spotify's: chips to narrow it to music or podcasts,
// a grid of what the listener played lately, then Spotify's sections, a
// row of cards each, in its order and under its titles.

// homeFacets are the chips over the home page: all of it, its music, its
// podcasts.
var homeFacets = []struct{ id, label string }{{"", "All"}, {"music-chip", "Music"}, {"podcasts-chip", "Podcasts"}}

// What the home page loads, which tests replace.
var (
	homeFeed         = spotify.HomeFeed
	homeSectionItems = spotify.HomeSectionItems
)

// Spotify's green, of its play buttons, which take a black icon.
var (
	spotifyGreen      = ui.Hex("#1ed760")
	spotifyGreenHover = ui.Hex("#3be477")
)

// homeCardMin is how narrow a card of the home page gets, without its
// padding.
const homeCardMin = 150

// shortcutsMax is how many the grid over the sections shows.
const shortcutsMax = 8

var homeNameGlass = shader.MustCompile(`package main
func LayerEffect(pos vec2) vec4 {
	pixel := layerSample(pos)
	y := pos.y / max(1.0, rectSize().y)
	glint := 0.60 * (1.0 - smoothstep(0.18, 0.55, y))
	base := pixel.rgb * (0.77 + 0.23 * smoothstep(0.60, 0.95, y))
	return vec4(mix(base, vec3(pixel.a), glint), pixel.a)
}
`)

func (a *app) homeShelfTitle(c *ui.Context, title string) {
	if a.carbonActive() {
		head := metadataText(c, title).FontSize(22).FontWeight(700).SingleLine().Grow(1).Shrink(1).MinWidth(0).
			Role(ui.RoleHeading).Level(2)
		carbonDisplay(c, head, title, 25)
		return
	}
	if a.pal.identity != nil && (a.pal.identity.editorial || a.pal.identity.poster || a.pal.identity.instrument) {
		a.pal.identityHeading(c, ui.Text(c, title), 22, 700).SingleLine().Grow(1).Shrink(1).MinWidth(0)
		return
	}
	name := a.profileName()
	prefix, suffix, found := strings.Cut(title, name)
	if !found || name == "" || !strings.EqualFold(strings.TrimSpace(prefix), "Made for") &&
		!strings.EqualFold(strings.TrimSpace(prefix), strings.TrimSpace(l10n.T("Made for"))) {
		ui.Text(c, title).FontSize(22).FontWeight(700).LetterSpacing(-0.4).SingleLine().Grow(1).Shrink(1).MinWidth(0)
		return
	}
	p := a.pal
	ui.Row(c).Grow(1).Shrink(1).MinWidth(0).AlignItems(ui.Center).Gap(5).Children(func() {
		ui.Text(c, strings.TrimSpace(prefix)).FontSize(22).FontWeight(700).SingleLine()
		ui.Text(c, name+suffix).FontSize(25).FontWeight(750).TextColor(p.text.Mix(p.accent, 0.22)).
			Effect(homeNameGlass.Effect(shader.Options{})).
			TextShadow(0, 0, 3, p.accent.Alpha(0.30)).
			SingleLine().Shrink(1).MinWidth(0)
	})
}

func (a *app) homePage(c *ui.Context) {
	// A temporary narrower Home must not make new cover-tier requests.
	// This rendering scope does not affect the rail, player or Mini.
	s := &a.materialCompanion
	cacheOnly := s.cacheOnly
	s.cacheOnly = s.width > 0
	defer func() { s.cacheOnly = cacheOnly }()
	if a.homeFacet == coverWallFacet {
		a.chooseFacet("")
	}
	all := a.homeFacet == ""
	var pinned []playlistFolder
	if all {
		pinned = a.homePinnedFolders()
	}
	midnight := a.settings.AppTheme == "midnight" && all
	materialHome := a.materialTheme() && all
	layout := a.homeLayoutState()
	a.folders.homeFolderRaster.beginFrame()
	defer func() {
		if !a.folders.homeFolderRaster.shelf {
			a.folders.homeFolderRaster = homeFolderRasterCache{}
		}
	}()
	if all && layout.snap {
		// Editing replaces whole sections, not their card motion. Commit the
		// structure in one frame so the outgoing shelves cannot overlap.
		layout.snap = false
		c.DisableAnimations()
	}
	hasShortcuts := len(a.homeSections) == 0 && all && (a.broadcastHomeActive() || len(a.gridItems()) > 0)
	if len(a.homeSections) == 0 && !a.homeLoading && !(hasShortcuts && layout.saved.shows(homeShortcutsID, a.settings.HideHomeShortcuts)) &&
		len(pinned) == 0 && layout.account == "" {
		a.centered(c, a.homeErr, a.loadHome)
		return
	}
	top, bottom := a.insets(c)
	// Keep the scroll offset, but never let outgoing browse cards crossfade
	// underneath differently positioned draft cards.
	pageKey := "home"
	if all && layout.editing {
		pageKey = "home-inline-edit"
	}
	page := ui.Scroll(c.Key(pageKey)).TrackScroll(&a.pageScroll).Grow(1).Padding(top+pageGap, pagePad, bottom+48, pagePad).ScrollbarInsets(top, 0, bottom, 0)
	if all && !layout.editing && len(pinned) > 0 {
		page.Draw(func(p *ui.Painter, _ ui.Rect) {
			if !a.folders.homeScrollMoving {
				a.folders.homeFolderRaster.warmOne(p)
			}
		})
	}
	if !layout.editing {
		page.PopoverMenu(a.homeLayoutMenu, a.frostedContextMenu())
	}
	if !a.paperHomeActive() && !midnight && !materialHome && !a.carbonActive() {
		a.homeWash(c, page, top)
	}
	page.Children(func() {
		a.startMark(c)
		defer a.endMark(c)
		lead := func() {
			if a.paperHomeActive() {
				a.paperHome(c.Key("studio-paper-spread"))
			}
			a.homeChips(c)
		}
		if all && layout.editing {
			page.Shortcut(0, ui.KeySpace) // Space in the draft never reaches global playback.
			if page.Shortcut(0, ui.KeyEscape) {
				closeHomeLayout(layout)
				return
			}
			var feed []spotify.HomeSection
			if len(a.homeSections) != 0 {
				feed = a.withPlayedFrom(a.homeSections)
			}
			blocks := a.homeLayoutBlocks(feed)
			a.inlineHomeToolbar(c, layout, blocks, len(pinned) != 0, a.broadcastHomeActive() || len(a.gridItems()) != 0, slices.ContainsFunc(a.played, func(track spotify.Track) bool { return !track.Episode }))
			if layout.editing {
				a.homeDraftPreview(c.Key("home-lead-preview"), lead)
				a.renderHomeLayout(c, blocks, pinned, hasShortcuts, a.homeLoading)
			}
			return
		}
		lead()
		if all {
			if layout.notice != "" {
				ui.Text(c.Key("home-layout-notice"), l10n.T(layout.notice)).TextColor(a.pal.muted).FontSize(13)
			}
			var feed []spotify.HomeSection
			if len(a.homeSections) != 0 {
				feed = a.withPlayedFrom(a.homeSections)
			}
			a.renderHomeLayout(c, a.homeLayoutBlocks(feed), pinned, hasShortcuts, a.homeLoading)
			return
		}
		if len(a.homeSections) == 0 {
			if a.homeLoading {
				if a.settings.HideHomeShortcuts {
					a.shelvesSkeleton(c, a.pageShimmer(c), 2)
				} else {
					a.homeSkeleton(c, a.pageShimmer(c))
				}
			} else {
				a.centered(c, a.homeErr, a.loadHome)
			}
			return
		}
		sections := a.facets[a.homeFacet]
		if sections == nil {
			key := "home:" + a.homeFacet
			if err := a.loadErr[key]; err != "" && !a.loading[key] {
				ui.Column(c).Padding(80, 0).Center().Gap(12).Children(func() {
					ui.Text(c, err).TextColor(a.pal.muted).FontSize(13)
					if motionButton(c, l10n.T("Retry")).Clicked() {
						a.loadFacet(a.homeFacet)
					}
				})
				return
			}
			a.shelvesSkeleton(c, a.pageShimmer(c), 3)
			return
		}
		if a.homeFacet == "music-chip" && !a.settings.HideHomeShortcuts {
			a.homeRecentTracks(c)
		}
		for i := range sections {
			if !slices.Contains(a.settings.HiddenHomeShelves, sectionKey(&sections[i])) {
				a.shelf(c.Key(sectionKey(&sections[i])), &sections[i])
			}
		}
	})
}

func homeRecentSongs(played []spotify.Track) []spotify.Track {
	var tracks []spotify.Track
	for _, tr := range played {
		if !tr.Episode {
			tracks = append(tracks, tr)
		}
		if len(tracks) == 4 {
			break
		}
	}
	return tracks
}

func (a *app) homeRecentTracks(c *ui.Context) {
	tracks := homeRecentSongs(a.played)
	if len(tracks) == 0 {
		return
	}
	p := a.pal
	w, _ := c.Size()
	albumWidth := max(float32(100), min(float32(180), (w-a.sidebarSize()-a.materialCompanion.width)*0.23))
	countWidth, countGap := float32(104), float32(22)
	group := ui.Column(c.Key("home-recent-tracks")).Gap(3).Margin(18, 0, 12, 0)
	group.Children(func() {
		ui.Text(c, l10n.T("Recently played")).Role(ui.RoleHeading).Level(2).FontSize(19).FontWeight(700).Margin(0, 0, 6, 0)
		for i := range tracks {
			tr := &tracks[i]
			const rowHeight, coverSize, titleSize = 43, 30, 13
			row := ui.Row(c.Key(tr.ID)).Height(rowHeight).PaddingX(8).Gap(8).Radius(7).
				AlignItems(ui.Center)
			if row.Hovered() {
				a.glassHighlight(row, p.hover)
			}
			row.Children(func() {
				song := ui.ButtonBase(c.Key("song")).Grow(1).MinWidth(0).Gap(8).Height(rowHeight).
					AlignItems(ui.Center).FocusRing(false).Label(tr.Name)
				var collectionCover ui.Element
				song.Children(func() {
					ui.Box(c).Size(coverSize, coverSize).Shrink(0).Children(func() {
						collectionCover = a.cover(c, tr.Album.PicURL, 80, coverSize, 4)
					})
					ui.Column(c).Grow(1).MinWidth(0).Children(func() {
						metadataText(c, tr.Name).FontSize(titleSize).SingleLine()
						metadataText(c, tr.ArtistNames()).FontSize(11).TextColor(p.muted).SingleLine()
					})
				})
				if song.Clicked() && tr.Playable() {
					a.playQueue(tracks, i)
				}
				album, count := a.trackRowMetadata(tr)
				ui.Row(c).Width(albumWidth).Shrink(0).MinWidth(0).Children(func() {
					if album.Name == "" {
						return
					}
					if album.ID == "" {
						ui.Text(c, album.Name).FontSize(12).TextColor(p.muted).SingleLine().Tooltip(album.Name)
						return
					}
					clicked := link(c.Key("album"), album.Name, 12, p.muted, p.text).Tooltip(album.Name).Clicked()
					handled := false
					if album.ID == tr.Album.ID && collectionCover.Valid() && (clicked || a.collectionMotion != nil) {
						pl := &spotify.Playlist{ID: album.ID, Name: album.Name, CoverURL: tr.Album.PicURL}
						handled = a.collectionOpenFromArtwork(c, pl, collectionCover, 4, clicked, nil, false, false)
					}
					if clicked && !handled {
						a.goTo(route{page: pagePlaylist, playlist: album.ID})
					}
				})
				ui.Text(c, count).Width(countWidth).Direction(ui.LeftToRight).TextAlign(ui.End).
					FontFeatures("tnum").MarginStart(countGap).FontSize(12).TextColor(p.muted).SingleLine().Shrink(0)
			})
		}
	})
}

// homeWash colors the top of page, as Spotify's, with the cover pointed at
// in the grid, else the first's: it fades as the page scrolls. It is the
// page's background, under what scrolls, which an element over it would
// tint, and take the pointer from.
func (a *app) homeWash(c *ui.Context, page ui.Element, top float32) {
	if a.homeTint == (ui.Color{}) {
		return
	}
	tint := page.AnimateColor("tint", a.homeTint, ui.Animation{Duration: 600 * time.Millisecond})
	strength := float32(0.2)
	if a.pal.dark {
		strength = 0.42
	}
	strength *= max(0, 1-a.pageScroll.Y/400)
	_, h := c.Size()
	page.LinearGradient(ui.LinearGradient{Angle: 180, Oklab: true, Stops: []ui.GradientStop{
		{Color: tint.Alpha(strength), At: 0},
		{Color: tint.Alpha(0), At: min(1, (top+340)/max(h, 1))},
	}})
}

// homeChips narrow the home page to music or podcasts, as Spotify's: the
// chip chosen again goes back to all of it.
func (a *app) homeChips(c *ui.Context) {
	edit := a.homeFacet == "" && !a.homeLayout.editing && a.playlistFolderAccount() != ""
	if !a.carbonActive() {
		ui.Row(c).Wrap().Gap(8).Margin(0, 0, 22, 0).Children(func() {
			a.homeFacetButtons(c)
			if edit && motionButton(c.Key("edit-home"), l10n.T("Edit Home")).FocusRing(true).Clicked() {
				a.editHomeLayout()
			}
		})
		return
	}
	p := a.pal
	w, _ := c.Size()
	toolbar := ui.Row(c.Key("home-tools")).FillWidth().AlignItems(ui.Center).Gap(12).
		Padding(0, 0, 11, 0).Margin(0, 0, 11, 0).
		BorderWidth(0, 0, 1, 0).BorderColor(p.hairline)
	if w-a.sidebarSize()-2*pagePad < 490 {
		toolbar.Column().AlignItems(ui.Start).Gap(8)
	}
	toolbar.Children(func() {
		ui.Row(c.Key("facets")).Grow(1).MinWidth(0).Wrap().AlignItems(ui.Center).Gap(7).Children(func() {
			a.homeFacetButtons(c)
		})
		if a.homeFacet != "" || a.homeLayout.editing {
			return
		}
		ui.Row(c.Key("layout-and-edit")).Wrap().MinWidth(0).AlignItems(ui.Center).Gap(7).Children(func() {
			a.carbonHomePicker(c.Key("layout"))
			if edit {
				a.carbonHomeEditButton(c.Key("edit"))
			}
		})
	})
}

func (a *app) homeFacetButtons(c *ui.Context) {
	p := a.pal
	for _, f := range homeFacets {
		on := a.homeFacet == f.id
		b := ui.ButtonBase(c.Key(f.label)).Height(32).PaddingX(14).Radius(999).Center().FocusRing(false).Label(l10n.T(f.label))
		bg, fg := p.text.Alpha(0.07), p.text
		switch {
		case on:
			bg, fg = p.text, p.bg
		case b.Pressed():
			bg = p.text.Alpha(0.20)
		case b.Hovered():
			bg = p.text.Alpha(0.13)
		}
		if m := p.identity; m != nil {
			b.Radius(m.chipRadius).FocusRing(true).Border(1, m.outline)
			if on {
				bg, fg = m.selected, m.onSelected
				b.Border(1, m.selected)
			}
		}
		if c.Preferences().ReduceMotion {
			b.Background(bg)
		} else {
			b.Background(b.AnimateColor("bg", bg, ui.Animation{Duration: 140 * time.Millisecond}))
		}
		if p.identity == nil && a.settings.GlassIntensity > 0 {
			material := a.liquidGlass(bg)
			if on {
				material.Tint = bg.Alpha(0.85)
			}
			b.Material(material)
		}
		b.Children(func() {
			ui.Text(c, l10n.T(f.label)).FontSize(13).FontWeight(500).TextColor(fg).SingleLine()
		})
		if b.Clicked() {
			a.chooseFacet(f.id)
		}
	}
}
func (a *app) chooseFacet(id string) {
	if id == a.homeFacet || id == coverWallFacet {
		id = ""
	}
	a.homeFacet = id
	a.pageScroll = ui.ScrollState{}
	if id != "" && a.facets[id] == nil {
		a.loadFacet(id)
	}
}

// loadFacet loads the home with the chip id chosen.
func (a *app) loadFacet(id string) {
	// A stale local Cover Wall route is not a Spotify Home feed facet.
	if id == coverWallFacet {
		return
	}
	fetch(a, "home:"+id, l10n.T("Could not load. Please try again later."), func() (*spotify.Home, error) { return homeFeed(id) }, func(h *spotify.Home) {
		if a.facets == nil {
			a.facets = map[string][]spotify.HomeSection{}
		}
		a.facets[id] = h.Sections
	})
}

// gridItems are what the grid over the sections shows, as Spotify's: what
// the listener played lately, their liked songs and lists, the artists
// they follow, and as long as there is room, the lists of the sections.
func (a *app) gridItems() []spotify.HomeItem {
	var out []spotify.HomeItem
	seen := map[string]bool{}
	add := func(it spotify.HomeItem) bool {
		if id := it.ID(); id != "" && !seen[id] {
			seen[id] = true
			if out == nil {
				out = make([]spotify.HomeItem, 0, shortcutsMax)
			}
			out = append(out, it)
		}
		return len(out) == shortcutsMax
	}
	// Once the visible choices are full, don't scan the rest of the
	// library again on every frame of a Home scroll or animation.
	if item, ok := a.homeResumeItem(); ok {
		add(item)
	}
	for _, played := range [][]spotify.HomeItem{a.playedFrom, a.homeShortcuts} {
		for _, it := range played {
			if add(it) {
				return out
			}
		}
	}
	for _, lists := range [][]spotify.Playlist{a.mine, a.saved} {
		for i := range lists {
			if add(spotify.HomeItem{List: &lists[i]}) {
				return out
			}
		}
	}
	for i := range a.followed {
		if add(spotify.HomeItem{Artist: &a.followed[i]}) {
			return out
		}
	}
	for _, s := range a.homeSections {
		for _, it := range s.Items {
			if it.List != nil && add(it) {
				return out
			}
		}
	}
	return out
}

func (a *app) shortcutGrid(c *ui.Context) {
	a.shortcutGridItems(c, a.gridItems(), a.shortcutColumns(c))
}

func (a *app) shortcutGridItems(c *ui.Context, items []spotify.HomeItem, columns int) {
	resume, _ := a.homeResumeItem()
	a.shortcutGridWithLead(c, items, columns, resume.ID())
}

func (a *app) shortcutGridWithLead(c *ui.Context, items []spotify.HomeItem, columns int, leadID string) {
	if len(items) == 0 {
		return
	}
	var tint ui.Color
	height := a.homeShortcutHeight()
	ui.Grid(c).Columns(columns).Gap(8).Children(func() {
		for i := range items {
			if t, hovered := a.homeShortcutTile(c.Key(items[i].ID()), &items[i], height, items[i].ID() == leadID); hovered || i == 0 && tint == (ui.Color{}) {
				tint = cmp.Or(t, tint)
			}
		}
	})
	if tint != (ui.Color{}) {
		a.homeTint = tint
	}
	a.shortcutResizer(c, (len(items)+columns-1)/columns)
}

const defaultHomeShortcutHeight = 56

func (a *app) homeShortcutHeight() float32 {
	height := a.settings.HomeShortcutHeight
	if height == 0 {
		return defaultHomeShortcutHeight
	}
	return min(112, max(44, height))
}

func (a *app) shortcutResizer(c *ui.Context, rows int) {
	ui.Row(c.Key("shortcut-resize-row")).Justify(ui.Center).Children(func() {
		label := l10n.T("Drag to resize Home shortcuts")
		grip := ui.Box(c.Key("shortcut-resizer")).Size(72, 18).Center().
			Cursor(ui.CursorResizeNS).Label(label).Tooltip(label)
		color := a.pal.muted.Alpha(0.35)
		if grip.Hovered() || a.shortcutSizing {
			color = a.pal.accent.Alpha(0.8)
		}
		grip.Children(func() { ui.Box(c).Size(32, 3).Radius(2).Background(color) })
		if _, dy, dragged := grip.Dragged(); dragged {
			if dy != 0 {
				a.settings.HomeShortcutHeight = min(112, max(44, a.homeShortcutHeight()+dy/float32(rows)))
				a.redraw()
			}
			a.shortcutSizing = true
		} else if a.shortcutSizing {
			a.shortcutSizing = false
			a.settings.save()
		}
	})
}

// shortcutColumns is how many columns the grid has: four where they fit.
func (a *app) shortcutColumns(c *ui.Context) int {
	w, _ := c.Size()
	if w-a.sidebarSize()-a.materialCompanion.width-2*pagePad >= 4*190 {
		return 4
	}
	return 2
}

// shortcutTile is a cover and a name, in a row of the grid: it returns the
// cover's color, once loaded, and whether the pointer is on it.
func (a *app) shortcutTile(c *ui.Context, it *spotify.HomeItem, height float32) (ui.Color, bool) {
	return a.homeShortcutTile(c, it, height, false)
}

func (a *app) homeShortcutTile(c *ui.Context, it *spotify.HomeItem, height float32, resume bool) (ui.Color, bool) {
	return a.homeShortcutTileSpan(c, it, height, resume, 1)
}

func (a *app) homeShortcutTileSpan(c *ui.Context, it *spotify.HomeItem, height float32, resume bool, span int) (ui.Color, bool) {
	name := itemName(it)
	playing := a.homeCollectionPlaying(it)
	jumpBack := resume && !playing
	label := name
	if jumpBack {
		label = l10n.T("Jump back in") + " · " + name
	}
	p := a.pal
	radius := float32(6)
	if p.identity != nil {
		radius = p.identity.artRadius
	}
	b := ui.ButtonBase(c).Height(height).Radius(radius).Gap(12).PaddingEnd(10).AlignItems(ui.Center).FocusRing(false).Label(label)
	if span > 1 {
		b.ColumnSpan(span)
	}
	cover := height
	material := a.materialTheme() && p.identity != nil
	if material {
		b.Radius(p.identity.cardRadius).PaddingStart(6).Gap(9)
		cover, radius = max(30, height-12), p.identity.artRadius
	}
	if a.chromeActive() {
		chromeTrim(b, radius, c.Preferences().HighContrast)
	}
	hovered := b.Hovered()
	var tint ui.Color
	clicked, handled := b.Clicked(), false
	b.Children(func() {
		art := ui.Box(c).Size(cover, cover).Shrink(0).Radius(radius)
		if !material {
			art.Shadow(0, 4, 12, -4, a.pal.cardShade)
		}
		motion, used := a.collectionArtworkSource(c, it.List, art, radius, clicked, true)
		handled = used
		art.Children(func() {
			tint = a.itemArtWithDemand(c, it, 120, radius, true, motion)
		})
		if jumpBack {
			ui.Column(c.Key("resume-label")).Grow(1).Shrink(1).MinWidth(0).Gap(1).Children(func() {
				a.shortcutTitleLines(c, name, height, tint, hovered, false, 1)
				ui.Text(c, l10n.T("Jump back in")).FontSize(11).FontWeight(600).TextColor(a.pal.muted).SingleLine().MinWidth(0)
			})
		} else {
			a.shortcutTitle(c, name, height, tint, hovered, playing)
		}
		if !playing && hovered && !jumpBack {
			a.greenPlay(c, ui.ButtonBase(c.Key("play")).Shrink(0), it, 32, true)
		}
	})
	bg := p.text.Alpha(0.06)
	fill := p.sidebar.Alpha(0.32)
	if hovered {
		bg = p.text.Alpha(0.12)
		fill = p.press.Alpha(0.48)
	}
	anim := ui.Animation{Duration: 180 * time.Millisecond}
	if m := p.identity; m != nil {
		b.FocusRing(true)
		bg = m.raised
		if material && (playing || jumpBack) {
			bg = m.selected
		}
		if hovered {
			bg = bg.Mix(p.text, .08)
		}
	}
	b.Background(b.AnimateColor("bg", bg, anim))
	if p.identity == nil && a.settings.GlassIntensity > 0 {
		if tint != (ui.Color{}) && !c.Preferences().HighContrast {
			fill = fill.Mix(tint.Alpha(0.61), 0.48)
		}
		a.glassHighlight(b.Radius(8), b.AnimateColor("art-glass", fill, anim))
	}
	if clicked && !handled {
		a.openItem(it)
	}
	return tint, hovered
}

func (a *app) homeCollectionPlaying(it *spotify.HomeItem) bool {
	return it.List != nil && collectionURI(it.ID()) != "" && a.pl.Current() != nil && a.pl.Playing() && a.activeCollectionURI() == it.ID()
}

func (a *app) homePlayingBars(c *ui.Context) {
	color := a.pal.accent
	badge := ui.Box(c.Key("home-playing")).Size(27, 21).Shrink(0).Label(l10n.T("Now Playing")).PassThrough()
	skin := hasIdentityIcon(c, iconIDPlayingIndicator)
	// Icon packs provide a still glyph. Do not substitute that glyph for
	// an active graph: motion is a playback status, not a navigation icon.
	// Keep the authored static mark for reduced motion / Edit Home.
	if skin && (c.Preferences().ReduceMotion || a.homeLayout.preview) {
		badge.Center().Children(func() { identityIconAt(c, iconPlayingIndicator, 16).TextColor(color).PassThrough().AccessHidden(true) })
		return
	}
	preview := a.homeLayout.preview
	badge.Draw(func(p *ui.Painter, r ui.Rect) {
		paintCollectionPlayingBars(p, r, color, !preview, !skin)
	})
}

// Shared continuous four-bar status for collection indicators. It keeps
// the small graph centered and uses no raster rebuild, blur layer or
// audio analysis. The theme accent remains the same in every icon pack.
func paintCollectionPlayingBars(p *ui.Painter, r ui.Rect, color ui.Color, active, glow bool) {
	prefs := p.Preferences()
	moving := active && !prefs.ReduceMotion
	h := trackPlayingBarHeights(p.Now(), moving)
	width := min(float32(16), r.W)
	barWidth := width * 0.16
	gap := (width - 4*barWidth) / 3
	height := min(float32(14), r.H)
	x := r.X + (r.W-width)/2
	baseline := r.Y + (r.H+height)/2
	for i, v := range h {
		bh := height * v / 14
		bar := ui.Rect{X: x + float32(i)*(barWidth+gap), Y: baseline - bh, W: barWidth, H: bh}
		if glow && !prefs.HighContrast {
			p.Fill(ui.Rect{X: bar.X - 2.4, Y: bar.Y - 2.4, W: bar.W + 4.8, H: bar.H + 4.8}, color.Alpha(.075), 3)
			p.Fill(ui.Rect{X: bar.X - 1.2, Y: bar.Y - 1.2, W: bar.W + 2.4, H: bar.H + 2.4}, color.Alpha(.14), 2)
		}
		p.Fill(bar, color, min(float32(1), barWidth*.5))
	}
	if moving {
		p.AnimationFrameRate(activePaintFPS)
	}
}

func (a *app) shortcutTitle(c *ui.Context, name string, height float32, tint ui.Color, hovered, playing bool) {
	a.shortcutTitleLines(c, name, height, tint, hovered, playing, 2)
}

func (a *app) shortcutTitleLines(c *ui.Context, name string, height float32, tint ui.Color, hovered, playing bool, maxLines int) {
	title, flag := shortcutFlag(name)
	p := a.pal
	tint = cmp.Or(tint, p.accent)
	tall := height >= 80
	size, weight, tintAmount := float32(15), 600, float32(0.14)
	row := ui.Row(c.Key("shortcut-title")).MinWidth(0).Grow(1).Shrink(1).AlignItems(ui.Center).Gap(8)
	if tall {
		size, weight, tintAmount = min(25, 20+(height-80)*0.16), 650, 0.28
	}
	if !p.dark {
		tintAmount *= 0.65
	}
	if c.Preferences().HighContrast {
		tintAmount = 0
	}
	row.Children(func() {
		text := ui.Text(c.Key("label"), title).FontSize(size).FontWeight(weight).MaxLines(maxLines).LineHeight(1.18).
			TextColor(p.text.Mix(tint, tintAmount)).Direction(lyricDirection(title)).Shrink(1).MinWidth(0)
		if !c.Preferences().HighContrast {
			glow := text.AnimateTo("hover-glow", b2f(hovered), ui.Animation{Duration: 150 * time.Millisecond})
			text.TextShadow(0, 0, 8, tint.Alpha(0.20+0.16*glow))
		}
		if flag != "" && a.art != nil {
			url := "https://flagcdn.com/w40/" + flag + ".png"
			art := a.art.art[url]
			if !a.homeLayout.preview {
				art = a.art.get(url, false)
			}
			if flagImage := bitmap(art); flagImage != nil {
				ui.Image(c, flagImage).Size(size*1.25, size*0.82).Fit(ui.Contain).Radius(2).Shrink(0)
			}
		}
		if playing {
			ui.Box(c).Grow(1).MinWidth(0)
			a.homePlayingBars(c)
		}
	})
}

// shortcutFlag separates a trailing regional-indicator pair from its title.
// Windows commonly shapes the pair as letters, so the tile can draw the flag.
func shortcutFlag(name string) (title, country string) {
	runes := []rune(strings.TrimRightFunc(name, unicode.IsSpace))
	if len(runes) < 2 {
		return name, ""
	}
	a, b := runes[len(runes)-2], runes[len(runes)-1]
	const first, last = '🇦', '🇿'
	if a < first || a > last || b < first || b > last {
		return name, ""
	}
	return strings.TrimSpace(string(runes[:len(runes)-2])), string([]rune{'a' + a - first, 'a' + b - first})
}

// homeShelfRange returns the logical, direction-independent window of cards
// to build. Keep two extra cards on either side for fling and keyboard focus.
func homeShelfRange(n int, scrollX, viewport, cardWidth float32) (int, int) {
	if n <= 0 || viewport <= 0 || cardWidth <= 0 {
		return 0, n
	}
	const overscan = 2
	start := max(0, min(n-1, int(max(0, scrollX)/cardWidth))-overscan)
	end := min(n, int(math.Ceil(float64((max(0, scrollX)+viewport)/cardWidth)))+overscan)
	return start, max(start+1, end)
}

// ScrollState.X measures distance from the start, not physical left.
// Match the visible chevrons and accessible labels to the layout direction.
func homeShelfArrowDirections(dir ui.Direction) (back, forward *ui.SVG, backLabel, forwardLabel string) {
	if dir == ui.RightToLeft {
		return iconForward, iconBack, ": scroll right", ": scroll left"
	}
	return iconBack, iconForward, ": scroll left", ": scroll right"
}

// shelf shows a section's cards in an independently scrolling row.
func (a *app) shelf(c *ui.Context, s *spotify.HomeSection) { a.homeShelfWithLayout(c, s, "") }

func (a *app) homeShelfWithLayout(c *ui.Context, s *spotify.HomeSection, homeID string) {
	cols := a.columns(c, homeCardMin)
	width, _ := c.Size()
	viewport := width - a.sidebarSize() - a.materialCompanion.width - 2*pagePad + 24
	cardWidth := max(float32(homeCardMin), viewport/float32(cols))
	key := a.homeFacet + ":" + sectionKey(s)
	if a.homeShelves == nil {
		a.homeShelves = map[string]*ui.ScrollState{}
	}
	state := a.homeShelves[key]
	if state == nil {
		state = &ui.ScrollState{}
		a.homeShelves[key] = state
	}
	items := s.Items
	if all := a.sectionAll[sectionKey(s)]; len(all) > len(items) {
		items = all
	}
	ui.Row(c).AlignItems(ui.Center).Gap(10).Margin(26, 0, 6, 0).PopoverMenu(func(m *ui.Menu) {
		if a.homeFacet == "" && a.playlistFolderAccount() != "" {
			v := a.homeLayoutState()
			if m.Item(l10n.T("Hide from Home")).Icon(a.menuIcon(iconHome)).Disabled(homeID == "" || v.loadFailed).Chosen() {
				next := v.saved.clone()
				if next.setShown(homeID, false) {
					a.applyHomeLayout(v, next)
				}
			}
		} else if m.Item(l10n.T("Hide from Home")).Icon(a.menuIcon(iconHome)).Chosen() && !slices.Contains(a.settings.HiddenHomeShelves, sectionKey(s)) {
			a.settings.HiddenHomeShelves = append(a.settings.HiddenHomeShelves, sectionKey(s))
			a.changed()
		}
	}, a.frostedContextMenu()).Children(func() {
		title := l10n.T(s.Title)
		a.homeShelfTitle(c, title)
		if len(items) > cols || max(s.Total, len(items)) > cols {
			ui.Row(c.Key("shelf-actions")).AlignItems(ui.Center).Gap(10).Shrink(0).Children(func() {
				if len(items) > cols {
					back, forward, backLabel, forwardLabel := homeShelfArrowDirections(c.Direction())
					step := cardWidth * float32(max(1, cols-1))
					ui.Row(c.Key("shelf-arrows")).AlignItems(ui.Center).Gap(3).Children(func() {
						if iconButton(c.Key("previous"), back, 16, a.pal.muted, title+l10n.T(backLabel)).Disabled(state.X <= 0).Clicked() {
							state.ScrollTo(max(0, state.X-step), 0, ui.Smooth)
						}
						if iconButton(c.Key("next"), forward, 16, a.pal.muted, title+l10n.T(forwardLabel)).Disabled(state.X >= state.MaxX && state.MaxX > 0).Clicked() {
							state.ScrollTo(min(state.MaxX, state.X+step), 0, ui.Smooth)
						}
					})
				}
				if max(s.Total, len(items)) > cols && link(c.Key("all"), l10n.T("Show all"), 13, a.pal.muted, a.pal.text).Clicked() {
					a.goTo(route{page: pageSection, section: sectionKey(s)})
				}
			})
		}
	})
	row := ui.ScrollHorizontal(c.Key("shelf:"+key)).TrackScroll(state).
		Height(cardWidth+80).Margin(0, -12, 0, -12).AlignItems(ui.Start)
	// Keep every shelf's geometry, actions and keyboard targets. Only
	// ask for thumbnail work around the visible part of the outer page,
	// so earlier offscreen shelves can't monopolize the common loaders.
	bounds := row.Bounds()
	_, height := c.Size()
	const artOverscan = 72
	wantArt := bounds.H > 0 && bounds.Y < height+artOverscan && bounds.Y+bounds.H > -artOverscan
	if bounds.H <= 0 && height > 0 {
		// TrackScroll reports the real scrolled bounds after layout.
		c.AnimationFrame()
	}
	row.Children(func() {
		start, end := homeShelfRange(len(items), state.X, viewport, cardWidth)
		if start > 0 {
			ui.Box(c.Key("shelf-before")).Width(float32(start) * cardWidth).Height(1).Shrink(0).PassThrough()
		}
		for i := start; i < end; i++ {
			ui.Column(c.Key(items[i].ID())).Width(cardWidth).Shrink(0).Children(func() {
				a.homeCardWithArt(c.Key("card"), &items[i], wantArt, bounds)
			})
		}
		if end < len(items) {
			ui.Box(c.Key("shelf-after")).Width(float32(len(items)-end) * cardWidth).Height(1).Shrink(0).PassThrough()
		}
	})
}

// withPlayedFrom returns sections with what Vinyl played from first in
// the recently played, as Spotify hears nothing of it: in Spotify's, or in
// one of its own first if Spotify's home has none.
func (a *app) withPlayedFrom(sections []spotify.HomeSection) []spotify.HomeSection {
	if len(a.playedFrom) == 0 {
		return sections
	}
	out := slices.Clone(sections)
	for i := range out {
		if s := &out[i]; s.Recent {
			s.Items = firstThen(a.playedFrom, s.Items)
			return out
		}
	}
	return append([]spotify.HomeSection{{Title: l10n.T("Recently played"), Recent: true, Total: len(a.playedFrom), Items: a.playedFrom}}, out...)
}

// firstThen returns front, then those of rest it lacks.
func firstThen(front, rest []spotify.HomeItem) []spotify.HomeItem {
	out := slices.Clone(front)
	for _, it := range rest {
		if !slices.ContainsFunc(out, func(o spotify.HomeItem) bool { return o.ID() == it.ID() }) {
			out = append(out, it)
		}
	}
	return out
}

// sectionKey names s for its page: its URI, or its title if it has none.
func sectionKey(s *spotify.HomeSection) string { return cmp.Or(s.URI, s.Title) }

// findSection returns the section of the home named key, of all of it or
// with a chip chosen.
func (a *app) findSection(key string) *spotify.HomeSection {
	all := [][]spotify.HomeSection{a.withPlayedFrom(a.homeSections)}
	for _, f := range homeFacets {
		all = append(all, a.facets[f.id])
	}
	for _, sections := range all {
		for i := range sections {
			if sectionKey(&sections[i]) == key {
				return &sections[i]
			}
		}
	}
	return nil
}

// loadSection loads all the cards of the section key, if Spotify lists
// them.
func (a *app) loadSection(key string) {
	if !strings.HasPrefix(key, "spotify:section:") || a.sectionAll[key] != nil {
		return
	}
	fetch(a, key, l10n.T("Could not load. Please try again later."), func() ([]spotify.HomeItem, error) { return homeSectionItems(key) }, func(items []spotify.HomeItem) {
		if a.sectionAll == nil {
			a.sectionAll = map[string][]spotify.HomeItem{}
		}
		a.sectionAll[key] = items
	})
}

// sectionPage is all of a section's cards, as its "show all" opens them.
func (a *app) sectionPage(c *ui.Context) {
	s := a.findSection(a.route.section)
	if s == nil {
		a.centered(c, l10n.T("This section is no longer on your home page"), nil)
		return
	}
	items := s.Items
	if all := a.sectionAll[a.route.section]; len(all) > len(items) {
		items = all
		if s.Recent {
			items = firstThen(a.playedFrom, all)
		}
	}
	top, bottom := a.insets(c)
	ui.Scroll(c.Key("section")).TrackScroll(&a.pageScroll).Grow(1).Padding(top+pageGap, pagePad, bottom+48, pagePad).ScrollbarInsets(top, 0, bottom, 0).Children(func() {
		a.startMark(c)
		defer a.endMark(c)
		a.heading(c, l10n.T(s.Title), "")
		ui.Grid(c).Columns(a.columns(c, homeCardMin)).GapY(6).Margin(0, -12, 0, -12).Children(func() {
			for i := range items {
				a.homeCard(c.Key(items[i].ID()), &items[i])
			}
		})
	})
}

// homeCard is a card of a section, as Spotify's: a cover, round for an
// artist, its name and a line or two about it; pointed at, its background
// lightens and a green play button rises over the cover.
func (a *app) homeCard(c *ui.Context, it *spotify.HomeItem) {
	a.homeCardWithArt(c, it, true)
}

func (a *app) homeCardWithArt(c *ui.Context, it *spotify.HomeItem, wantArt bool, clip ...ui.Rect) {
	p := a.pal
	name := a.appearanceTitle(it.ID(), itemName(it))
	// Justify(Start) resets ButtonBase's centering, which in a grid pushes
	// the cover down beside a taller card.
	card := ui.ButtonBase(c).Column().Gap(4).Padding(12).Radius(8).AlignItems(ui.Stretch).Justify(ui.Start).FocusRing(false).Label(name)
	if p.identity != nil {
		card.Radius(p.identity.cardRadius).Margin(0, 3).FocusRing(true)
	}
	hovered := card.Hovered()
	bg := p.text.Alpha(0)
	if hovered {
		bg = p.text.Alpha(0.06)
	}
	if m := p.identity; m != nil {
		bg = m.raised
		if hovered {
			bg = m.raised.Mix(p.text, .08)
		}
	}
	pixel := a.pixelThemeActive()
	if a.chromeActive() {
		card.Background(bg)
		chromeTrim(card, p.identity.cardRadius, c.Preferences().HighContrast)
	} else if pixel {
		a.pixelFrame(c, card, bg, false)
	} else {
		a.glassHighlight(card, card.AnimateColor("bg", bg, ui.Animation{Duration: 160 * time.Millisecond}))
	}
	clicked, handled := card.Clicked(), false
	card.Children(func() {
		radius := float32(6)
		if p.identity != nil {
			radius = p.identity.artRadius
		}
		if it.Artist != nil && !pixel {
			radius = 999
		}
		artBay := ui.Box(c).AspectRatio(1).Radius(radius).Margin(0, 0, 6, 0)
		if pixel {
			artBay.Background(p.identity.nowPlaying).Border(1, p.hairline)
		} else {
			artBay.Shadow(0, 8, 22, -8, p.cardShade)
		}
		motion, used := a.collectionArtworkSource(c, it.List, artBay, radius, clicked, wantArt, clip...)
		handled = used
		artBay.Children(func() {
			a.itemArtWithDemand(c, it, 400, radius, wantArt, motion)
			a.greenPlay(c, ui.ButtonBase(c.Key("play")).Absolute().Bottom(8).Right(8), it, 46, hovered)
		})
		information := func() {
			a.homeCardTitle(c, it, name)
			if note := a.itemNote(it, c.Now()); note != "" {
				ui.Text(c, note).FontSize(13).TextColor(p.muted).MaxLines(2).LineHeight(1.35)
			}
		}
		if pixel {
			lcd := ui.Column(c.Key("pixel-card-information")).FillWidth().Gap(3).Padding(5, 6).MinWidth(0)
			a.pixelFrame(c, lcd, p.identity.nowPlaying, false).Children(information)
		} else {
			information()
		}
	})
	if clicked && !handled {
		a.openItem(it)
	}
}

func (a *app) homeCardTitle(c *ui.Context, it *spotify.HomeItem, name string) {
	ui.Row(c.Key("home-card-title")).FillWidth().MinWidth(0).Gap(8).AlignItems(ui.Center).Children(func() {
		ui.Text(c, name).FontSize(14).FontWeight(600).SingleLine().MinWidth(0).Shrink(1)
		if a.homeCollectionPlaying(it) {
			ui.Box(c).Grow(1).MinWidth(0)
			a.homePlayingBars(c)
		}
	})
}

// itemArt fills its parent with the cover of it, and returns the cover's
// color once it has loaded.
func (a *app) itemArt(c *ui.Context, it *spotify.HomeItem, px int, radius float32) ui.Color {
	return a.itemArtWithDemand(c, it, px, radius, true)
}

func (a *app) itemArtWithDemand(c *ui.Context, it *spotify.HomeItem, px int, radius float32, wantArt bool, motion ...*collectionArtworkMotion) ui.Color {
	if it.List != nil && it.List.Liked() {
		cover := likedArt(c, radius, float32(px)/6)
		if len(motion) != 0 && motion[0] != nil {
			motion[0].sourceIcon = float32(px) / 6
			cover.Opacity(0)
		}
		return ui.Hex("#5038a0")
	}
	url := a.appearanceArt(it.ID(), itemCover(it))
	if art := a.coverFillWithDemand(c, url, px, radius, wantArt, motion...); art != nil && !art.failed {
		return art.tint
	}
	return ui.Color{}
}

// likedArt is the cover of the liked songs, as Spotify's: a heart on violet
// fading to mint, the heart icon DIPs across.
func likedCoverGradient() ui.LinearGradient {
	return ui.LinearGradient{Angle: 135, Stops: []ui.GradientStop{
		{Color: ui.Hex("#450af5"), At: 0},
		{Color: ui.Hex("#c4efd9"), At: 1},
	}}
}

func likedArt(c *ui.Context, radius, icon float32) ui.Element {
	return ui.Box(c).Absolute().Top(0).Left(0).Right(0).Bottom(0).Radius(radius).Center().TextColor(ui.RGB(255, 255, 255)).
		LinearGradient(likedCoverGradient()).
		Children(func() { identityIconAt(c, iconHeartFill, icon) })
}

// greenPlay makes b Spotify's play button, which plays it: it rises into
// view as shown turns true.
func (a *app) greenPlay(c *ui.Context, b ui.Element, it *spotify.HomeItem, size float32, shown bool) {
	b.Size(size, size).Radius(999).Center().FocusRing(false).Label(l10n.T("Play")).TextColor(ui.RGB(0, 0, 0)).
		Shadow(0, 8, 16, -6, ui.RGBA(0, 0, 0, 0.35))
	fill := spotifyGreen
	pose := ui.Pose{Fade: 1, Scale: 1, Y: 8}
	if shown || b.Hovered() {
		pose = ui.Pose{Scale: 1}
		if b.Hovered() {
			fill, pose.Scale = spotifyGreenHover, 1.05
		}
	}
	if a.pixelThemeActive() {
		fill = a.pal.identity.selected
		if b.Pressed() || b.Hovered() {
			fill = fill.Mix(a.pal.text, .25)
		}
		b.Radius(1).TextColor(a.pal.identity.onSelected)
	}
	b.Background(fill)
	b.AnimatePose(pose, ui.Snappy)
	b.Children(func() { identityIcon(c, iconPlay).Size(size*0.38, size*0.38).Margin(0, 0, 0, size*0.04) })
	if b.Clicked() {
		a.playItem(it)
	}
}

func itemName(it *spotify.HomeItem) string {
	switch {
	case it.List != nil:
		return it.List.DisplayName()
	case it.Artist != nil:
		return it.Artist.Name
	case it.Episode != nil:
		return it.Episode.Name
	}
	return ""
}

func itemCover(it *spotify.HomeItem) string {
	switch {
	case it.List != nil:
		return it.List.Cover()
	case it.Artist != nil:
		return it.Artist.Avatar
	case it.Episode != nil:
		return it.Episode.Album.PicURL
	}
	return ""
}

// itemNote is the line under a card's name, as Spotify's: who made a list,
// or what it is about, and when an episode came out, and how long it is.
func (a *app) itemNote(it *spotify.HomeItem, now time.Time) string {
	switch {
	case it.Artist != nil:
		return l10n.T("Artist")
	case it.Episode != nil:
		var parts []string
		if day, err := time.ParseInLocation(time.DateOnly, cmp.Or(it.Released, it.Episode.Released), time.Local); err == nil {
			switch {
			case inCurrentWeek(day, now):
				parts = append(parts, weekday(day))
			case day.Year() == now.Year():
				parts = append(parts, shortDate(day, false))
			default:
				parts = append(parts, shortDate(day, true))
			}
		}
		if m := (it.Episode.Duration + 30000) / 60000; m >= 60 {
			parts = append(parts, fmt.Sprintf(l10n.T("%d hr %d min"), m/60, m%60))
		} else if m > 0 {
			parts = append(parts, fmt.Sprintf(l10n.T("%d min"), m))
		}
		return strings.Join(parts, " · ")
	case it.List != nil:
		pl := it.List
		switch {
		case pl.Liked():
			return l10n.T("Playlist")
		case strings.HasPrefix(pl.ID, "spotify:playlist:") && strings.TrimSpace(pl.Description) != "":
			return strings.TrimSpace(pl.Description)
		}
		return cmp.Or(pl.DisplayNote(), pl.Creator.Nickname)
	}
	return ""
}

// openItem opens the page of what it stands for: an episode, its podcast's.
func (a *app) openItem(it *spotify.HomeItem) {
	switch {
	case it.List != nil:
		a.goTo(route{page: pagePlaylist, playlist: it.List.ID})
	case it.Artist != nil:
		a.openArtist(it.Artist.ID)
	case it.Episode != nil && it.Episode.Album.ID != "":
		a.goTo(route{page: pagePlaylist, playlist: it.Episode.Album.ID})
	}
}

// playItem plays what it stands for: an artist, their popular songs.
func (a *app) playItem(it *spotify.HomeItem) {
	switch {
	case it.List != nil:
		a.loadPlaylist(it.List.ID, true)
	case it.Artist != nil:
		a.playArtist(artistURI(it.Artist.ID))
	case it.Episode != nil:
		ep := it.Episode
		show := spotify.Playlist{ID: ep.Album.ID, Name: ep.Album.Name, CoverURL: ep.Album.PicURL}
		if len(ep.Artists) > 0 {
			show.Creator.Nickname = ep.Artists[0].Name
		}
		a.playFrom(spotify.HomeItem{List: &show}, []spotify.Track{*ep}, 0)
	}
}

// playArtist plays the popular songs of the artist uri, loading their page
// first if it has not.
func (a *app) playArtist(uri string) {
	if pg := a.artists[uri]; pg != nil {
		a.playFrom(spotify.HomeItem{Artist: &pg.ArtistCard}, pg.TopTracks, a.playStart(pg.TopTracks))
		return
	}
	go func() {
		pg, err := spotify.ArtistDetail(uri)
		a.post(func() {
			if err != nil {
				a.toast = l10n.T("Could not load the artist")
				return
			}
			a.artists[uri] = pg
			a.playFrom(spotify.HomeItem{Artist: &pg.ArtistCard}, pg.TopTracks, a.playStart(pg.TopTracks))
		})
	}()
}

// homeSkeleton stands in for the grid and the sections as they load.
func (a *app) homeSkeleton(c *ui.Context, s shimmer) {
	ui.Grid(c.Key("grid")).Columns(a.shortcutColumns(c)).Gap(8).Margin(0, 0, 8, 0).Children(func() {
		for i := range shortcutsMax {
			ui.Row(c.Key(i)).Height(56).Radius(6).Gap(12).AlignItems(ui.Center).Background(a.pal.text.Alpha(0.04)).Children(func() {
				s.bone(c, 6).Size(56, 56)
				s.text(c, 14, 1.3).WidthPercent(boneWidth(i) / 2)
			})
		}
	})
	a.shelvesSkeleton(c, s, 2)
}

// shelvesSkeleton stands in for n sections.
func (a *app) shelvesSkeleton(c *ui.Context, s shimmer, n int) {
	cols := a.columns(c, homeCardMin)
	for k := range n {
		ui.Column(c.Key(k)).Children(func() {
			s.text(c, 22, 1.3).WidthPercent(24).Margin(26, 0, 12, 0)
			ui.Grid(c).Columns(cols).Margin(0, -12, 0, -12).Children(func() {
				for i := range cols {
					ui.Column(c.Key(i)).Padding(12).Gap(8).Children(func() {
						s.bone(c, 6).AspectRatio(1)
						s.text(c, 14, 1.3).WidthPercent(70)
						s.text(c, 13, 1.35).WidthPercent(boneWidth(k*cols + i))
					})
				}
			})
		})
	}
}
