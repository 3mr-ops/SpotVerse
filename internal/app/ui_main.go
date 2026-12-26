package app

import (
	"log"
	"math/rand"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo/plugins/glass"
	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/shazam"
	"vinyl/internal/spotify"
)

const sidebarWidth = 232

const (
	appFontSystem   = "system-ui"
	appFontJapanese = "Inter, IBM Plex Sans Arabic, Yu Gothic UI, Meiryo UI, system-ui"
	appFontArabic   = "IBM Plex Sans Arabic, Inter, system-ui"
	appFontDefault  = "Inter, IBM Plex Sans Arabic, system-ui"
)

func appFont() string {
	return appFontForPlatform(runtime.GOOS, l10n.Language())
}

// Arabic uses the embedded shaping-capable font on both desktop platforms.
// Other macOS languages keep their existing native system font.
func appFontForPlatform(platform, language string) string {
	switch {
	case language == l10n.LangAR:
		return appFontArabic
	case platform == "darwin":
		return appFontSystem
	case language == l10n.LangJA:
		return appFontJapanese
	}
	return appFontDefault
}

func (a *app) view(c *ui.Context) {
	a.npViewBuilding = true
	defer a.finishNowPlayingViewActions()
	a.syncInterfaceZoom(c)
	a.beginCollectionMotionFrame(c)
	if v := &a.friends.listen; v.account != "" && !a.friendListenCurrent(v.friend) {
		a.resetFriendListenView()
	}
	a.refreshAlbumVisualizer()
	w, h := c.Size()
	if a.npPane == paneCarousel && (a.lyricsVisualizerMode() != coverCarouselMode || w < 720 || h < 500) {
		a.npPane = paneLyrics
	}
	if !a.nowPlaying || a.npPane != paneLyrics || a.lyricsVisualizerMode() != coverCarouselMode {
		a.carouselLyrics = carouselLyricCache{}
	}
	if !a.nowPlaying || a.npPane != paneCarousel {
		a.coverCarousel = carouselMotionState{}
	}
	materialExpanded := a.materialExpandedActive(w, h)
	if a.npPane == paneMaterialCover && !materialExpanded {
		// Resizing to Vertical Player or choosing a different visualizer
		// restores that player's familiar lyrics pane.
		a.npPane = paneLyrics
	}
	// A different lyrics viewport cannot reuse the previous visualizer's
	// measured scroll position. Recenter the current lyric even while paused.
	materialLyrics := a.nowPlaying && a.npPane == paneLyrics && materialExpanded
	if a.materialLyricLayout != materialLyrics {
		a.materialLyricLayout = materialLyrics
		a.lyricAt = -2
		a.lyricScroll, a.lyricGlide = ui.ScrollState{}, lyricGlide{}
		if a.nowPlaying && a.npPane == paneLyrics {
			c.AnimationFrame()
		}
	}
	a.keepSleepTimer()
	if (a.queueFinder.open || a.queueFinder.highlight) && (!a.nowPlaying || a.npPane != paneQueue) {
		a.queueFinder.clear()
	}
	if !a.nowPlaying {
		a.sleepTimer.popup = false
	}
	a.sidebarViewport = w
	a.syncMaterialCompanion(w)
	materialShell := a.materialShell()
	sidebarAnimating := false
	if !materialShell {
		sidebarAnimating = a.animateSidebar(c)
	}
	t := *c.Theme()
	a.pal = paletteFor(&t)
	customTheme := selectedAppTheme(a.settings.AppTheme)
	if customTheme != nil || a.themeColorsActive() {
		a.pal = a.themePalette(a.settings.AppTheme, t.Dark)
		applyThemePalette(&t, a.pal)
	}
	a.applyAlbumColors(c, &t)
	p := a.pal
	t.Accent, t.AccentText = p.accent, p.onAccent
	t.Selection = p.accent.Alpha(0.3)
	t.Font = a.mainWindowTypeface()
	t.IconPack = effectiveIconPack(&a.settings)
	// Whole-window zoom now applies system text scaling once, including explicit sizes.
	t.FontSize /= systemTextZoom(c.Preferences().TextScale)
	c.SetTheme(&t)

	if a.lyricsFind.open && !a.lyricsFindAvailable(c) {
		a.lyricsFind = lyricsFindState{}
	}
	if a.lyricQuote.open && !a.lyricQuoteCurrent() {
		a.lyricQuote = lyricQuoteState{}
	}
	if a.trackMoments.open && !a.trackMomentsCurrent() {
		a.trackMoments = trackMomentsState{}
	}
	a.shortcuts(c)

	if c.Vibrancy() && customTheme == nil {
		c.Root().Background(ui.Transparent)
	} else if customTheme != nil {
		c.Root().Background(p.bg)
	}
	root := ui.Box(c).Fill()
	if !a.tour.open && !a.quickActions.open && !a.listeningConsole && !a.lyricQuote.open && !a.trackMoments.open {
		a.localHotkeys(c, root)
	}
	if !a.tour.open && !a.quickActions.open && !a.listeningConsole && !a.visualizerOpen && a.recording == "" && !c.Focused(a.searchBox) && !c.Focused(a.filterBox) && !a.sidebarOwnsSpace(c) && !a.materialCompanionOwnsSpace(c) && !a.lyricsFind.open && !a.lyricQuote.open && !a.trackMoments.open && !(a.route.page == pagePlaylistFolders && c.Focused(a.folders.pinToggle)) && !a.folderPlaylistLinkHasFocus(c) && !a.friendListenOwnsSpace(c) && !a.hasLocalHotkey("Space") && !a.queueCoverHasFocus(c) && !a.queueFinderHasFocus(c) && !a.smartShuffleOwnsSpace(c) {
		// Space plays and pauses wherever the focus is, as in Music. On
		// the container around everything, it comes before a button the
		// pointer focused, which would take Space as a click; on the
		// window, it would come after.
		root.OnShortcut(0, ui.KeySpace, a.pl.TogglePlay)
		// And where nothing has the focus, as once Now Playing covers the
		// button that had it.
		c.OnShortcut(0, ui.KeySpace, a.pl.TogglePlay)
	}
	npOpen, npSettled := a.npState(c)
	a.appThemeBackdrop.sync(c.Now(), p, customTheme != nil && p.identity != nil &&
		!p.liquidGlassSelected() && !npOpen && npSettled && !c.WindowHidden() && !a.coverPreview.open &&
		appThemeBackgroundMotionAllowed(c.Preferences()))
	a.syncPortraitMinimum(npOpen)
	if npOpen && !c.WindowHidden() && a.theater() {
		// Theater skips the portrait view, so clear its width hysteresis.
		a.portraitCompact = false
	}
	a.spectrumWanted = false
	a.fogSpectrum.begin()
	a.syncFullScreen(npOpen)
	// Use one shell for the whole build. A navigation click can change the
	// route while the old sidebar is still being rendered.
	blackoutShell := a.blackoutShell()
	root.Children(func() {
		page := ui.Row(c).Fill().AlignItems(ui.Stretch)
		if (materialExpanded || a.y2kPlayerActive(w, h)) && npOpen {
			// The page is still painted under the rising player, not read
			// or clicked through that player.
			page.IgnoreInput(true).AccessHidden(true)
		}
		if a.coverPreview.open {
			page.Blur(5 * a.coverPreview.transition(c.Now(), c.Preferences().ReduceMotion))
		}
		glassStrength := float32(min(1, max(0, a.settings.GlassIntensity)))
		glassOn := glassStrength > 0 && p.identity == nil
		if p.liquidGlassSelected() {
			a.frostedAppShell(c, page, p, npOpen && npSettled)
		} else if glassOn {
			page.LinearGradient(ui.LinearGradient{Angle: 125, Stops: []ui.GradientStop{
				{Color: p.bg.Mix(p.sidebar.Mix(p.accent, 0.30), glassStrength), At: 0},
				{Color: p.bg, At: 0.55},
				{Color: p.bg.Mix(p.accent, 0.20*glassStrength), At: 1},
			}})
		}
		page.Children(func() {
			if npOpen && npSettled {
				// Covered by Now Playing: not built, which would cost each
				// of its frames as much again as the stage itself. Where
				// it is scrolled is the app's (pageScroll, navScroll,
				// trackList), so it shows again as it was.
				return
			}
			if materialShell {
				a.materialDesktopRail(c)
			} else if !blackoutShell {
				corners := sidebarHeaderCorners(p, a.settings.AppTheme)
				side := ui.Column(c).Width(a.sidebarSize()).Radius(corners.panel).Clip()
				if a.y2kActive() {
					a.y2kPanelEdge(c, side, y2kAqua)
				} else if a.chromeActive() {
					side.Background(p.sidebar)
					chromeTrim(side, corners.panel, c.Preferences().HighContrast)
				} else if a.carbonActive() {
					a.carbonSidebar(c, side)
				} else if a.pixelThemeActive() {
					a.pixelSidebar(c, side)
				} else if p.liquidGlassSelected() {
					a.frostedAppSidebarPane(c, side, p)
				} else if glassOn && !sidebarAnimating {
					material := a.liquidGlass(p.sidebar)
					material.Tint = p.sidebar.Alpha(0.46)
					side.Material(material)
				} else if sidebarAnimating || !c.Vibrancy() || customTheme != nil {
					side.Background(p.sidebar)
				}
				side.Children(func() {
					content := ui.Column(c.Key(a.settings.SidebarCollapsed)).Grow(1).MinHeight(0)
					if !c.Preferences().ReduceMotion {
						content.Transition(ui.ElementTransition{
							Animation: &ui.Animation{Duration: 120 * time.Millisecond},
							Enter:     &ui.Motion{Opacity: 0.7},
						})
					}
					content.Children(func() { a.sidebar(c) })
				})
			}
			// Keyed, so that a popover of the sidebar opening or closing
			// keeps what the page and its bars hold, their edges' fades.
			main := ui.Box(c.Key("main")).Grow(1).BorderWidth(0, 0, 0, 1).BorderColor(p.hairline)
			a.updateCollectionViewport(c, main.Bounds())
			if a.materialCompanion.width > 0 {
				main.MinWidth(0)
			}
			if p.identity != nil {
				main.BorderWidth(0, 0, 0, 0).Radius(p.identity.panelRadius).Clip()
			}
			if p.liquidGlassSelected() && glassStrength > 0 && !c.Preferences().HighContrast && !c.Preferences().ReduceTransparency {
				main.Background(p.bg.Alpha(1 - .68*glassStrength))
			} else if glassOn {
				// This surface only sits over the static app background. Keep
				// the refraction on the bars where scrolling content passes beneath.
				main.Background(p.bg.Alpha(0.66))
			} else {
				main.Background(p.bg)
				if a.y2kActive() {
					a.y2kWallpaper(c, main)
				} else if a.appThemeBackdrop.running() {
					radius := p.identity.panelRadius // Only eligible solid identities can animate.
					main.Draw(func(paint *ui.Painter, r ui.Rect) { a.appThemeBackdrop.paint(paint, r, radius) })
				}
			}
			if a.chromeActive() {
				chromeTrim(main, p.identity.panelRadius, c.Preferences().HighContrast)
			}
			main.Children(func() {
				content := ui.Box(c.Key(a.route)).Fill()
				content.Children(func() { a.content(c) })
				if !c.Preferences().ReduceMotion {
					motion := ui.Animation{Duration: 190 * time.Millisecond}
					if p.identity != nil {
						motion = p.identity.enter
					}
					content.Transition(a.collectionPageTransition(c, motion))
				}
				// The bars float over the page, which scrolls under them:
				// positioned, they paint over it.
				if blackoutShell {
					a.blackoutTop(c)
				} else if !materialShell {
					a.pageTop(c)
				}
				if !a.materialTheme() {
					a.playerBar(c)
				}
				if !materialShell && !blackoutShell {
					a.sidebarResizer(c)
				}
			})
			if a.materialCompanion.width > 0 {
				a.materialCompanionRail(c)
			}
			if materialShell {
				a.materialCommandBar(c)
			}
			if a.materialTheme() {
				a.playerBar(c)
			}
		})
		a.collectionFlightLayer(c)
		a.nowPlayingLayer(c, npOpen, npSettled)
		a.materialArtworkFlightLayer(c)
		a.playlistNameDialog(c)
		a.collectionAppearanceDialog(c)
		a.deletePlaylistDialog(c)
		a.creditsDialogView(c)
		a.coverPreviewLayer(c)
		a.quickActionsView(c)
		a.listeningConsoleView(c)
		a.lyricQuoteStudio(c)
		a.trackMomentsView(c)
		a.onboardingTourView(c)
	})
	// The main view owns the worker. Spectrum demands it directly; visible
	// Fog needs an actual accelerated paint, not merely a saved preference.
	spectrumEligible := npOpen && !c.WindowHidden() && a.pl.Playing() && !a.isRemote() && !c.Preferences().ReduceMotion
	fogWanted := a.fogSpectrum.finish(spectrumEligible)
	if !a.spectrumWanted {
		a.spectrumVisual.reset() // Fog may retain the worker without an explicit visual.
	}
	a.syncSpectrum(spectrumEligible && (a.spectrumWanted || fogWanted))
	if a.toast != "" {
		c.Toast(a.toast)
		a.toast = ""
	}
	if a.lyricsToast != "" {
		c.AddToast(ui.Toast{ID: "lyrics-nudge", Title: a.lyricsToast})
		a.lyricsToast = ""
	}
	if u := a.undo; u.undo != nil {
		c.ToastAction(u.message, l10n.T("Undo"), u.undo)
		a.undo = undoToast{}
	}
	if r := a.next; r != nil {
		a.next = nil
		a.open(*r)
		c.AnimationFrame()
	}
	if q := a.nextSearch; q != "" {
		a.nextSearch = ""
		a.search(q)
		c.AnimationFrame()
	}
	a.syncWindows()
	a.syncTranslationDemand()
}

func (a *app) shortcuts(c *ui.Context) {
	if a.tour.open || a.listeningConsole || a.lyricQuote.open || a.trackMoments.open {
		return
	}
	key := accelerator(ui.InputEvent{Mods: quickActionsMods, Key: ui.KeyK})
	if !a.visualizerOpen && a.recording == "" && !a.naming.open && !a.deleting.open && !a.coverPreview.open && !a.creditsOf.open && !a.hasLocalHotkey(key) {
		c.OnShortcut(quickActionsMods, ui.KeyK, func() {
			a.quickActions = quickActionsState{open: !a.quickActions.open}
		})
	}
	if a.quickActions.open {
		return
	}
	// The side buttons of a mouse, the keys of keyboards that have them
	// and swipes between pages, and the keys of Music.
	c.OnShortcut(0, ui.KeyBack, a.back)
	c.OnShortcut(0, ui.KeyForward, a.goForward)
	c.OnShortcut(ui.Cmd, ui.KeyBracketLeft, a.back)
	c.OnShortcut(ui.Cmd, ui.KeyBracketRight, a.goForward)
	a.zoomShortcuts(c)
	c.OnShortcut(ui.Cmd, ui.KeyK, a.focusSearch)
	c.OnShortcut(ui.Cmd, ui.KeyF, func() {
		if a.showLyricsFind(c) {
			return
		}
		if !a.nowPlaying && a.route.page == pagePlaylist && a.filterable(a.playlists[a.route.playlist]) {
			a.filterOpen = true
			a.filterBox.Focus(c)
			return
		}
		a.focusSearch()
	})
	if a.nowPlaying {
		c.OnShortcut(0, ui.KeyEscape, func() {
			if a.sleepTimer.popup {
				a.sleepTimer.popup = false
				return
			}
			if a.lyricsFind.open {
				a.lyricsFind.open = false
				a.lyricsFind.button.Focus(c)
				return
			}
			a.npEscape()
		})
		c.OnShortcut(0, ui.KeyF11, func() {
			if !a.theater() {
				a.toggleLyricsFullScreen()
			}
		})
		if a.pl.ShowsVideo() && a.mvPage() != nil {
			c.OnShortcut(0, ui.KeyF, a.toggleMVFullScreen)
			c.OnShortcut(0, ui.KeyBracketLeft, func() { a.nudgeLyrics(-lyricsNudge) })
			c.OnShortcut(0, ui.KeyBracketRight, func() { a.nudgeLyrics(lyricsNudge) })
		}
	}
}

func (a *app) focusSearch() {
	a.nowPlaying = false
	a.searchFocus = true
	if a.settings.SidebarCollapsed && !a.materialShell() {
		a.settings.SidebarCollapsed = false
		a.settings.save()
	}
	a.redraw()
}

// filterable reports whether the filter has a place in the playlist: a
// list long enough to be worth finding a song in, or one a word already
// narrows. One not yet in, as while its page loads, has nothing to
// measure.
func (a *app) filterable(pl *spotify.Playlist) bool {
	return pl != nil && (len(pl.Tracks) > filterMinTracks || a.plFilter != "")
}

// go opens a page, remembering the one before for the back button. The
// page open already is shown too, from under Now Playing.
func (a *app) open(r route) {
	a.nowPlaying = false
	if r == a.route {
		return
	}
	a.history, a.forward = append(a.history, a.route), nil
	a.show(r)
}

// pageSpot is where a page is scrolled.
type pageSpot struct {
	list   ui.ListState
	scroll ui.ScrollState
}

// leave keeps where the page is scrolled, for going back to it, and has the
// next start at its top.
func (a *app) leave() {
	if a.route.page == pageHome {
		a.folders.homeFolderRaster = homeFolderRasterCache{}
	}
	if a.route.page == pageFriends {
		a.resetFriendListenView()
	}
	if a.route.page == pageStats {
		a.statsView.receipt = listeningReceiptView{}
	}
	// A hotkey left waiting for its keys will not see its button lose the
	// focus again: the page it sat on is not built once left. Leaving a
	// page gives the recording up, and the global shortcuts, unregistered
	// while the keys were waited for, come back.
	if a.recording != "" {
		a.stopRecording()
	}
	if a.spots == nil {
		a.spots = map[route]pageSpot{}
	}
	a.spots[a.route] = pageSpot{a.trackList, a.pageScroll}
	a.trackList, a.pageScroll = ui.ListState{}, ui.ScrollState{}
	a.chosen.Clear()
	// A page left is found unfiltered, its filter closed, the next time:
	// the filter was for finding songs there and then, not a habit of
	// the page; so is the sort.
	a.plFilter = ""
	a.likedBrowser = likedShelfBrowser{}
	a.filterOpen, a.filterHadFocus = false, false
	a.plSort, a.plDesc = sortNone, false
}

// showAgain shows the page of r, one of the history, where it was left.
func (a *app) showAgain(r route) {
	a.show(r)
	if s, ok := a.spots[r]; ok {
		a.trackList, a.pageScroll = s.list, ui.ScrollState{Y: s.scroll.Y}
	}
}

// show shows the page of r.
func (a *app) show(r route) {
	a.collectionMotionRouteChange(r)
	a.leave()
	a.route = r
	switch r.page {
	case pageSettings:
		// What opening did while the settings were a window of their own:
		// reset the proxy edits; storage is measured only if the cache
		// controls are actually shown.
		a.proxyText, a.proxyErr, a.proxyTyping = a.settings.Proxy, "", false
		a.settingsTabMoved = false
		a.cacheViewMeasured = false
	case pagePlaylist:
		a.loadPlaylist(r.playlist, false)
		if m := a.collectionMotion; m != nil && m.target == r && m.library {
			a.rememberMaterialLibraryOpen(r.playlist)
		}
	case pagePlaylistAudit:
		a.playlistAudit = auditPlaylist(a.playlists[r.playlist])
	case pagePlaylistFolders:
		a.loadPlaylistFolders()
		if r.folderID != 0 {
			selected := 0
			if !a.folders.loadFailed && r.folderAccount != "" && a.folders.account == r.folderAccount {
				// A history entry stays a folder link after unpinning, but
				// can never resolve into another listener's numeric ID.
				if f := a.folders.store.folder(r.folderID); f != nil {
					selected = f.ID
				}
			}
			a.selectPlaylistFolder(selected)
		}
	case pageArtist:
		a.loadArtist(r.artist)
	case pageRecent:
		a.loadRecent()
	case pageStats:
		a.loadStats()
	case pageTrack:
		a.loadTrack(r.track)
		a.loadCredits(r.track)
	case pageBrowse:
		a.loadCategories()
	case pageCategory:
		a.loadCategory(r.category)
	case pageUser:
		a.loadUser(r.user)
	case pageSection:
		a.loadSection(r.section)
	}
}

// back goes to the page before, as the back button of a mouse does, or
// closes Now Playing, which covers the pages.
func (a *app) back() {
	if m := a.collectionMotion; m != nil && a.route == m.from && a.next != nil && *a.next == m.target {
		a.collectionMotion, a.next = nil, nil
		return
	}
	if a.nowPlaying {
		a.nowPlaying = false
		return
	}
	if len(a.history) == 0 {
		return
	}
	a.forward = append(a.forward, a.route)
	r := a.history[len(a.history)-1]
	a.history = a.history[:len(a.history)-1]
	a.showAgain(r)
}

// goForward goes to the page back left, as the forward button of a mouse
// does.
func (a *app) goForward() {
	if len(a.forward) == 0 {
		return
	}
	a.history = append(a.history, a.route)
	r := a.forward[len(a.forward)-1]
	a.forward = a.forward[:len(a.forward)-1]
	a.nowPlaying = false
	a.showAgain(r)
}

func (a *app) sidebar(c *ui.Context) {
	p := a.pal
	corners := sidebarHeaderCorners(p, a.settings.AppTheme)
	// Keep all parts of an animated sidebar in the mode this pass began
	// with, even when a button changes the setting mid-build.
	collapsed := a.settings.SidebarCollapsed
	// Under the window buttons where they sit over the sidebar, as the
	// traffic lights do; elsewhere, as close to the top as to the sides.
	const toggleHeight = 32
	top := max(float32(4), (topBar(c)-toggleHeight)/2)
	if c.TitleBar().Left > 0 || (l10n.Language() == l10n.LangAR && c.TitleBar().Right > 0) {
		top = topBar(c) + 4
	}
	// Where nothing in it takes the press, the sidebar moves the window, as
	// the title bar it reaches up into would.
	padding := float32(14)
	// The painted glass pane is inset from its hit-test column. Its
	// actual top corner, not the invisible column edge, determines the
	// clearance for the search border, glow, and disclosure hover.
	top = max(top, corners.insetY+corners.clearance)
	headerInset := max(0, corners.insetX+corners.clearance-padding)
	if collapsed {
		padding = 8
	}
	bottom := float32(14)
	if a.materialTheme() {
		// In the compact desktop shell, the footer also runs below the rail.
		bottom += playerBarHeight
	}
	column := ui.Column(c).Fill().Padding(top, padding, bottom, padding).Gap(4).DragWindow().PopoverMenu(a.sidebarMenu, a.frostedContextMenu())
	if collapsed {
		column.Bind(&a.sidebarRailBox)
	}
	column.Children(func() {
		// The search field.
		if collapsed {
			a.sidebarDisclosure(c.Key("toggle-sidebar"))
			search := l10n.T("Search")
			if a.tour.anchor(tourSearch, iconButton(c.Key("expand-search"), iconSearch, 17, p.muted, search).AlignSelf(ui.Center).FocusRing(true).Tooltip(search)).Clicked() {
				a.focusSearch()
			}
			if a.sidebarHasLibrary() {
				label := l10n.T("Search your library")
				if iconButton(c.Key("open-library"), iconQueue, 17, p.muted, label).AlignSelf(ui.Center).FocusRing(true).Tooltip(label).Clicked() {
					a.settings.SidebarCollapsed = false
					a.librarySearchOpen, a.librarySearchFocus = true, true
					a.changed()
				}
			}
		} else {
			ui.Row(c).Gap(4).AlignItems(ui.Center).Margin(0, headerInset, 14, headerInset).Children(func() {
				field := a.tour.anchor(tourSearch, ui.Row(c).Height(32).Grow(1).MinWidth(0).PaddingX(10).Gap(7).Radius(corners.control).AlignItems(ui.Center))
				focused := c.Focused(a.searchBox)
				if a.y2kActive() {
					a.y2kWindow(c, field, p.identity.raised)
					if focused {
						field.Border(1, p.accent)
					}
				} else if a.pixelThemeActive() {
					a.pixelFrame(c, field, p.bg, false)
					if focused {
						field.Border(1, p.accent)
					}
				} else if focused {
					field.Background(p.bg).Shadow(0, 0, 0, 3, p.accent.Alpha(0.25)).Border(1, p.accent.Alpha(0.6))
				} else {
					a.glassHighlight(field, p.hover)
					if a.settings.GlassIntensity <= 0 {
						field.Border(1, p.hairline)
					}
				}
				field.Children(func() {
					identityIcon(c, iconSearch).Size(14, 14).TextColor(p.muted)
					a.sidebarSearchInput(c)
				})
				a.suggest(c, field, focused)
				a.sidebarDisclosure(c.Key("toggle-sidebar"))
			})
		}

		nav := ui.Scroll(c.Key("nav")).TrackScroll(&a.navScroll).Grow(1).Margin(0, -6).Padding(0, 6).Gap(4)
		a.styleSidebarScrollbar(c, nav, padding)
		a.collectionSidebarViewport = nav.Bounds()
		nav.Children(func() {
			if a.carbonActive() {
				dest := ui.Column(c.Key("carbon-locations")).Padding(3, 4).Gap(1)
				a.carbonSheet(c, dest, p.bg, 16).Children(func() { a.browseDestinations(c) })
			} else {
				a.browseDestinations(c)
			}
			if !collapsed && a.sidebarHasLibrary() {
				a.sidebarLibraryControls(c)
			}
			a.libraryGroups(c)
		})

		if collapsed {
			a.compactUpdateBadge(c)
			if a.tour.anchor(tourSettings, iconButton(c.Key("sidebar-settings"), iconSettings, 16, p.muted, l10n.T("Settings")).AlignSelf(ui.Center)).Clicked() {
				a.openSettings()
			}
		} else {
			a.updateBadge(c)
			profile := ui.Row(c.Key("profile-bar")).MinHeight(52).Radius(11).AlignItems(ui.Center).Gap(3)
			a.glassHighlight(profile, p.hover)
			profile.Children(func() {
				ui.Column(c).Grow(1).MinWidth(0).Children(func() { a.accountRow(c) })
				if a.tour.anchor(tourSettings, iconButton(c.Key("profile-settings"), iconSettings, 17, p.text, l10n.T("Settings"))).Clicked() {
					a.openSettings()
				}
			})
		}
	})
}

func (a *app) browseDestinations(c *ui.Context) {
	a.navItem(c, iconHome, l10n.T("Made for you"), route{page: pageHome})
	a.navItem(c, iconDaily, l10n.T("Daily picks"), route{page: pageDaily})
	a.navItem(c, iconCharts, l10n.T("Charts"), route{page: pageCharts})
	a.navItem(c, iconBrowse, l10n.T("Browse"), route{page: pageBrowse})
	a.navItem(c, iconRecent, l10n.T("Recently played"), route{page: pageRecent})
	a.navItem(c, iconSpectrum, l10n.T("Listening stats"), route{page: pageStats})
	a.navItem(c, iconUser, l10n.T("Friends"), route{page: pageFriends})
	a.navItem(c, folderIcon, l10n.T("Playlist folders"), route{page: pagePlaylistFolders})
	if a.searched != "" {
		a.navItem(c, iconSearch, l10n.T("Search results"), route{page: pageSearch})
	}
	if shazam.CanRecord {
		a.navItem(c, iconListen, l10n.T("Song ID"), route{page: pageListen})
	}
}

func (a *app) libraryGroups(c *ui.Context) {
	a.sidebarGroup("mine", func() { a.myPlaylists(c, l10n.T("My playlists"), a.mine, true) })
	a.sidebarGroup("saved", func() { a.myPlaylists(c, l10n.T("Your Library"), a.saved, false) })
	a.sidebarGroup("artists", func() { a.followedArtists(c) })
}

func (a *app) navItem(c *ui.Context, icon *ui.SVG, label string, r route) {
	id := map[pageKind]string{pageDaily: "daily", pageCharts: "charts", pageBrowse: "browse", pageRecent: "recent", pageListen: "song-id"}[r.page]
	if id != "" && slices.Contains(a.settings.HiddenSidebar, id) {
		return
	}
	p := a.pal
	selected := a.route.page == r.page && !a.nowPlaying
	b := ui.ButtonBase(c.Key(label)).Height(34).PaddingX(10).Gap(10).Radius(8).AlignItems(ui.Center).Justify(ui.Start).FocusRing(false).Label(label)
	if r.page == pageHome {
		a.tour.anchor(tourLibrary, b)
	}
	if p.identity != nil {
		b.Radius(p.identity.navRadius).PaddingX(13).FocusRing(true)
	}
	wide := a.materialShell()
	if !wide && a.settings.SidebarCollapsed {
		b.PaddingX(0).Justify(ui.Center).FocusRing(true).Tooltip(label)
	}
	if a.materialTheme() {
		a.materialDestination(c, b, selected, wide)
	} else if a.carbonActive() {
		a.carbonNav(c, b, selected)
	} else if a.y2kActive() {
		b.Radius(3).MinHeight(34).FocusRing(true)
		if selected {
			b.Current(ui.CurrentPage).Border(1, p.hairline)
		}
	}
	if id != "" {
		b.PopoverMenu(func(m *ui.Menu) {
			if m.Item(l10n.T("Hide from sidebar")).Icon(a.menuIcon(iconSidebar)).Chosen() {
				a.hideSidebarItem(id)
			}
		}, a.frostedContextMenu())
	}
	bg := ui.Transparent
	switch {
	case selected:
		bg = p.press
	case b.Pressed():
		bg = p.press
	case b.Hovered():
		bg = p.hover
	}
	carbonAccent := a.carbonActive() && !c.Preferences().HighContrast
	if p.identity != nil && selected {
		bg = p.identity.selected
		if carbonAccent {
			bg = p.identity.raised
		}
	}
	if a.pixelThemeActive() {
		a.pixelNavPlate(c, b, bg, selected)
		if selected {
			b.Current(ui.CurrentPage)
		}
	} else if p.liquidGlassSelected() {
		if selected {
			b.Current(ui.CurrentPage)
		}
		a.frostedAppChoice(b, p, bg, selected)
	} else if a.chromeActive() {
		b.Background(bg)
		if selected {
			b.Current(ui.CurrentPage)
			if !c.Preferences().HighContrast {
				b.LinearGradient(chromePressedMetal)
			}
		}
		if selected || b.Hovered() || b.FocusVisible() {
			chromeTrim(b, p.identity.navRadius, c.Preferences().HighContrast)
		}
	} else if a.carbonActive() {
		// Switch the fill and its contrasting ink together.
		b.Background(bg)
	} else {
		b.Background(b.AnimateColor("bg", bg, ui.Animation{Duration: 120 * time.Millisecond}))
	}
	if p.identity == nil && selected && a.settings.GlassIntensity > 0 {
		a.glassHighlight(b, p.press.Alpha(0.45))
	} else if p.identity == nil && b.Hovered() && a.settings.GlassIntensity > 0 {
		a.glassHighlight(b, p.hover)
	}
	color, labelInk := p.text, p.text
	if selected {
		color = p.accent
		if p.identity != nil && !carbonAccent && !p.liquidGlassSelected() {
			color, labelInk = p.identity.onSelected, p.identity.onSelected
		}
	}
	b.Children(func() {
		identityIcon(c, icon).Size(17, 17).TextColor(color)
		if wide || !a.settings.SidebarCollapsed {
			text := ui.Text(c, label).FontSize(13.5).FontWeight(500).TextColor(labelInk)
			if a.materialTheme() || a.carbonActive() || a.pixelThemeActive() {
				text.SingleLine().MinWidth(0)
				if selected {
					text.FontWeight(650)
				}
			}
		}
	})
	if b.Clicked() {
		a.open(r)
	}
}

// playerBarHeight is the height of the player along the foot of the pages.
const playerBarHeight = 84

// pageGap is the room between the bar over a page and its content.
const pageGap = 12

// insets returns the room the bars over a page take at its top and its
// bottom: pages pad their content by it, and scroll under the bars.
func (a *app) insets(c *ui.Context) (top, bottom float32) {
	top = topBar(c)
	if runtime.GOOS == "darwin" {
		// The edge reaches a little below the traffic lights' strip.
		top += topEdgePad
	}
	return top, playerBarHeight
}

// topEdgePad is the room the edge over a page leaves below the strip, on
// macOS.
const topEdgePad = 6

// buttonsHeight is the height of the window buttons off macOS, which fill
// the edge over a page.
const buttonsHeight = topBarHeight + topEdgePad

// topBar returns the height of the strip along the top of the window, as
// tall as the window buttons and the room above and below them, which
// what sits in it centers on.
func topBar(c *ui.Context) float32 {
	if runtime.GOOS != "darwin" {
		// The whole edge, which the buttons fill: what sits in the strip
		// centers on their glyphs.
		return max(c.TitleBar().Height, buttonsHeight)
	}
	return max(c.TitleBar().Height, topBarHeight)
}

// topBarHeight is the least height of the strip along the top.
const topBarHeight = 40

// startMark marks where a page's content starts, first in what scrolls:
// once it has moved up, content is under the bar at the top.
func (a *app) startMark(c *ui.Context) {
	b := ui.Box(c.Key("start-mark")).Height(0).Bounds()
	if b.W > 0 {
		top, _ := a.insets(c)
		a.underTop = b.Y < top+pageGap-0.5
	}
}

// endMark marks where a page's content ends, last in what scrolls: while it
// is below the top of the player, content is under the player.
func (a *app) endMark(c *ui.Context) {
	b := ui.Box(c.Key("end-mark")).Height(0).Bounds()
	if b.W > 0 {
		_, h := c.Size()
		_, bottom := a.insets(c)
		a.underBottom = b.Y > h-bottom+0.5
	}
}

// edgeShown returns how much of a scroll edge shows over el: fully while
// content is under its bar, and none at rest, as AppKit shows its edges.
func edgeShown(el ui.Element, under bool) float32 {
	target := float32(0)
	if under {
		target = 1
	}
	return el.AnimateTo("shown", target, ui.Animation{Duration: 180 * time.Millisecond})
}

// pageTop is the strip over the top of a page, frosting what scrolls under
// it as macOS 26's hard scroll edge does: it drags the window, and holds
// the back button once there is a page to go back to.
func (a *app) pageTop(c *ui.Context) {
	top, _ := a.insets(c)
	edge := ui.Box(c.Key("top-edge")).Absolute().Top(0).Left(0).Right(0).Height(top).DragWindow()
	if a.y2kActive() {
		a.y2kPanelEdge(c, edge, y2kPink)
		a.y2kDesktopTitle(c, top)
	} else if a.pal.liquidGlassSelected() {
		a.frostedAppPane(edge, a.pal.sidebar, 18, frostedAppChrome)
	} else if a.pixelThemeActive() {
		a.pixelFrame(c, edge, a.pal.sidebar, false)
	} else if a.chromeActive() {
		edge.Background(a.pal.identity.raised)
		chromeTrim(edge, 5, c.Preferences().HighContrast)
	} else if m := a.pal.identity; m != nil {
		edge.Background(m.raised)
	} else if a.settings.GlassIntensity > 0 {
		edge.Radius(14).Material(a.liquidGlass(a.pal.sidebar))
	} else {
		edge.Material(glass.ScrollEdge{Hard: true, Background: a.pal.bg}).Opacity(edgeShown(edge, a.underTop))
	}
	if len(a.history) > 0 || len(a.forward) > 0 {
		backIcon, forwardIcon := navChevrons(c)
		offset := float32(20)
		if c.Direction() == ui.RightToLeft {
			offset = max(offset, c.TitleBar().Right+8)
		}
		ui.Row(c).Absolute().Top(0).Start(offset).Height(topBar(c)).AlignItems(ui.Center).Children(func() {
			back := iconButton(c.Key("back"), backIcon, 18, a.pal.muted, l10n.T("Back")).Disabled(len(a.history) == 0)
			if len(a.history) == 0 {
				back.Opacity(0.35)
			}
			if back.Clicked() {
				a.back()
			}
			if len(a.forward) > 0 && iconButton(c.Key("forward"), forwardIcon, 18, a.pal.muted, l10n.T("Forward")).Clicked() {
				a.goForward()
			}
		})
	}
}

func (a *app) content(c *ui.Context) {
	// Pages mark where their content is, as they scroll.
	a.underTop, a.underBottom = false, false
	// Signed out, the pages everyone's are still there, browsed as an
	// anonymous visitor: only a page that has nothing to show says to sign
	// in, and it says so itself.
	if a.profile == nil && !a.homeLoading && a.homeErr != "" && a.route.page == pageHome {
		a.signedOutPage(c)
		return
	}
	switch a.route.page {
	case pageHome:
		a.homePage(c)
	case pageDaily:
		a.dailyPage(c)
	case pageCharts:
		a.chartsPage(c)
	case pagePlaylist:
		a.playlistPage(c)
	case pagePlaylistAudit:
		a.playlistAuditPage(c)
	case pageSearch:
		a.searchPage(c)
	case pageArtist:
		a.artistPage(c)
	case pageRecent:
		a.recentPage(c)
	case pageTrack:
		a.trackPage(c)
	case pageBrowse:
		a.browsePage(c)
	case pageCategory:
		a.categoryPage(c)
	case pageUser:
		a.userPage(c)
	case pageSection:
		a.sectionPage(c)
	case pageSettings:
		a.settingsPage(c)
	case pageListen:
		a.listenPage(c)
	case pageStats:
		a.statsPage(c)
	case pageFriends:
		a.friendsPage(c)
	case pagePlaylistFolders:
		a.playlistFoldersPage(c)
	}
}

// centered shows a message, with a retry button if retry is set: what a
// page shows in place of what failed to load.
func (a *app) centered(c *ui.Context, err string, retry func()) {
	top, bottom := a.insets(c)
	if a.y2kActive() && err != "" {
		ui.Column(c).Grow(1).Padding(top, 16, bottom, 16).Center().Children(func() {
			a.y2kWindow(c, ui.Column(c.Key("notice")).MaxWidth(400).MinWidth(0).Padding(8).Gap(8), a.pal.identity.raised).Children(func() {
				a.y2kTitleBar(c.Key("notice-caption"), l10n.T("Notice"), y2kLemon, nil, nil)
				ui.Text(c, err).FontSize(13).TextColor(a.pal.text).MaxLines(5).MinWidth(0)
				if retry != nil && a.y2kCommand(c.Key("notice-retry"), l10n.T("Retry"), nil, y2kAqua, false) {
					retry()
				}
			})
		})
		return
	}
	ui.Column(c).Grow(1).Padding(top, 0, bottom, 0).Center().Gap(12).Children(func() {
		ui.Text(c, err).TextColor(a.pal.muted).FontSize(13)
		if retry != nil && motionButton(c, l10n.T("Retry")).Clicked() {
			retry()
		}
	})
}

// Loading what the pages show.

// loadHome refreshes the home feed, the daily mix and the charts in the
// background. The chips' feeds stay: one loaded before this ends would be gone
// with nothing to load it again, and its page would stay on the skeleton.
func (a *app) loadHome() {
	gen, account := a.languageGen, a.accountGen
	a.homeLoadGen++
	load := a.homeLoadGen
	current := func() bool {
		return !a.quitting && gen == a.languageGen && account == a.accountGen && load == a.homeLoadGen
	}
	a.homeLoading, a.homeErr, a.dailyErr = true, "", ""
	time.AfterFunc(35*time.Second, func() {
		a.post(func() {
			if current() && a.homeLoading {
				a.homeLoading = false
				a.homeErr = l10n.T("Could not connect to Spotify. Check your connection.")
			}
		})
	})
	go func() {
		var (
			wg     sync.WaitGroup
			charts []spotify.Playlist
			err2   error
		)
		wg.Add(1)
		go func() {
			defer wg.Done()
			charts, err2 = spotify.Charts()
		}()
		home, err1 := homeFeed("")
		a.post(func() {
			if !current() {
				return
			}
			a.homeLoading = false
			if home != nil {
				a.homeSections, a.homeShortcuts = home.Sections, home.Shortcuts
				a.sectionAll = nil
			}
			if len(a.homeSections) == 0 {
				a.homeErr = l10n.T("Could not connect to Spotify. Check your connection.")
			}
			a.keepHome()
		})
		var daily []spotify.Track
		dailyOK := err1 == nil
		if dailyOK && home != nil && home.Daily != "" {
			if pl, err := spotify.PlaylistDetail(home.Daily); err == nil {
				daily = pl.Tracks
			} else {
				log.Printf("home: daily %s: %v", home.Daily, err)
				dailyOK = false
			}
		} else if dailyOK {
			log.Printf("home: no daily mix")
		}
		wg.Wait()
		a.post(func() {
			if !current() {
				return
			}
			if err2 == nil {
				a.charts = charts
			}
			if dailyOK {
				a.daily = daily
			} else {
				a.dailyErr = l10n.T("Could not load. Please try again later.")
			}
			if err1 != nil && err2 != nil {
				log.Printf("home: %v; charts: %v", err1, err2)
				a.homeErr = l10n.T("Could not connect to Spotify. Check your connection.")
			}
			a.keepHome()
		})
	}()
}

func (a *app) loadPlaylist(id string, thenPlay bool) {
	if pl := a.playlists[id]; pl != nil {
		if thenPlay {
			a.playCollection(spotify.HomeItem{List: pl}, pl.Tracks, a.playStart(pl.Tracks))
		}
		return
	}
	if a.loadingPl[id] {
		return
	}
	a.loadingPl[id] = true
	delete(a.plErr, id)
	asked, account := time.Now(), a.accountGen
	go func() {
		pl, err := spotify.PlaylistDetail(id)
		a.post(func() {
			a.receivePlaylist(id, pl, err, thenPlay, asked)
			a.finishMaterialLibraryOpen(account, id, pl, err)
		})
	}()
}

// receivePlaylist takes the playlist id as asked for at asked.
func (a *app) receivePlaylist(id string, pl *spotify.Playlist, err error, thenPlay bool, asked time.Time) {
	delete(a.loadingPl, id)
	if err != nil {
		a.plErr[id] = l10n.T("Could not load the playlist")
		return
	}
	a.setCachedPlaylist(id, pl)
	// The playlist may have been looked up for an active Connect context.
	// An unrelated result or an old context must not replace its shortcut.
	if a.pl.Playing() && a.pl.Ready() && a.observedCollectionURI() == id {
		a.notePlayedFrom()
	}
	if id == spotify.LikedURI && a.profile != nil {
		// The liked songs as they are now: hearts went by the ones at sign
		// in, empty for songs liked elsewhere since, and for all if that
		// failed.
		ids := make([]string, len(pl.Tracks))
		for i, t := range pl.Tracks {
			ids[i] = t.ID
		}
		a.likedFrom(ids, asked)
	}
	if thenPlay {
		a.playCollection(spotify.HomeItem{List: pl}, pl.Tracks, a.playStart(pl.Tracks))
	}
}

// playStart picks the start of a list being played without selecting a track.
func (a *app) playStart(tracks []spotify.Track) int {
	if a.pl.Shuffle() {
		return randomPlayable(tracks)
	}
	return firstPlayable(tracks)
}

// shuffleSwitch is the shuffle button of a page of songs, a switch as in
// Spotify's client: it turns shuffling on or off, and the play button next
// to it plays as it says (playStart). Its label says what a click does.
func (a *app) shuffleSwitch(c *ui.Context) {
	p := a.pal
	colour, label := p.muted, l10n.T("Enable shuffle")
	if a.pl.Shuffle() {
		colour, label = p.accent, l10n.T("Disable shuffle")
	}
	if iconButton(c.Key("shuffle"), iconShuffle, 24, colour, label).Clicked() {
		a.pl.ToggleShuffle()
	}
}

func firstPlayable(tracks []spotify.Track) int {
	for i := range tracks {
		if tracks[i].Playable() {
			return i
		}
	}
	return 0
}

// randomPick chooses an index below n; a variable, so tests can fix it.
var randomPick = rand.Intn

// randomPlayable picks a playable track to start a shuffled queue from, 0
// if none of them plays. First, where nothing is shuffled from, would play
// the list's first track every time.
func randomPlayable(tracks []spotify.Track) int {
	var playable []int
	for i := range tracks {
		if tracks[i].Playable() {
			playable = append(playable, i)
		}
	}
	if len(playable) == 0 {
		return 0
	}
	return playable[randomPick(len(playable))]
}

func (a *app) search(q string) {
	q = strings.Join(strings.Fields(q), " ")
	if q == "" {
		return
	}
	if a.route.page != pageSearch {
		a.history, a.forward = append(a.history, a.route), nil
	}
	a.leave()
	a.route = route{page: pageSearch}
	a.nowPlaying = false
	a.searchHistory = rememberSearch(a.searchHistory, q)
	a.saveSearchHistory()
	startSidebarSearch(a, q)
}

// runSearch loads the results of q, wherever the listener is.
func (a *app) runSearch(q string) {
	a.searchGeneration++
	gen := a.searchGeneration
	a.searched, a.searching, a.searchErr, a.results, a.found, a.songsOpen = q, true, "", nil, nil, false
	a.foundAlbums, a.foundLists, a.foundShows = nil, nil, nil
	remaining := 3
	publish := func(update func()) {
		a.post(func() {
			if gen != a.searchGeneration || q != a.searched {
				return
			}
			update()
			remaining--
			a.searching = remaining > 0
		})
	}
	go func() {
		found, _ := spotify.SearchArtists(q, 12)
		publish(func() { a.found = found })
	}()
	go func() {
		albums, lists, shows, _ := spotify.SearchLists(q, 12)
		publish(func() { a.foundAlbums, a.foundLists, a.foundShows = albums, lists, shows })
	}()
	go func() {
		res, err := spotify.Search(q, 60)
		if alt := searchText(q); err == nil && len(res) == 0 && alt != "" && alt != strings.ToLower(q) {
			res, _ = spotify.Search(alt, 60)
		}
		ranked := rankSearchTracks(q, res)
		publish(func() {
			a.results = ranked
			if err != nil {
				a.searchErr = l10n.T("Search failed. Please try again later.")
			}
		})
	}()
}
