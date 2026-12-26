package app

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

const pagePad = 40

// columns returns how many cards of at least min DIPs fit across the page.
func (a *app) columns(c *ui.Context, min float32) int {
	w, _ := c.Size()
	inner := w - a.sidebarSize() - a.materialCompanion.width - 2*pagePad
	return max(2, int((inner+20)/(min+20)))
}

func (a *app) heading(c *ui.Context, title, sub string) {
	if a.y2kActive() {
		ui.Column(c.Key("workstation-heading")).FillWidth().Gap(6).Margin(0, 0, 14, 0).Children(func() {
			a.y2kTitleBar(c.Key("window-title"), title, y2kPink, iconBrowse, nil)
			if sub != "" {
				ui.Text(c, sub).FontSize(12).TextColor(a.pal.muted)
			}
		})
		return
	}
	ui.Column(c).Gap(4).Margin(0, 0, 18, 0).Children(func() {
		if sub != "" {
			ui.Text(c, sub).FontSize(12).FontWeight(600).TextColor(a.pal.muted).LetterSpacing(0.4)
		}
		head := a.pal.identityHeading(c, ui.Text(c, title).LetterSpacing(-0.6), 30, 700)
		if a.carbonActive() {
			carbonDisplay(c, head.Role(ui.RoleHeading).Level(1), title, 34)
		}
	})
}

func (a *app) section(c *ui.Context, title string) {
	head := a.pal.identityHeading(c, ui.Text(c, title).LetterSpacing(-0.3), 19, 700).Margin(34, 0, 14, 0)
	if a.carbonActive() {
		carbonDisplay(c, head.Role(ui.RoleHeading).Level(2), title, 22)
	}
}

func weekday(t time.Time) string {
	return [...]string{l10n.T("Sunday"), l10n.T("Monday"), l10n.T("Tuesday"), l10n.T("Wednesday"), l10n.T("Thursday"), l10n.T("Friday"), l10n.T("Saturday")}[t.Weekday()]
}

// inCurrentWeek reports whether day falls between the Monday of now's calendar
// week and today.
func inCurrentWeek(day, now time.Time) bool {
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.Local)
	monday := today.AddDate(0, 0, -(int(today.Weekday())+6)%7)
	return !day.Before(monday) && !day.After(today)
}

// episodeDate is a release date, as 2006-01-02, as an episode's row shows it:
// its weekday within this week, mm-dd within this year, yyyy-mm-dd before.
func episodeDate(released string, now time.Time) string {
	day, err := time.ParseInLocation(time.DateOnly, released, time.Local)
	if err != nil {
		return ""
	}
	if inCurrentWeek(day, now) {
		return weekday(day)
	}
	if day.Year() == now.Year() {
		return day.Format("01-02")
	}
	return day.Format(time.DateOnly)
}

func (a *app) chartsPage(c *ui.Context) {
	loading := len(a.charts) == 0
	if loading && !a.homeLoading {
		a.centered(c, a.homeErr, a.loadHome)
		return
	}
	top, bottom := a.insets(c)
	ui.Scroll(c.Key("charts")).TrackScroll(&a.pageScroll).Grow(1).Padding(top+pageGap, pagePad, bottom+48, pagePad).ScrollbarInsets(top, 0, bottom, 0).Children(func() {
		a.startMark(c)
		defer a.endMark(c)
		a.heading(c, l10n.T("Charts"), l10n.T("Spotify official charts"))
		if loading {
			s := a.pageShimmer(c)
			a.chartCardsSkeleton(c, s)
			a.section(c, l10n.T("All charts"))
			a.playlistCardsSkeleton(c, s, a.columns(c, 150)*2, 150, true)
			return
		}
		official := a.charts[:min(4, len(a.charts))]
		cols := min(4, max(2, a.columns(c, 260)))
		ui.Grid(c).Columns(cols).Gap(20).Children(func() {
			for i := range official {
				a.chartCard(c.Key(official[i].ID), &official[i])
			}
		})
		if len(a.charts) > 4 {
			a.section(c, l10n.T("All charts"))
			rest := a.charts[4:]
			ui.Grid(c).Columns(a.columns(c, 150)).GapX(20).GapY(28).Children(func() {
				for i := range rest {
					a.playlistCard(c.Key(rest[i].ID), &rest[i])
				}
			})
		}
	})
}

// playlistCard is a square cover with the playlist's name below: it lifts
// under the pointer, where a play button shows on it.
func (a *app) playlistCard(c *ui.Context, pl *spotify.Playlist) {
	a.playlistCardWithMenu(c, pl, nil)
}

func (a *app) playlistCardWithMenu(c *ui.Context, pl *spotify.Playlist, menu func(*ui.Menu)) {
	p := a.pal
	// Justify(Start) resets ButtonBase's centering, which in a grid pushes
	// the cover down beside a taller card.
	card := ui.ButtonBase(c).Column().Gap(10).AlignItems(ui.Stretch).Justify(ui.Start).FocusRing(false).Label(a.appearanceTitle(pl.ID, pl.DisplayName()))
	if menu != nil {
		card.ContextMenu(menu).FocusRing(true)
	}
	inLibrary := a.knownLibraryCollection(pl.ID)
	badgeLabel := ""
	if inLibrary {
		badgeLabel = l10n.T("In your library")
		card.Description(badgeLabel)
	}
	hovered := card.Hovered()
	if a.chromeActive() {
		card.Padding(7).Radius(13).Background(p.identity.raised).FocusRing(true)
		chromeTrim(card, 13, c.Preferences().HighContrast)
	}
	clicked, handled := card.Clicked(), false
	card.Children(func() {
		art := ui.Box(c).AspectRatio(1).Radius(10)
		lift := ui.Pose{}
		if hovered {
			lift = ui.Pose{Y: -3}
			art.Shadow(0, 12, 28, -6, p.cardShade)
		} else {
			art.Shadow(0, 2, 8, -2, p.cardShade)
		}
		art.AnimatePose(lift, ui.Snappy)
		motion, used := a.collectionArtworkSource(c, pl, art, 10, clicked, true)
		handled = used
		art.Children(func() {
			a.listArt(c, pl, 400, 10, motion)
			a.coverPlayButton(c, pl.ID, hovered)
			if inLibrary {
				ui.Box(c.Key("library-checkmark")).Absolute().Top(8).End(8).Size(24, 24).
					Radius(12).Center().Background(ui.RGBA(12, 16, 23, 222)).
					Border(1, ui.RGBA(255, 255, 255, 48)).Tooltip(badgeLabel).Children(func() {
					identityIcon(c, iconCheck).Size(15, 15).TextColor(ui.RGB(255, 255, 255))
				})
			}
		})
		text := ui.Text
		if strings.HasPrefix(pl.ID, "spotify:album:") {
			text = metadataText
		}
		text(c, a.appearanceTitle(pl.ID, pl.DisplayName())).FontSize(13).FontWeight(500).MaxLines(2).LineHeight(1.35)
		if note := cmp.Or(pl.DisplayNote(), pl.Creator.Nickname); note != "" {
			text(c, note).FontSize(12).TextColor(p.muted).SingleLine().Margin(-6, 0, 0, 0)
		}
	})
	if clicked && !handled {
		a.goTo(route{page: pagePlaylist, playlist: pl.ID})
	}
}

// coverFill fills its parent with a cover, its corners rounded by radius.
// The cover rounds itself rather than its parent clipping it: a clip moved
// by a transform, as a card lifting under the pointer, is drawn on the CPU.
func (a *app) coverFill(c *ui.Context, url string, px int, radius float32) *artwork {
	return a.coverFillWithDemand(c, url, px, radius, true)
}

func (a *app) coverFillWithDemand(c *ui.Context, url string, px int, radius float32, wantArt bool, motion ...*collectionArtworkMotion) *artwork {
	var hero *collectionArtworkMotion
	if len(motion) != 0 {
		hero = motion[0]
	}
	box := ui.Box(c).Absolute().Top(0).Left(0).Right(0).Bottom(0).Radius(radius)
	if !wantArt {
		box.Background(a.pal.hover)
		return nil
	}
	deferCover := false
	if size := box.LayoutBounds(); size.W > 0 && size.H > 0 {
		px = artPixels(max(size.W, size.H), c.PixelScale())
	} else if url != "" && !a.homeLayout.preview && !a.materialCompanion.cacheOnly {
		// The first frame supplies layout bounds; defer the fetch so the
		// provisional card size does not start a second image request.
		box.Background(a.pal.hover)
		c.AnimationFrame()
		if hero == nil || hero.started.IsZero() {
			return nil
		}
		deferCover = true
	}
	var art *artwork
	if hero != nil && a.loadingCollectionHeader(&hero.seed) {
		art = hero.art
	} else if deferCover {
		// The hero already has a usable thumbnail from the clicked card.
	} else if a.homeLayout.preview || a.materialCompanion.cacheOnly {
		art = a.homePreviewCover(url, px)
	} else {
		art = a.art.getCover(url, px, false)
	}
	bmp := bitmap(art)
	if bmp == nil && hero != nil && !hero.started.IsZero() && a.route == hero.target {
		bmp = bitmap(hero.art) // the exact selected thumbnail until the larger rendition arrives
	}
	in := artIn(box, bmp)
	if in < 1 {
		box.Background(a.pal.hover)
	}
	if hero != nil && hero.animating(c.Now()) {
		// Both copies belong to the normal page: hide only their image
		// surfaces, including the outgoing page's retained ghost. The
		// independent flight layer paints the one opaque original.
		box.Opacity(0)
	}
	box.Children(func() { artImage(c, bmp, radius, in) })
	return art
}

// listArt fills its parent with pl's cover, the liked songs' drawn as
// everywhere else.
func (a *app) listArt(c *ui.Context, pl *spotify.Playlist, px int, radius float32, motion ...*collectionArtworkMotion) {
	if pl.Liked() {
		cover := likedArt(c, radius, float32(px)/6)
		if len(motion) != 0 && motion[0] != nil {
			m := motion[0]
			if a.route == m.target {
				m.destinationIcon = float32(px) / 6
			} else {
				m.sourceIcon = float32(px) / 6
			}
			if m.animating(c.Now()) {
				cover.Opacity(0)
			}
		}
		return
	}
	a.coverFillWithDemand(c, a.appearanceArt(pl.ID, pl.Cover()), px, radius, true, motion...)
}

// coverPlayButton plays a playlist from its card, without opening it.
func (a *app) coverPlayButton(c *ui.Context, id string, shown bool) {
	b := ui.ButtonBase(c.Key("play")).Absolute().Bottom(10).End(10).Size(38, 38).Radius(999).Center().
		Background(a.pal.accent).TextColor(ui.RGB(255, 255, 255)).Label(l10n.T("Play")).FocusRing(false).
		Shadow(0, 4, 12, 0, ui.RGBA(0, 0, 0, 0.3))
	pose := ui.Pose{Fade: 1, Scale: 0.8, Y: 6}
	if shown || b.Hovered() {
		pose = ui.Pose{Scale: 1}
		if b.Hovered() {
			pose.Scale = 1.08
		}
	}
	b.AnimatePose(pose, ui.Snappy)
	b.Children(func() { identityIcon(c, iconPlay).Size(15, 15).Margin(0, 0, 0, 2) })
	if b.Clicked() {
		a.loadPlaylist(id, true)
	}
}

// chartCard shows a chart with its top three songs beside its cover.
func (a *app) chartCard(c *ui.Context, pl *spotify.Playlist) {
	p := a.pal
	card := ui.ButtonBase(c).Gap(14).Padding(12).Radius(14).AlignItems(ui.Center).FocusRing(false).Label(pl.DisplayName())
	hovered := card.Hovered()
	bg := p.hover
	if hovered {
		bg = p.press
	}
	a.glassHighlight(card, card.AnimateColor("bg", bg, ui.Animation{Duration: 140 * time.Millisecond}))
	clicked, handled := card.Clicked(), false
	card.Children(func() {
		cover := ui.Box(c).Size(84, 84).Radius(9).Shadow(0, 3, 10, -2, p.cardShade)
		handled = a.collectionOpenFromArtwork(c, pl, cover, 9, clicked, nil, false, false)
		cover.Children(func() { a.coverFill(c, pl.Cover(), 200, 9) })
		ui.Column(c).Grow(1).Shrink(1).MinWidth(0).Gap(5).Children(func() {
			ui.Text(c, pl.DisplayName()).FontSize(14).FontWeight(700).SingleLine()
			for i, line := range pl.Preview {
				ui.Row(c).Gap(7).Children(func() {
					ui.Textf(c, "%d", i+1).FontSize(12).FontWeight(700).Width(10).FontFeatures("tnum").TextColor(p.muted)
					ui.RichText(c,
						ui.Span{Text: line.First, Weight: 500},
						ui.Span{Text: "  " + line.Second, Color: p.muted},
					).FontSize(12).SingleLine().Shrink(1).MinWidth(0)
				})
			}
		})
	})
	if clicked && !handled {
		a.open(route{page: pagePlaylist, playlist: pl.ID})
	}
}

func (a *app) playlistPage(c *ui.Context) {
	id := a.route.playlist
	pl := a.playlists[id]
	if pl == nil {
		if !a.loadingPl[id] {
			a.centered(c, a.plErr[id], func() { a.loadPlaylist(id, false) })
			return
		}
		s := a.pageShimmer(c)
		a.trackSkeleton(c, s, false, func(c *ui.Context) {
			if m := a.collectionMotion; m != nil && m.target == a.route {
				a.playlistHeader(c, &m.seed, nil)
			} else {
				a.playlistHeaderSkeleton(c, s)
			}
		})
		return
	}
	// The filter's matches, in the order sorted, as the indexes in the
	// playlist they sit at, so that the rows keep the positions they have
	// there; nil leaves the playlist whole, as when the filter holds
	// nothing and the sort is off.
	var orig []int
	if pl.Liked() && a.likedBrowser.open {
		orig = a.likedBrowser.order(pl, a.plFilter, a.plSort, a.plDesc)
	} else {
		orig = a.sortedOrder(pl.Tracks, filterTracks(pl.Tracks, a.plFilter))
	}
	var footer func(c *ui.Context)
	if orig != nil && len(orig) == 0 {
		footer = func(c *ui.Context) {
			ui.Column(c).Padding(20, 12, 0, 12).Children(func() {
				ui.Text(c, l10n.T("No matching songs")).TextColor(a.pal.muted).FontSize(13)
			})
		}
	}
	// Show each track's artwork on playlist and album pages as well as on
	// search/recent lists. This keeps the main song column visually consistent.
	a.trackRows(c, pl.Tracks, true, func(c *ui.Context) {
		a.playlistHeader(c, pl, orig)
		if pl.Liked() {
			a.likedBrowserPanel(c, pl)
		}
	}, footer, orig)
}

func (a *app) playlistHeader(c *ui.Context, pl *spotify.Playlist, orig []int) {
	if w, _ := c.Size(); a.settings.AppTheme == "studio-paper" && strings.HasPrefix(pl.ID, "spotify:album:") {
		if inner := w - a.sidebarSize() - 2*(pagePad-12); inner >= 470 {
			a.studioPaperRelease(c, pl, orig, inner)
			return
		}
	}
	p := a.pal
	details := func(c *ui.Context) {
		kind, countKey := l10n.T("Playlist"), "songCount"
		switch {
		case strings.HasPrefix(pl.ID, "spotify:album:"):
			kind = l10n.T("Album")
		case strings.HasPrefix(pl.ID, "spotify:show:"):
			kind, countKey = l10n.T("Podcasts"), "episodeCount"
		}
		ui.Text(c, kind).FontSize(12).FontWeight(600).TextColor(p.accent)
		text := ui.Text
		if kind == l10n.T("Album") || a.carbonActive() || a.pixelThemeActive() {
			text = metadataText
		}
		w, _ := c.Size()
		surface := p.bg
		if p.identity != nil {
			surface = p.identity.raised
		}
		titleWidth := min(float32(540), max(64, w-a.sidebarSize()-2*pagePad-270))
		if !a.collectionTitleWordmark(c, pl.ID, a.appearanceTitle(pl.ID, pl.DisplayName()), titleWidth, 55, surface) {
			title := text(c, a.appearanceTitle(pl.ID, pl.DisplayName())).FontSize(30).FontWeight(800).MaxLines(2).LineHeight(1.2)
			if a.carbonActive() {
				title.FontSize(32).FontWeight(760).Role(ui.RoleHeading).Level(1)
				carbonDisplay(c, title, a.appearanceTitle(pl.ID, pl.DisplayName()), 34)
			} else if a.pixelThemeActive() {
				title.FontSize(28).FontWeight(760).Role(ui.RoleHeading).Level(1)
			} else {
				title.LetterSpacing(-0.6)
			}
		}
		ui.Row(c).AlignItems(ui.Center).Children(func() {
			if len(pl.Artists) > 0 {
				a.artistLinks(c.Key("by"), pl.Artists, 13, p.muted, p.text)
				ui.Text(c, " · ").FontSize(13).TextColor(p.muted)
			} else if contributors := playlistContributors(pl); len(contributors) > 0 {
				a.playlistHeaderContributors(c, contributors)
				ui.Text(c, " · ").FontSize(13).TextColor(p.muted).Shrink(0)
			} else if pl.Owner != "" {
				if link(c.Key("owner"), pl.Creator.Nickname, 13, p.muted, p.text).Clicked() {
					a.goTo(route{page: pageUser, user: pl.Owner})
				}
				ui.Text(c, " · ").FontSize(13).TextColor(p.muted).Shrink(0)
			} else if pl.Creator.Nickname != "" {
				ui.Text(c, pl.Creator.Nickname+" · ").FontSize(13).TextColor(p.muted)
			}
			n := len(pl.Tracks)
			if countKey == "episodeCount" {
				// The latest episodes list; the podcast has them all.
				n = max(n, pl.TrackCount)
			}
			summary := l10n.Count(countKey, n)
			if a.loadingCollectionHeader(pl) {
				summary = l10n.T("Loading…")
			} else if countKey == "songCount" {
				var total time.Duration
				for i := range pl.Tracks {
					total += max(0, pl.Tracks[i].Length())
				}
				if total >= time.Minute {
					summary += " · " + listened(total)
				} else if total > 0 {
					summary += " · " + fmt.Sprintf(l10n.T("%d s"), max(1, int(total.Seconds())))
				}
			}
			if strings.HasPrefix(pl.ID, "spotify:album:") && pl.ReleaseDate != "" {
				ui.Text(c.Key("album-release-date"), pl.ReleaseDate).Direction(ui.LeftToRight).FontFeatures("tnum").FontSize(13).TextColor(p.text).Shrink(0)
				ui.Text(c, " · ").FontSize(13).TextColor(p.muted).Shrink(0)
			}
			ui.Text(c, summary).FontSize(13).TextColor(p.muted).Shrink(1).MinWidth(0)
		})
		if d := strings.TrimSpace(pl.Description); d != "" {
			ui.Text(c, strings.ReplaceAll(d, "\n", " ")).FontSize(12.5).TextColor(p.muted).MaxLines(2).LineHeight(1.45).Margin(2, 0, 0, 0)
		}
	}
	if a.carbonActive() {
		a.carbonCollectionHeader(c, pl, orig, details)
		return
	}
	if a.y2kActive() {
		a.y2kCollectionHeader(c, pl, orig, details)
		return
	}
	if a.pixelThemeActive() {
		a.pixelCollectionHeader(c, pl, orig, details)
		return
	}
	ui.Row(c).Gap(28).AlignItems(ui.End).Padding(0, 0, 26, 0).Children(func() {
		a.playlistHeaderArt(c, pl, 212, 14)
		ui.Column(c).Grow(1).Shrink(1).MinWidth(0).Gap(8).Children(func() {
			details(c)
			a.playlistActions(c, pl, orig)
		})
	})
}

// playlistHeaderArt is also used by the Studio Paper album spread. Both
// surfaces use the same thumbnail and open the same full cover preview.
func (a *app) playlistHeaderArt(c *ui.Context, pl *spotify.Playlist, side, radius float32) {
	p := a.pal
	if pl.Liked() || a.appearanceArt(pl.ID, pl.Cover()) == "" || a.art == nil {
		cover := ui.Box(c).Size(side, side).Radius(radius).Shadow(0, 18, 40, -10, p.cardShade)
		hero := a.collectionArtworkDestination(c, pl, cover, radius)
		cover.Children(func() { a.listArt(c, pl, 600, radius, hero) })
	} else {
		cover := ui.ButtonBase(c.Key("preview-cover")).Size(side, side).Radius(radius).
			Shadow(0, 18, 40, -10, p.cardShade).Label(l10n.T("Enlarge cover art"))
		hero := a.collectionArtworkDestination(c, pl, cover, radius)
		cover.Children(func() { a.listArt(c, pl, 600, radius, hero) })
		if a.loadingCollectionHeader(pl) {
			cover.Disabled(true).DimDisabled(false)
		}
		if cover.Clicked() {
			a.openListCoverPreview(a.appearanceTitle(pl.ID, pl.DisplayName()), a.appearanceArt(pl.ID, pl.Cover()), cover.Bounds())
		}
	}
}

// playlistActions preserves the same playback, library, menu and filter
// behavior in the editorial and standard headers.
func (a *app) playlistActions(c *ui.Context, pl *spotify.Playlist, orig []int) {
	if a.loadingCollectionHeader(pl) {
		// A known card is not a loaded playback queue.
		ui.Box(c).Height(36).Margin(10, 0, 0, 0).PassThrough().AccessHidden(true)
		return
	}
	p := a.pal
	// It wraps where the window is too narrow for the filter's field
	// beside the pills, which the field covered.
	ui.Row(c).Wrap().Gap(10).Margin(10, 0, 0, 0).AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
		// The pills play the playlist or just the matches of a filter.
		ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
			active := pl.ID != "" && a.pl.Current() != nil && a.activeCollectionURI() == pl.ID
			play := playPausePill(c.Key("play"), active && a.pl.Playing(), p.accent, p.onAccent)
			if a.pixelThemeActive() {
				play.Radius(1).FocusRing(true)
			}
			if play.Clicked() {
				if active {
					a.pl.TogglePlay()
				} else {
					list := pl.Tracks
					if orig != nil {
						list = tracksAt(pl.Tracks, orig)
					}
					a.playCollection(spotify.HomeItem{List: pl}, list, a.playStart(list))
				}
			}
			a.shuffleSwitch(c)
			if a.canSaveCollection(pl) {
				icon, label := iconPlus, l10n.T("Save")
				if a.isSaved(pl.ID) {
					icon, label = iconCheck, l10n.T("Saved")
				}
				if pillButton(c.Key("save"), icon, label, p.hover.Over(p.bg), p.text).Clicked() {
					a.toggleSaved(pl)
				}
			}
			mine, shareURL := a.editable(pl.ID), pl.URL()
			if mine != nil || shareURL != "" || canAuditPlaylist(pl) {
				more := iconButton(c.Key("more"), iconMore, 18, p.muted, l10n.T("More"))
				more.Menu(func(m *ui.Menu) {
					if strings.HasPrefix(pl.ID, "spotify:album:") && shareURL != "" {
						a.albumHeaderMenu(m, pl, shareURL)
						return
					}
					if strings.HasPrefix(pl.ID, "spotify:playlist:") && shareURL != "" {
						a.playlistHeaderExtras(m, pl)
					}
					if canAuditPlaylist(pl) && m.Item(l10n.T("Find duplicates")).Icon(a.menuIcon(iconSearch)).Chosen() {
						a.goTo(route{page: pagePlaylistAudit, playlist: pl.ID})
					}
					if shareURL != "" && m.Item(l10n.T("Copy link")).Icon(a.menuIcon(iconLink)).Chosen() {
						a.copyCollectionLink(shareURL)
					}
					if strings.HasPrefix(pl.ID, "spotify:playlist:") {
						a.playlistContributorsMenu(m, pl)
						if slices.ContainsFunc(pl.Tracks, hasPlaylistDate) && m.Item(l10n.T("Show date added")).Icon(a.menuIcon(iconDaily)).Checked(!a.settings.HidePlaylistDates[pl.ID]).Chosen() {
							if a.settings.HidePlaylistDates == nil {
								a.settings.HidePlaylistDates = make(map[string]bool)
							}
							if a.settings.HidePlaylistDates[pl.ID] {
								delete(a.settings.HidePlaylistDates, pl.ID)
							} else {
								a.settings.HidePlaylistDates[pl.ID] = true
							}
							a.settings.save()
						}
					}
					if mine != nil {
						if shareURL != "" {
							m.Separator()
						}
						if m.Item(l10n.T("Rename…")).Icon(a.menuIcon(iconEdit)).Chosen() {
							a.startRename(mine)
						}
						m.Separator()
						if m.Item(l10n.T("Delete Playlist…")).Icon(a.menuIcon(iconTrash)).Chosen() {
							a.confirmDelete(mine)
						}
					}
				})
			}
		})
		// The sort and the filter are the row's last: quiet icons as
		// high as the pills beside it.
		ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
			if pl.Liked() && len(pl.Tracks) > 0 {
				a.likedBrowserToggle(c.Key("browse-artists-albums"))
			}
			a.sortButton(c, pl)
			// The filter is the row's last: a quiet icon as high as the
			// pills beside it, which opens its field in place. Left
			// empty, the field closes as the focus leaves it, the row
			// going back to its icon.
			if a.filterable(pl) {
				if a.filterOpen {
					if c.FocusWithin(a.filterBox) {
						a.filterHadFocus = true
					} else if a.filterHadFocus && a.plFilter == "" {
						a.filterOpen, a.filterHadFocus = false, false
					}
				}
				if !a.filterOpen {
					if iconButton(c.Key("filter"), iconSearch, 18, p.muted, l10n.T("Filter")).Clicked() {
						a.filterOpen = true
						a.filterBox.Focus(c)
					}
				} else {
					ui.SearchField(c.Key("filterbox"), &a.plFilter).
						Label(l10n.T("Filter")).
						Placeholder(l10n.T("Filter")).Bind(&a.filterBox).
						Radius(999).Height(32).Padding(6, 14, 6, 14).
						Width(200).Shrink(1).MinWidth(86)
				}
			}
		})
	})
}

func hasPlaylistDate(track spotify.Track) bool { return track.AddedAt != "" }

// playlistContributors lists the people credited with adding visible tracks.
func playlistContributors(pl *spotify.Playlist) []*spotify.PlaylistContributor {
	seen := make(map[string]bool)
	var users []*spotify.PlaylistContributor
	for i := range pl.Tracks {
		user := pl.Tracks[i].AddedBy
		if user == nil {
			continue
		}
		id := user.Username
		if id == "" {
			id = user.Name
		}
		if !seen[id] {
			seen[id] = true
			users = append(users, user)
		}
	}
	return users
}

func (a *app) playlistHeaderContributors(c *ui.Context, users []*spotify.PlaylistContributor) {
	p := a.pal
	ui.Row(c).MinWidth(0).Shrink(1).Gap(8).AlignItems(ui.Center).Children(func() {
		for i, user := range users[:min(2, len(users))] {
			ui.Row(c.Key(i)).Gap(5).AlignItems(ui.Center).MinWidth(0).Shrink(1).Children(func() {
				if user.AvatarURL != "" && a.art != nil {
					a.avatar(c.Key("avatar"), user.AvatarURL, 20, p.hover)
				}
				if user.Username == "" {
					ui.Text(c, user.Name).FontSize(13).TextColor(p.muted).SingleLine()
				} else if link(c.Key("profile"), user.Name, 13, p.muted, p.text).Clicked() {
					a.goTo(route{page: pageUser, user: user.Username})
				}
			})
		}
		if len(users) > 2 {
			link(c.Key("all-contributors"), fmt.Sprintf("+%d", len(users)-2), 13, p.muted, p.text).
				Label(l10n.T("Contributors")).Tooltip(l10n.T("Contributors")).Shrink(0).
				Menu(func(m *ui.Menu) { a.contributorItems(m, users) })
		}
	})
}

func (a *app) playlistContributorsMenu(m *ui.Menu, pl *spotify.Playlist) {
	if users := playlistContributors(pl); len(users) > 0 {
		m.Submenu(l10n.T("Contributors"), func(menu *ui.Menu) { a.contributorItems(menu, users) }).Icon(a.menuIcon(iconUser))
	}
}

func (a *app) contributorItems(m *ui.Menu, users []*spotify.PlaylistContributor) {
	for _, user := range users {
		if m.Item(user.Name).Disabled(user.Username == "").Chosen() {
			a.goTo(route{page: pageUser, user: user.Username})
		}
	}
}

// sortKey is what a playlist's songs are put in order by.
type sortKey int

const (
	sortNone   sortKey = iota // the order Spotify lists them in
	sortTitle                 // by song name
	sortArtist                // by the first artist's name
	sortAlbum                 // by album name
	sortLength                // by how long they play
)

// sortKeys are the ways to sort, as the menu lists them.
var sortKeys = []struct {
	key   sortKey
	label string
}{
	{sortNone, "Original order"},
	{sortTitle, "Title"},
	{sortArtist, "Artist [2]"},
	{sortAlbum, "Album"},
	{sortLength, "Duration"},
}

// sortButton opens the menu to put the songs of pl in order. It only
// changes how the page lists them: the playlist keeps its own order, which
// the songs' numbers go on showing. Albums and podcasts have an order of
// their own, which Spotify's client does not sort either: only playlists
// and the liked songs get it.
func (a *app) sortButton(c *ui.Context, pl *spotify.Playlist) {
	if len(pl.Tracks) < 2 || strings.HasPrefix(pl.ID, "spotify:album:") || strings.HasPrefix(pl.ID, "spotify:show:") {
		return
	}
	color := a.pal.muted
	if a.plSort != sortNone {
		color = a.pal.accent
	}
	b := iconButton(c.Key("sort"), iconSort, 18, color, l10n.T("Sort"))
	b.Menu(func(m *ui.Menu) {
		for _, o := range sortKeys {
			if m.Item(l10n.T(o.label)).Radio(a.plSort == o.key).Chosen() {
				a.plSort = o.key
				if o.key == sortNone {
					a.plDesc = false
				}
			}
		}
		m.Separator()
		if m.Item(l10n.T("Reverse order")).Checked(a.plDesc).Disabled(a.plSort == sortNone).Chosen() {
			a.plDesc = !a.plDesc
		}
	})
}

// sortCache keeps the order worked out for a playlist, while the playlist,
// the filter and the sort stay as they were: a long list is not sorted
// again with every frame.
type sortCache struct {
	of  sortedOf
	out []int
}

// sortedOf is what an order was worked out for.
type sortedOf struct {
	first  *spotify.Track
	n      int
	filter string
	by     sortKey
	desc   bool
}

// sortedOrder puts the tracks in the order the sort asks, among the matches
// of the filter, orig, which nil makes all of them. With no sort it returns
// orig itself.
func (a *app) sortedOrder(tracks []spotify.Track, orig []int) []int {
	if a.plSort == sortNone || len(tracks) < 2 || (orig != nil && len(orig) < 2) {
		return orig
	}
	of := sortedOf{&tracks[0], len(tracks), a.plFilter, a.plSort, a.plDesc}
	if a.plOrder.out == nil || a.plOrder.of != of {
		a.plOrder = sortCache{of, sortTracks(tracks, orig, a.plSort, a.plDesc)}
	}
	return a.plOrder.out
}

// sortTracks returns the indexes of the tracks orig keeps, nil for all of
// them, in the order by asks, last first if desc. Songs that tie stay in the
// order they are listed in.
func sortTracks(tracks []spotify.Track, orig []int, by sortKey, desc bool) []int {
	if orig == nil {
		orig = make([]int, len(tracks))
		for i := range orig {
			orig[i] = i
		}
	} else {
		orig = slices.Clone(orig)
	}
	slices.SortStableFunc(orig, func(x, y int) int {
		tx, ty := &tracks[x], &tracks[y]
		var c int
		switch by {
		case sortTitle:
			c = foldCompare(tx.Name, ty.Name)
		case sortArtist:
			c = foldCompare(firstArtist(tx), firstArtist(ty))
		case sortAlbum:
			c = foldCompare(tx.Album.Name, ty.Album.Name)
		case sortLength:
			c = cmp.Compare(tx.Duration, ty.Duration)
		}
		if desc {
			return -c
		}
		return c
	})
	return orig
}

// firstArtist is the name of the track's first artist, empty with none.
func firstArtist(t *spotify.Track) string {
	if len(t.Artists) == 0 {
		return ""
	}
	return t.Artists[0].Name
}

// foldCompare orders x and y, case aside. Both fold as their runes pass,
// without a copy.
func foldCompare(x, y string) int {
	for x != "" && y != "" {
		rx, nx := utf8.DecodeRuneInString(x)
		ry, ny := utf8.DecodeRuneInString(y)
		if rx, ry = unicode.ToLower(rx), unicode.ToLower(ry); rx != ry {
			return cmp.Compare(rx, ry)
		}
		x, y = x[nx:], y[ny:]
	}
	return cmp.Compare(len(x), len(y))
}

// filterMinTracks is the length from which a list is worth filtering: a
// screenful and more, where finding a song by name pays.
const filterMinTracks = 12

func (a *app) searchPage(c *ui.Context) {
	empty := len(a.results)+len(a.found)+len(a.foundAlbums)+len(a.foundLists)+len(a.foundShows) == 0
	if empty && a.searching {
		a.trackSkeleton(c, a.pageShimmer(c), true, func(c *ui.Context) {
			a.heading(c, "“"+a.searched+"”", l10n.T("Search"))
		})
		return
	}
	if empty {
		msg := a.searchErr
		if msg == "" {
			msg = l10n.T("No songs found")
		}
		top, bottom := a.insets(c)
		ui.Column(c).Grow(1).Padding(top+pageGap, pagePad, bottom, pagePad).Children(func() {
			a.heading(c, "“"+a.searched+"”", l10n.T("Search"))
			var retry func()
			if a.searchErr != "" {
				retry = func() { a.runSearch(a.searched) }
			}
			a.centered(c, msg, retry)
		})
		return
	}
	// The artists first, then the songs, the most relevant few of them
	// unless asked for all, then a row of albums, playlists and podcasts.
	// The songs shown are the songs a click plays.
	songs := a.results
	if !a.songsOpen {
		songs = songs[:min(len(songs), searchSongs)]
	}
	title := func(s string) {
		ui.Text(c, s).FontSize(19).FontWeight(700).LetterSpacing(-0.3).Margin(4, 0, 14, 0)
	}
	var footer func(c *ui.Context)
	if len(a.foundAlbums)+len(a.foundLists)+len(a.foundShows) > 0 {
		footer = func(c *ui.Context) {
			// A row of each, the best: the rest a search more precise finds.
			cols := a.columns(c, 150)
			ui.Column(c).PaddingX(12).Margin(30, 0, 0, 0).Children(func() {
				for _, s := range []struct {
					name  string
					lists []spotify.Playlist
				}{{l10n.T("Album"), a.foundAlbums}, {l10n.T("Playlist"), a.foundLists}, {l10n.T("Podcasts"), a.foundShows}} {
					if len(s.lists) == 0 {
						continue
					}
					title(s.name)
					ui.Grid(c.Key(s.name)).Columns(cols).GapX(20).Margin(0, 0, 26, 0).Children(func() {
						for i := range s.lists[:min(len(s.lists), cols)] {
							a.playlistCard(c.Key(s.lists[i].ID), &s.lists[i])
						}
					})
				}
			})
		}
	}
	a.trackRows(c, songs, true, func(c *ui.Context) {
		a.heading(c, "“"+a.searched+"”", l10n.T("Search"))
		ui.Column(c).PaddingX(12).Margin(0, 0, 8, 0).Children(func() {
			if len(a.found) > 0 {
				title(l10n.T("Artist"))
				a.artistRow(c, a.found)
				ui.Box(c).Height(26)
			}
			if len(songs) == 0 {
				return
			}
			ui.Row(c).AlignItems(ui.Center).Margin(4, 0, 6, 0).Children(func() {
				ui.Text(c, l10n.T("Songs")).FontSize(19).FontWeight(700).LetterSpacing(-0.3).Grow(1)
				if len(a.results) > searchSongs {
					label := l10n.T("Show all")
					if a.songsOpen {
						label = l10n.T("Show less")
					}
					if motionButton(c.Key("songs"), label).Clicked() {
						a.songsOpen = !a.songsOpen
					}
				}
			})
		})
	}, footer, nil)
}

// searchSongs is how many songs a search lists until asked for all of them.
const searchSongs = 10

// trackRows lists tracks under a header, and over a footer if any, which
// scroll with them; a click plays the list from the track clicked. A filter
// passes orig, the indexes of its matches: the rows show those tracks only,
// numbered by where they sit in the list, and a click plays the matches from
// the track clicked, as the playlist's play button plays them all.
func (a *app) trackRows(c *ui.Context, tracks []spotify.Track, covers bool, header, footer func(c *ui.Context), orig []int) {
	p := a.pal
	shown := func() []spotify.Track {
		if orig == nil {
			return tracks
		}
		return tracksAt(tracks, orig)
	}
	cur := a.pl.Current()
	w, _ := c.Size()
	wide := w-a.sidebarSize() > 820
	top, bottom := a.insets(c)
	// Rows out of view are not built, their marks with them: a list
	// scrolled away from its start or end has content under the bars.
	a.underTop, a.underBottom = true, true
	// The playlist the tracks are listed in, if any, which they can be
	// taken out of.
	var pid string
	if a.route.page == pagePlaylist {
		pid = a.route.playlist
	}
	sameCollection := cur != nil && pid != "" && a.activeCollectionURI() == pid
	playingIndex := -1
	if sameCollection {
		playingIndex = playingTrackRowIndex(cur, tracks)
	}
	isShow := strings.HasPrefix(pid, "spotify:show:")
	isPlaylist := strings.HasPrefix(pid, "spotify:playlist:")
	paperAlbum := a.settings.AppTheme == "studio-paper" && strings.HasPrefix(pid, "spotify:album:")
	showContributor := isPlaylist && slices.ContainsFunc(tracks, func(tr spotify.Track) bool { return tr.AddedBy != nil })
	showDate := isPlaylist && !a.settings.HidePlaylistDates[pid] && slices.ContainsFunc(tracks, hasPlaylistDate)
	wide = wide || (showContributor || showDate) && w-a.sidebarSize() > 610
	contributorWidth, dateWidth, countWidth, countGap := float32(112), float32(108), float32(104), float32(22)
	if !wide {
		contributorWidth, dateWidth, countWidth, countGap = 88, 85, 68, 0
	}
	// The songs of the listener's own playlist are dragged to where they
	// should be, when nothing narrows or sorts the list: its rows are then
	// the playlist's, in its order.
	a.trackList.Reorder = nil
	if pid != "" && orig == nil && a.editable(pid) != nil {
		a.trackList.Reorder = func(rows []int, to int) { a.moveTracks(pid, a.chosenRows(tracks, rows), to) }
	}
	timeWidth := float32(44)
	if isShow {
		timeWidth = 148
	} else if isPlaylist || pid == spotify.LikedURI {
		timeWidth = 75
	}
	if paperAlbum {
		countWidth, countGap, timeWidth = 88, 0, 62
	}
	// The header, footer and end mark follow the rows the filter leaves.
	rows := len(tracks)
	if orig != nil {
		rows = len(orig)
	}
	n := rows + 1
	if footer != nil {
		n++
	}
	// The keys of the rows shown, in order, for choosing a run of them or
	// all: made then only, not every frame.
	keys := func() []string {
		keys := make([]string, rows)
		for i := range keys {
			at := i
			if orig != nil {
				at = orig[i]
			}
			keys[i] = chosenKey(&tracks[at], at)
		}
		return keys
	}
	a.chooseKeys(c, keys)
	ui.List(c.Key(a.route), &a.trackList, n, func(i int) {
		if i == 0 {
			ui.Column(c).Children(func() {
				a.startMark(c)
				header(c)
				if paperAlbum && rows > 0 {
					a.studioPaperTrackHeader(c, covers, countWidth, timeWidth)
				}
				if isPlaylist || pid == spotify.LikedURI {
					ui.Row(c).PaddingX(12).Gap(14).Height(30).AlignItems(ui.Center).Children(func() {
						label := func(s string) ui.Element {
							return ui.Text(c, l10n.T(s)).FontSize(11).FontWeight(600).TextColor(p.muted).SingleLine()
						}
						label("#").Width(26).TextAlign(ui.Center).Shrink(0)
						if covers {
							ui.Box(c).Width(38).Shrink(0)
						}
						label("Title").Grow(3).Basis(0).MinWidth(0)
						if wide {
							label("Album").Grow(2).Basis(0).MinWidth(0)
						}
						if showContributor {
							label("Added by").Width(contributorWidth).Shrink(0)
						}
						if showDate {
							label("Date added").Width(dateWidth).Shrink(0)
						}
						label("Streams").Width(countWidth).MarginStart(countGap).TextAlign(ui.End).Shrink(0)
						ui.Box(c).Width(32).Shrink(0)
						duration := l10n.T("Duration")
						active := a.plSort == sortLength
						color := p.muted
						if active {
							color = p.accent
							if a.plDesc {
								duration += " ↓"
							} else {
								duration += " ↑"
							}
						}
						button := ui.ButtonBase(c.Key("sort-duration")).Width(timeWidth).Shrink(0).
							Justify(ui.End).AlignItems(ui.Center).Height(30).Radius(6).
							Label(l10n.T("Duration")).Disabled(len(tracks) < 2)
						if button.Hovered() {
							button.Background(p.hover).Cursor(ui.CursorPointer)
						}
						button.Children(func() {
							ui.Text(c, duration).FontSize(11).FontWeight(600).TextColor(color).SingleLine()
						})
						if button.Clicked() {
							a.plDesc = active && !a.plDesc
							a.plSort = sortLength
						}
					})
				}
			})
			return
		}
		if i == rows+1 {
			ui.Column(c).Children(func() {
				footer(c)
				a.endMark(c)
			})
			return
		}
		if i == rows && footer == nil {
			defer a.endMark(c)
		}
		i--
		// Filtered, the row shows the track sitting where orig says, which
		// its number keeps: it reads as where it is in the list, however
		// few the matches are.
		at := i
		if orig != nil {
			at = orig[i]
		}
		tr := &tracks[at]
		playing := isCurrentTrackRow(cur, tr, false)
		if sameCollection {
			playing = at == playingIndex
		}
		key := chosenKey(tr, at)
		chosen := a.chosen.Has(key)
		row := ui.ButtonBase(c.Key(key)).Height(54).PaddingX(12).Gap(14).Radius(10).AlignItems(ui.Center).FocusRing(false).Label(tr.Name).
			PopoverMenu(a.rowItems(tracks, pid, at, key), a.frostedContextMenu())
		if paperAlbum {
			row.Radius(4).FocusRing(true).BorderWidth(0, 0, .7, 0).BorderColor(p.hairline.Alpha(.45))
		}
		hovered := row.Hovered()
		bg := ui.Transparent
		switch {
		case chosen:
			bg = p.accent.Alpha(0.16)
		case playing:
			bg = p.accent.Alpha(0.09)
		case hovered:
			bg = p.hover
		}
		a.glassHighlight(row, row.AnimateColor("bg", bg, ui.Animation{Duration: 100 * time.Millisecond}))
		if !tr.Playable() {
			row.Opacity(0.42)
		}
		row.Children(func() {
			ui.Box(c).Width(26).Center().Children(func() {
				switch {
				case playing:
					a.nowPlayingBars(c)
				case hovered && tr.Playable():
					identityIcon(c, iconPlay).Size(13, 13).TextColor(p.text)
				default:
					ui.Textf(c, "%d", at+1).FontSize(13).FontFeatures("tnum").TextColor(p.faint)
				}
			})
			var collectionCover ui.Element
			if covers {
				collectionCover = a.cover(c, tr.Album.PicURL, 96, 38, 6)
			}
			ui.Column(c).Grow(3).Basis(0).MinWidth(0).Gap(3).Children(func() {
				name := p.text
				if playing {
					name = p.accent
				}
				if paperAlbum {
					metadataText(c, tr.Name).FontWeight(650).TextColor(name).FontSize(14.5).SingleLine().MinWidth(0)
				} else {
					ui.Text(c, tr.Name).FontWeight(500).TextColor(name).FontSize(14).SingleLine()
				}
				ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
					if !tr.Playable() {
						ui.Text(c, l10n.T("Unavailable")).FontSize(9).FontWeight(800).TextColor(p.accent).Padding(0, 4).Radius(3).Border(1, p.accent.Alpha(0.6))
					} else if tr.Video && a.mvTag(c.Key("mv"), tr).Clicked() {
						a.playMV(a.routeItem(), shown(), i)
					}
					a.artistLinks(c.Key("by"), tr.Artists, 12.5, p.muted, p.text)
				})
			})
			album, count := a.trackRowMetadata(tr)
			if wide && !paperAlbum {
				ui.Row(c).Grow(2).Basis(0).MinWidth(0).Children(func() {
					if album.ID == "" {
						ui.Text(c, album.Name).FontSize(12.5).TextColor(p.muted).SingleLine()
					} else if album.Name != "" {
						clicked := link(c.Key("album"), album.Name, 12.5, p.muted, p.text).Clicked()
						handled := false
						if album.ID == tr.Album.ID && collectionCover.Valid() && (clicked || a.collectionMotion != nil) {
							pl := &spotify.Playlist{ID: album.ID, Name: album.Name, CoverURL: tr.Album.PicURL}
							handled = a.collectionOpenFromArtwork(c, pl, collectionCover, 6, clicked, nil, false, false)
						}
						if clicked && !handled {
							a.goTo(route{page: pagePlaylist, playlist: album.ID})
						}
					}
				})
			}
			if showContributor {
				ui.Row(c).Width(contributorWidth).Shrink(0).AlignItems(ui.Center).Gap(6).Children(func() {
					if user := tr.AddedBy; user != nil {
						if user.AvatarURL != "" && a.art != nil {
							a.avatar(c.Key("contributor-avatar"), user.AvatarURL, 19, p.hover)
						}
						if user.Username != "" {
							if link(c.Key("contributor"), user.Name, 12, p.muted, p.text).Clicked() {
								a.goTo(route{page: pageUser, user: user.Username})
							}
						} else {
							ui.Text(c, user.Name).FontSize(12).TextColor(p.muted).SingleLine()
						}
					}
				})
			}
			if showDate {
				date := ""
				if added, err := time.Parse(time.RFC3339, tr.AddedAt); err == nil {
					date = shortDate(added.Local(), true)
				}
				ui.Text(c, date).Width(dateWidth).Shrink(0).FontSize(12).TextColor(p.muted).SingleLine()
			}
			// Reserve the count column before asynchronous metadata arrives.
			if !isShow {
				ui.Row(c).Width(countWidth).MarginStart(countGap).Shrink(0).Justify(ui.End).Children(func() {
					if count != "" {
						ui.Text(c, count).Direction(ui.LeftToRight).FontSize(12).
							TextColor(p.muted).FontFeatures("tnum").SingleLine()
					}
				})
			}
			// A liked song's heart shows; the others' as the pointer is on them.
			ui.Box(c).Size(32, 32).Center().Children(func() {
				if a.liked[libraryID(tr)] || hovered {
					a.likeButton(c.Key("like"), tr, 15, p.muted)
				}
			})
			ui.Row(c).Width(timeWidth).Gap(6).AlignItems(ui.Center).Justify(ui.End).Shrink(0).Children(func() {
				if isShow && tr.Episode {
					if date := episodeDate(tr.Released, c.Now()); date != "" {
						ui.Text(c, date).FontSize(12.5).FontFeatures("tnum").TextColor(p.faint)
						ui.Text(c, "·").FontSize(12.5).TextColor(p.accent)
					}
				}
				ink := p.faint
				if paperAlbum {
					ink = p.muted
				}
				ui.Text(c, clock(tr.Length())).FontSize(12.5).FontFeatures("tnum").TextColor(ink)
			})
		})
		if row.Clicked() && a.pick(row.ClickModifiers(), key, keys) && tr.Playable() {
			if a.route.page == pageArtist {
				a.playFrom(a.routeItem(), tracks, at)
			} else {
				a.playFrom(a.routeItem(), shown(), i)
			}
		}
	}).Grow(1).Padding(top+pageGap, pagePad-12, bottom+32, pagePad-12).ScrollbarInsets(top, 0, bottom, 0)
}

// filterTracks returns the indexes of the tracks the query's words all
// match, a word matching a track's name, an artist or its album where it
// shows there whole, case aside: a subsequence, as a fuzzy finder reads a
// word, let "love" match "Lose Over Everything", and most of a long list in
// Latin letters with it. Words of their own do what skipping did: "叶 美"
// finds 叶惠美. Empty of words,
// it leaves the playlist whole, as nil; a query with no matches keeps an
// empty but non-nil set, so the two never read as one another.
func filterTracks(tracks []spotify.Track, query string) []int {
	terms := foldedTrackQuery(query)
	if len(terms) == 0 {
		return nil
	}
	out := make([]int, 0)
	for i := range tracks {
		if trackMatchesWords(&tracks[i], terms) {
			out = append(out, i)
		}
	}
	return out
}

func foldedTrackQuery(query string) [][]rune {
	words := strings.Fields(query)
	if len(words) == 0 {
		return nil
	}
	// Fold the query once; matching folds metadata as runes pass so it
	// does not allocate per track.
	terms := make([][]rune, len(words))
	for i, w := range words {
		terms[i] = []rune(w)
		for j, r := range terms[i] {
			terms[i][j] = unicode.ToLower(r)
		}
	}
	return terms
}

func trackMatchesWords(tr *spotify.Track, terms [][]rune) bool {
	for _, term := range terms {
		hit := containsFold(tr.Name, term) || containsFold(tr.Album.Name, term)
		for j := 0; j < len(tr.Artists) && !hit; j++ {
			hit = containsFold(tr.Artists[j].Name, term)
		}
		if !hit {
			return false
		}
	}
	return true
}

// containsFold reports whether term, folded, shows in s as a run, case
// aside. s folds as its runes pass, without a copy of it. Term is never
// empty, the words of a query being all that Fields lets through.
func containsFold(s string, term []rune) bool {
	for start := range s {
		j := 0
		for _, r := range s[start:] {
			if unicode.ToLower(r) != term[j] {
				break
			}
			if j++; j == len(term) {
				return true
			}
		}
	}
	return false
}

// tracksAt gathers the tracks sitting at the indexes orig keeps, in the
// order they are listed in, which the filter's matches keep of the playlist.
func tracksAt(tracks []spotify.Track, orig []int) []spotify.Track {
	out := make([]spotify.Track, len(orig))
	for j, i := range orig {
		out[j] = tracks[i]
	}
	return out
}

// rowItems is the menu of the song at the place at of tracks, listed in the
// playlist pid and keyed key: that of the songs chosen, if it is one of
// several (chosenItems), else the song's own (songItems), and, where the
// songs can be dragged, moving it up or down. A song not chosen is the one
// the menu is for: the choice is over.
func (a *app) rowItems(tracks []spotify.Track, pid string, at int, key string) func(m *ui.Menu) {
	tr, n := &tracks[at], len(tracks)
	items := a.songItems(tr, pid)
	return func(m *ui.Menu) {
		if a.chosen.Has(key) && a.chosen.Len() > 1 {
			a.chosenItems(a.chosenSongs(tracks), pid)(m)
			return
		}
		a.chosen.Clear()
		if a.trackList.Reorder == nil {
			items(m)
			return
		}
		if at > 0 && m.Item(l10n.T("Move up")).Icon(a.menuIcon(iconMoveUp)).Chosen() {
			a.moveTracks(pid, []int{at + 1}, at)
		}
		if at+1 < n && m.Item(l10n.T("Move down")).Icon(a.menuIcon(iconMoveDown)).Chosen() {
			a.moveTracks(pid, []int{at + 1}, at+3)
		}
		if at > 0 || at+1 < n {
			m.Separator()
		}
		items(m)
	}
}
