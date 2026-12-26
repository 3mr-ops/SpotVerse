package app

import (
	"fmt"
	"math"
	"sync"
	"time"
	"unicode"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/glass"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
	"golang.org/x/text/unicode/bidi"

	"vinyl/internal/l10n"
	"vinyl/internal/lyrics"
	"vinyl/internal/spotify"
)

var lyricsEdgeBlur = sync.OnceValue(func() *shader.Shader {
	return shader.MustCompile(
		"package main\nfunc Fragment(dst vec4, pos vec2) vec4 { return backdropSample(pos) }",
	)
})
var white = ui.RGB(255, 255, 255)

var (
	npGlassText    = white.Alpha(0.96)
	npGlassMuted   = white.Alpha(0.62)
	npGlassHover   = white.Alpha(0.12)
	npGlassDivider = white.Alpha(0.14)
)

func nowPlayingGlass(tint ui.Color) glass.Glass {
	return glass.Glass{Style: glass.Clear, Tint: tint.Mix(ui.Hex("#101014"), 0.72).Alpha(0.45)}
}

func nowPlayingDarkTheme(iconPack string) *ui.Theme {
	theme := *ui.DarkTheme()
	theme.Font = appFont()
	theme.IconPack = iconPack
	return &theme
}

func nowPlayingPopupTheme(host *ui.Theme) *ui.Theme {
	theme := nowPlayingDarkTheme(host.IconPack)
	if host.Font != "" {
		theme.Font = host.Font
	}
	return theme
}

var npSpring = ui.Animation{Spring: ui.SpringOptions{Duration: 450 * time.Millisecond, Bounce: 0.08}}

// npSettle is how long Now Playing takes to come or go, its spring at rest.
const npSettle = 600 * time.Millisecond

// npState tracks Now Playing opening and closing, and reports whether it is
// open and whether it has come to rest, open or closed. Call it once a
// build, before the window's content.
func (a *app) npState(c *ui.Context) (open, settled bool) {
	open = a.nowPlaying && a.pl.Current() != nil
	now := c.Now()
	w, h := c.Size()
	jewel := a.jewelCaseActive(w, h)
	instant := c.Preferences().ReduceMotion && (a.materialExpandedActive(w, h) || jewel)
	if open != a.npOpen {
		a.npFrom = a.genieAmount(now)
		a.npOpen, a.npChangedAt = open, now
		if a.connect != nil {
			a.connect.open = false
		}
		a.npSongMenuOpen = false
		// A build once it is at rest: to stop painting what it covers, or
		// itself once gone.
		if !instant {
			c.After(npSettle)
		}
		// The window buttons light over its dark backdrop, and as the
		// theme over the pages (Windows).
		if a.win != nil {
			buttons := mygo.ThemeSystem
			if open {
				buttons = mygo.ThemeDark
			}
			a.win.SetWindowButtonsTheme(buttons)
		}
	}
	if jewel && instant {
		// Reduced motion ends the transition in its actual resting pose.
		a.npFrom = 1 - b2f(open)
	}
	return open, instant || now.Sub(a.npChangedAt) >= npSettle
}

// nowPlayingLayer holds Now Playing over the whole window. The implicit
// Material panel comes from the full-width dock; other views default to
// pouring out of the cover (npGenie). A web
// view does not show through an effect: with a video it rises and sinks
// instead. The layer moves itself, staying on top all the way, rather than
// leaving as an exit transition would, under the rest of the window: that
// would show it going over the sidebar's material while the page above it
// hid it at once. Its pose moves it in frames that only paint, building
// nothing.
func (a *app) nowPlayingLayer(c *ui.Context, open, settled bool) {
	a.npMaterialFlightArt = nil
	layer := ui.Box(c.Key("now-playing-layer")).Absolute().Top(0).Left(0).Right(0).Bottom(0)
	w, h := c.Size()
	materialExpanded := a.materialExpandedActive(w, h)
	jewel := a.jewelCaseActive(w, h)
	// The CD's case, hinge and printed disc travel as one layer in both
	// directions, through the same actual-dock Genie as the other decks.
	// Jewel is already gated on there being no visible native video page;
	// preferring music videos must not disable the effect on audio tracks.
	genie := (!a.pl.VideoOn() || jewel) && !materialExpanded
	pose, motion := ui.Pose{Y: 60, Fade: 1}, npSpring
	if materialExpanded {
		// Pose the same node closed, even before a track opens it. A
		// retargeting spring takes a reversal from its currently painted
		// position, without distorting or reallocating a full-screen image.
		pose, motion = ui.Pose{YPercent: 100}, materialExpandedMotion
	}
	if open || genie || jewel {
		pose = ui.Pose{}
	}
	layer.AnimatePose(pose, motion)
	if !open && settled || a.pl.Current() == nil {
		a.releaseNowPlayingOriginal()
		// Closed: nothing to paint or click. Only let the backdrop's
		// canvases go once they are no longer needed for the close transition.
		layer.Invisible()
		a.queueAt = -1
		a.mvShown = false
		a.backdropCache = backdropCache{}
		a.portraitGlow = portraitGlowCache{}
		a.portraitCompact, a.portraitShowing = false, false
		return
	}
	if !open {
		// On its way out, the window under it takes the clicks.
		layer.PassThrough()
		if materialExpanded || (genie && !a.pl.ShowsVideo()) {
			layer.IgnoreInput(true).AccessHidden(true)
		}
	}
	if genie && !settled {
		layer.Effect(npGenie{a: a, window: c})
	}
	// Keep the old base during motion. The coarse app timer can expire
	// before the spring actually rests, and a fractional moving edge blends
	// with that base even when both rectangles are nominally opaque.
	full := ui.Rect{W: w, H: h}
	mayOmitBase := materialExpanded && open && settled && !layer.Transitioning() &&
		layer.LayoutBounds() == full && layer.Bounds() == full
	layer.Children(func() { a.nowPlayingView(c, mayOmitBase) })
}

// nowPlayingView fills the window with what plays: its cover over a slow
// drift of its own colors, the controls, and lyrics that follow the song.
func (a *app) nowPlayingView(c *ui.Context, mayOmitBase bool) {
	pl := a.pl
	tr := pl.Current()
	w, h := c.Size()
	var art *artwork
	if a.jewelCaseActive(w, h) {
		art = a.jewelNowPlayingCover(c, tr, w, h, false)
	} else {
		art = a.nowPlayingCover(tr.Album.PicURL)
	}
	// The colors stay the last song's while its cover loads, rather than
	// going gray between the two.
	shown := art
	if art == nil && tr.Album.PicURL != "" {
		shown = a.npArt
	}
	a.npArt = shown
	tint := ui.RGB(120, 120, 130)
	if shown != nil && !shown.failed {
		tint = shown.tint
	}
	accent := tint.Mix(white, 0.45)
	coverTint, coverArt := tint, shown
	background := ui.Hex("#0b0b0d")
	theme := selectedAppTheme(a.settings.AppTheme)
	if (theme != nil || a.themeColorsActive()) && a.settings.LyricsTheme != "cover" {
		p := a.pal
		accent = p.accent.Mix(white, 0.35)
		background = p.sidebar.Mix(ui.Hex("#09090b"), 0.75)
		if p.identity != nil {
			// The lyrics and contrast surfaces intentionally stay dark over artwork.
			background = p.identity.nowPlaying
			accent = p.accent.Mix(white, 0.52)
		}
		tint, shown = p.accent.Mix(background, 0.57), nil
	}
	if a.settings.Fog {
		tint, shown = coverTint, coverArt
	}

	if !a.coverCarouselActive(w, h) {
		a.coverCarousel = carouselMotionState{}
	}
	root := a.nowPlayingTypography(c.Key("now-playing"), w).Absolute().Top(0).Left(0).Right(0).Bottom(0).
		Background(background).TextColor(white)
	// The pointer is over the view whenever it is in the window.
	pointerIn := root.Hovered()
	root.Children(func() {
		if a.theater() {
			a.npTheater(c, tr, art, accent)
			return
		}
		a.mvShown = false
		if a.carbonFocusActive(tr) {
			a.portraitShowing = false
			a.backdropCache = backdropCache{}
			a.carbonFocusArt(c, tr, art, w, h)
			return
		}
		a.carbonScreenArtwork = carbonScreenArt{}
		portrait := a.portraitActive(w)
		if a.portraitShowing != portrait {
			a.portraitShowing = portrait
			a.lyricAt = -2
		}
		deckLayout := !portrait && a.etchedDeckActive(w, h)
		if a.lyricDeckLayout != deckLayout {
			// Pixel Deck reflows the same lyrics in a different rack.
			// The old offset no longer identifies the current line.
			a.lyricDeckLayout, a.lyricAt = deckLayout, -2
			c.AnimationFrame() // measure the new viewport even if paused
		}
		if portrait {
			a.backdropCache = backdropCache{}
			a.nowPlayingPortrait(c, tr, coverArt, coverTint, w, h)
			return
		}
		a.portraitGlow = portraitGlowCache{}
		if deckLayout {
			deck := pixelDeckColors(a.settings.PixelDeckColor, coverTint, c.Preferences().HighContrast)
			a.backdropCache = backdropCache{}
			ui.Column(c.Key("etched-body")).Absolute().Top(0).Left(0).Right(0).Bottom(0).Background(deck.bed).Children(func() { a.nowPlayingBody(c, tr, art, coverTint, deck.ink, w, h, pointerIn) })
			return
		}
		if a.coverCarouselActive(w, h) {
			a.backdropCache = backdropCache{}
			a.coverCarouselBackdrop(c, tint, art)
			ui.Column(c.Key("carousel-body")).Absolute().Top(0).Left(0).Right(0).Bottom(0).
				Children(func() { a.nowPlayingBody(c, tr, art, tint, accent, w, h, pointerIn) })
			return
		}
		if a.jewelCaseActive(w, h) {
			a.backdropCache = backdropCache{}
			jewelTint := tint
			if a.settings.LyricsTheme == "dark" {
				jewelTint = ui.Hex("#252931")
			}
			jewelCaseBackdrop(c, jewelTint)
			ui.Column(c.Key("jewel-case-body")).Absolute().Top(0).Left(0).Right(0).Bottom(0).
				Children(func() { a.nowPlayingBody(c, tr, art, jewelTint, accent, w, h, pointerIn) })
			return
		}
		if a.materialExpandedActive(w, h) {
			a.backdropCache = backdropCache{}
			if opaque := a.materialExpandedView(c, tr, art, coverTint, w, h); mayOmitBase && opaque {
				// The square, unmasked child has the same four zero insets
				// as this root, and its fill covers the whole resting client.
				root.Background(ui.Transparent)
			}
			return
		}
		if a.materialPlayerActive(w, h) {
			a.backdropCache = backdropCache{}
			ui.Column(c.Key("material-player-body")).Absolute().Top(0).Left(0).Right(0).Bottom(0).
				Background(a.materialDeckColors(coverTint, c.Preferences().HighContrast).bed).
				Children(func() { a.nowPlayingBody(c, tr, art, coverTint, accent, w, h, pointerIn) })
			return
		}
		if a.deepGlassActive(w, h) {
			a.backdropCache = backdropCache{}
			deepGlassOpticalBackdrop(c, coverArt, coverTint)
			ui.Column(c.Key("deep-glass-body")).Absolute().Top(0).Left(0).Right(0).Bottom(0).
				Children(func() { a.nowPlayingBody(c, tr, art, coverTint, coverTint.Mix(white, .57), w, h, pointerIn) })
			return
		}
		if a.studioPaperPlayerActive(w, h) {
			a.backdropCache = backdropCache{}
			studioPaperPlayerBackground(c)
			ui.Column(c.Key("studio-paper-body")).Absolute().Top(0).Left(0).Right(0).Bottom(0).
				Children(func() { a.nowPlayingBody(c, tr, art, coverTint, accent, w, h, pointerIn) })
			return
		}
		if a.carbonPlayerActive(w, h) {
			a.backdropCache = backdropCache{}
			ui.Column(c.Key("carbon-player-body")).Absolute().Top(0).Left(0).Right(0).Bottom(0).
				Background(a.pal.identity.nowPlaying).Children(func() { a.nowPlayingBody(c, tr, art, coverTint, accent, w, h, pointerIn) })
			return
		}
		if a.y2kPlayerActive(w, h) {
			a.backdropCache = backdropCache{}
			ui.Column(c.Key("y2k-player-body")).Absolute().Top(0).Left(0).Right(0).Bottom(0).
				Background(a.pal.identity.nowPlaying).Children(func() { a.nowPlayingBody(c, tr, art, coverTint, accent, w, h, pointerIn) })
			return
		}
		if a.chromePlayerActive(w, h) {
			a.backdropCache = backdropCache{}
			ui.Column(c.Key("chrome-player-body")).Absolute().Top(0).Left(0).Right(0).Bottom(0).
				Background(a.pal.identity.nowPlaying).Children(func() { a.nowPlayingBody(c, tr, art, coverTint, accent, w, h, pointerIn) })
			return
		}
		if a.signalNowPlaying(w, h) {
			a.backdropCache = backdropCache{}
			a.signalPlayerBackdrop(c)
			ui.Column(c.Key("signal-now-playing-body")).Absolute().Top(0).Left(0).Right(0).Bottom(0).
				Children(func() { a.nowPlayingBody(c, tr, art, coverTint, accent, w, h, pointerIn) })
			return
		}
		if darkLyrics := (a.npPane == paneLyrics || a.npPane == paneStage) && a.settings.LyricsTheme == "dark"; !darkLyrics {
			if a.pal.liquidGlassSelected() && !a.settings.Fog {
				a.backdropCache = backdropCache{}
				deepGlassBackdrop(c, coverArt, coverTint)
			} else if a.pixelStandardPlayer() && !a.settings.Fog && a.settings.LyricsTheme != "cover" {
				a.backdropCache = backdropCache{}
			} else {
				a.backdrop(c, shown, tint)
			}
		}
		if a.pal.identity == nil && a.settings.GlassIntensity > 0 {
			ui.Box(c.Key("glass-pane")).Absolute().Top(0).Left(0).Right(0).Bottom(0).
				PassThrough().Radius(14).Material(a.liquidGlass(tint))
		}
		if a.immersiveArtwork(art) {
			a.nowPlayingArtworkWash(c, bitmap(art), w)
		}
		if a.npPane != paneQueue && a.lyricsVisualizerMode() == "bars" {
			a.spectrumView(c, accent, a.lyricsVisualizerMode(), true)
		}
		// Over the backdrop, which is positioned too: positioned elements
		// paint over those in the flow.
		body := ui.Column(c.Key("normal-now-playing-body")).Absolute().Top(0).Left(0).Right(0).Bottom(0)
		if !c.Preferences().ReduceMotion {
			body.Transition(ui.ElementTransition{Duration: 270 * time.Millisecond, Enter: &ui.Motion{Y: 6}})
		}
		body.Children(func() { a.nowPlayingBody(c, tr, art, tint, accent, w, h, pointerIn) })
	})
}

func (a *app) immersiveArtwork(art *artwork) bool {
	return a.npPane == paneLyrics && a.lyricsVisualizerMode() == "artwork-wash" &&
		bitmap(art) != nil && !(a.pl.ShowsVideo() && a.mvPage() != nil)
}

func artworkWashLayout(width float32) (side, inset, gap float32) {
	inset, gap = min(48, width*0.05), min(60, width*0.06)
	side = max(0, width-2*inset-gap) * 0.52
	return
}

func (a *app) nowPlayingArtworkWash(c *ui.Context, cover *ui.Bitmap, width float32) {
	side, inset, gap := artworkWashLayout(width)
	artWidth := inset + side + gap + min(86, width*0.07)
	angle := float32(90)
	if c.Direction() == ui.RightToLeft {
		angle = 270
	}
	ui.Box(c.Key("artwork-wash")).Absolute().Start(0).Top(0).Bottom(0).Width(artWidth).PassThrough().
		MaskLinearGradient(ui.LinearGradient{Angle: angle, Stops: []ui.GradientStop{
			{Color: white, At: 0},
			{Color: white, At: 0.54},
			{Color: white.Alpha(0.58), At: 0.72},
			{Color: white.Alpha(0.07), At: 0.88},
			{Color: ui.Transparent, At: 0.98},
		}}).Children(func() {
		photo := ui.Image(c, cover).Absolute().Top(0).Left(0).Right(0).Bottom(0).
			Fit(ui.Cover).Opacity(0.92).PassThrough()
		a.nowPlayingHero(c, a.pl.Current(), photo, ui.ElementTransition{})
		ui.Box(c).Absolute().Top(0).Left(0).Right(0).Bottom(0).PassThrough().
			LinearGradient(ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{
				{Color: ui.Hex("#090810").Alpha(0.42), At: 0},
				{Color: ui.Transparent, At: 0.20},
				{Color: ui.Transparent, At: 0.53},
				{Color: ui.Hex("#090810").Alpha(0.87), At: 1},
			}})
	})
}

var nowPlayingPaneTransition = ui.ElementTransition{
	Duration: 220 * time.Millisecond,
	Enter:    &ui.Motion{Y: 6},
}

func (a *app) nowPlayingBody(c *ui.Context, tr *spotify.Track, art *artwork, tint, accent ui.Color, w, h float32, pointerIn bool) {
	pl := a.pl
	if a.npPane != paneQueue {
		a.queueAt = -1
	}
	{
		// The top strip drags the window; the back button in its corner and
		// the pane tabs at its center show only while the pointer is in the
		// window.
		left := float32(20)
		if c.TitleBar().Left > 0 {
			left = c.TitleBar().Left + 8
		}
		if c.Direction() == ui.RightToLeft {
			left = max(20, c.TitleBar().Right+8)
		}
		backIcon, _ := navChevrons(c)
		right := max(12, c.TitleBar().Right+8)
		if c.Direction() == ui.RightToLeft {
			right = max(12, c.TitleBar().Left+8)
		}
		tabWidth := a.npTabWidth(c)
		wing := (w - (tabWidth*3 + 12)) / 2
		// Native caption controls are not part of the flex layout. Never
		// put tools under them, nor let optional tools move the middle tab.
		tabsBelow := wing < max(left+48, right+48)
		toolsBelow := tabsBelow || wing < right+52+176
		tabs := func() {
			ui.Row(c.Key("tabs")).Gap(6).Children(func() { a.paneTabs(c, tabWidth) })
		}
		tools := func() {
			a.lyricsFindButton(c)
			a.lyricQuoteButton(c)
			a.sleepTimerButton(c)
			a.trackMomentsButton(c)
		}
		chrome := ui.Row(c).Height(topBar(c)).Justify(ui.Center).AlignItems(ui.Center).DragWindow()
		if a.pal.liquidGlassSelected() {
			a.liquidSurface(chrome, a.pal.sidebar, 18, liquidChrome)
		}
		chrome.Children(func() {
			back := ui.Row(c.Key("close-reveal")).Absolute().Top(0).Start(left).Height(topBar(c)).AlignItems(ui.Center)
			reveal(back, pointerIn).Children(func() {
				if iconButton(c.Key("close"), backIcon, 18, white.Alpha(0.7), l10n.T("Close Now Playing")).Clicked() {
					a.nowPlaying = false
				}
			})
			if !tabsBelow {
				tabs()
			}
			if !toolsBelow {
				ui.Row(c.Key("np-header-tools")).Absolute().End(right + 46).Top(0).Height(topBar(c)).Gap(4).AlignItems(ui.Center).Children(tools)
			}
			full := ui.Row(c.Key("lyrics-fullscreen")).Absolute().Top(0).End(right).Height(topBar(c)).AlignItems(ui.Center)
			reveal(full, pointerIn || a.lyricsFull || a.win != nil && a.win.IsFullScreen()).Children(func() {
				if iconButton(c, iconFullScreen, 17, white.Alpha(0.75), l10n.T("Full screen")).Clicked() {
					a.toggleLyricsFullScreen()
				}
			})
		})
		if tabsBelow {
			ui.Row(c.Key("np-second-tabs")).Height(34).Justify(ui.Center).AlignItems(ui.Center).Children(tabs)
		}
		if toolsBelow {
			ui.Row(c.Key("np-second-tools")).Justify(ui.Center).AlignItems(ui.Center).Gap(4).Children(tools)
		}
		if a.npPane != paneQueue && !a.jewelCaseActive(w, h) {
			if status := a.lyricsTranslationNotice(); status != "" {
				ui.Text(c, l10n.T(status)).FontSize(12).TextColor(white.Alpha(0.82)).
					TextAlign(ui.Center).FillWidth().Padding(2, 20, 6, 20)
			}
		}
		if a.npPane == paneStage {
			// The stage takes the whole view: the lyrics are the show, the
			// controls a slim bar at the foot.
			ui.Column(c.Key("stage-content")).Grow(1).Transition(nowPlayingPaneTransition).Children(func() {
				a.stage(c, tr, accent)
				a.stageBar(c, tr, art, tint, accent)
			})
			return
		}

		if a.coverCarouselActive(w, h) {
			extraHeader := 33*b2f(toolsBelow) + 34*b2f(tabsBelow)
			a.coverCarouselContent(c, tr, art, tint, accent, w, h-extraHeader)
			return
		}
		if a.jewelCaseActive(w, h) {
			extraHeader := 33*b2f(toolsBelow) + 34*b2f(tabsBelow)
			a.jewelCaseContent(c, tr, art, tint, w, h-extraHeader)
			return
		}
		if a.etchedDeckActive(w, h) {
			extraHeader := 33*b2f(toolsBelow) + 34*b2f(tabsBelow)
			a.etchedDeck(c, tr, art, tint, w, h-extraHeader)
			return
		}
		if a.materialPlayerActive(w, h) {
			extraHeader := 33*b2f(toolsBelow) + 34*b2f(tabsBelow)
			a.materialPlayer(c, tr, art, tint, w, h-extraHeader)
			return
		}
		if a.deepGlassActive(w, h) {
			a.deepGlassContent(c, tr, art, tint, accent, w, h)
			return
		}
		if a.studioPaperPlayerActive(w, h) {
			a.studioPaperPlayer(c, tr, art, tint, w, h)
			return
		}
		if a.carbonPlayerActive(w, h) {
			extraHeader := 33*b2f(toolsBelow) + 34*b2f(tabsBelow)
			a.carbonPlayer(c, tr, art, tint, w, h-extraHeader)
			return
		}
		if a.y2kPlayerActive(w, h) {
			extraHeader := 33*b2f(toolsBelow) + 34*b2f(tabsBelow)
			a.y2kPlayer(c, tr, art, tint, w, h-extraHeader)
			return
		}
		if a.chromePlayerActive(w, h) {
			extraHeader := 33*b2f(toolsBelow) + 34*b2f(tabsBelow)
			a.chromePlayer(c, tr, art, tint, w, h-extraHeader)
			return
		}
		if a.signalNowPlaying(w, h) {
			a.signalPlayerContent(c, tr, art, tint, w, h)
			return
		}

		immersive, pixel := a.immersiveArtwork(art), a.pixelStandardPlayer()
		side := min(w*0.36, 440)
		inset, gap := float32(72), float32(72)
		if immersive {
			side, inset, gap = artworkWashLayout(w)
		}
		// The cover leaves room below it for the song's details and controls.
		coverSize := max(48, min(side, h-404))
		metadataTop, metadataBottom := float32(36), float32(18)
		transportTop, transportBottom := float32(14), float32(18)
		if pixel {
			coverSize = pixelStandardCoverSize(side, h)
			metadataTop, metadataBottom = 14, 11
			transportTop, transportBottom = 9, 10
		}
		ui.Row(c).Grow(1).Padding(0, inset, 44, inset).Gap(gap).AlignItems(ui.Stretch).Children(func() {
			var coverTop float32
			controls := ui.Column(c).Width(side).Justify(ui.Center).Gap(0)
			if pixel {
				// The listening hardware is one compact faceplate, not a fill
				// stretched to the height of the lyrics reader beside it.
				controls.Justify(ui.Start).PaddingTop(min(42, max(10, h*.035)))
			}
			if immersive {
				controls.Justify(ui.End).Padding(0, 4, 18, 4)
			}
			drawControls := func() {
				coverTop = ui.Box(c.Key("cover-top")).Height(0).LayoutBounds().Y
				if pl.ShowsVideo() && a.mvPage() != nil {
					a.npVideo(c, side, coverSize)
				} else if !immersive {
					if pixel {
						a.npCoverTreatment(c, tr, art, coverSize, true)
					} else {
						a.npCover(c, tr, art, coverSize)
					}
				}

				ui.Row(c).Gap(8).AlignItems(ui.Center).Margin(metadataTop, 0, metadataBottom, 0).Children(func() {
					ui.Column(c).Grow(1).Shrink(1).MinWidth(0).Gap(4).Children(func() {
						if r := pl.Radio(); r != "" {
							a.radioChip(c, r)
						}
						albumID := tr.Album.ID
						titleText := func() {
							if pixel {
								metadataText(c, tr.Name).FontSize(22).FontWeight(700).MaxLines(2)
								return
							}
							ui.Text(c, tr.Name).FontSize(22).FontWeight(700).LetterSpacing(-0.3).SingleLine()
						}
						if a.npPane == paneLyrics && albumID != "" {
							title := ui.ButtonBase(c.Key("track-album")).Label(tr.Name).AlignSelf(ui.Start).
								MaxWidthPercent(100).Cursor(ui.CursorPointer)
							if title.Hovered() {
								title.DrawOver(func(p *ui.Painter, r ui.Rect) {
									p.Fill(ui.Rect{X: r.X, Y: r.Y + r.H - 1, W: r.W, H: 1}, white, 0)
								})
							}
							title.Children(titleText)
							if title.Clicked() {
								a.nowPlaying = false
								a.goTo(route{page: pagePlaylist, playlist: albumID})
							}
						} else {
							titleText()
						}
						a.artistLinks(c.Key("by"), tr.Artists, 15, white.Alpha(0.6), white)
					})
					if pl.HasVideo() {
						a.mvButton(c)
					}
					a.likeButton(c.Key("like"), tr, 22, white.Alpha(0.7))
					more := a.nowPlayingSongMenu(c.Key("more"), tr, 22, white.Alpha(0.7), tint)
					if !pixel {
						more.Margin(0, -8, 0, 0)
					}
				})
				progress := a.trackAccent(tr, accent).Mix(white, 0.28)
				ui.Row(c).Direction(ui.LeftToRight).FillWidth().Children(func() {
					a.drawSeek(c.Key("np-scrub"), &a.npScrub, white.Alpha(0.18), progress, 16, progress, false, pixel).Grow(1)
				})
				ui.Row(c).Direction(ui.LeftToRight).Children(func() {
					ui.Text(c, clock(pl.Position())).FontSize(11).FontFeatures("tnum").TextColor(white.Alpha(0.5))
					ui.Spacer(c)
					status := "-" + clock(pl.Duration()-pl.Position())
					if pl.Loading() {
						status = l10n.T("Buffering…")
					}
					ui.Text(c, status).FontSize(11).FontFeatures("tnum").TextColor(white.Alpha(0.5))
				})
				ui.Box(c).Margin(transportTop, 0, transportBottom, 0).Children(func() {
					a.transportRow(c, white, white.Alpha(0.45), a.pal.accent, 28, false, pixel)
				})
				ui.Row(c).Justify(ui.Center).AlignItems(ui.Center).Gap(6).Children(func() {
					sliderW := float32(180)
					if a.connect != nil {
						sliderW = min(180, max(100, side-88))
					}
					if pixel {
						sliderW = pixelStandardVolumeWidth(side, a.connect != nil)
					}
					a.volumeSlider(c, white.Alpha(0.7), white.Alpha(0.18), sliderW)
					if a.connect != nil {
						a.nowPlayingConnectButton(c, tint)
					}
				})
			}
			controls.Children(func() {
				if pixel {
					card := ui.Column(c.Key("pixel-standard-faceplate")).FillWidth().Shrink(0).
						Padding(pixelStandardPanelInset).Role(ui.RoleGroup).Label(l10n.T("Now Playing"))
					a.pixelFrame(c, card, a.pal.sidebar, true).Children(drawControls)
				} else {
					drawControls()
				}
			})

			pane := ui.Column(c.Key("pane")).Grow(1).Basis(0).MinWidth(0)
			pane.Children(func() {
				// The pane starts level with the cover beside it.
				b := pane.LayoutBounds()
				if immersive {
					// The artwork extends behind the header and does not anchor the lyrics.
				} else if b.H > 0 && coverTop > 0 {
					if top := max(0, coverTop-b.Y); top != a.npPaneTop {
						a.npPaneTop = top
						c.AnimationFrame()
					}
				} else {
					c.AnimationFrame() // not laid out yet: the next frame places it
				}
				if !immersive {
					ui.Box(c).Height(a.npPaneTop)
				} else {
					ui.Box(c).Height(12)
				}
				ui.Column(c.Key(a.npPane)).Grow(1).MinHeight(0).Transition(nowPlayingPaneTransition).Children(func() {
					if a.npPane == paneLyrics {
						lyricsView := ui.Column(c.Key("lyric-window")).Grow(1).MinHeight(0)
						if a.pal.liquidGlassSelected() {
							a.liquidSurface(lyricsView.Clip(), a.pal.sidebar, 23, liquidTile)
							if immersive {
								lyricsView.Padding(18, 20, 0, 20)
							}
						} else if pixel {
							a.pixelFrame(c, lyricsView, a.pal.identity.nowPlaying, true).Clip()
						} else if immersive {
							lyricsView.Padding(18, 20, 0, 20).Radius(19).Clip().
								Material(glass.Glass{Style: glass.Regular, Tint: ui.Hex("#17131f").Alpha(0.32)})
						}
						lyricsView.Children(func() {
							a.lyricsPane(c, tr, h)
							lines, _ := a.pl.Lyrics()
							if len(lines) > 0 && !c.Preferences().HighContrast && !a.pal.liquidGlassSelected() && !pixel {
								drawLyricEdge(c, min(104, h*0.16), true)
								drawLyricEdge(c, min(166, h*0.25), false)
							}
						})
					} else if pixel {
						a.pixelFrame(c, ui.Column(c.Key("pixel-queue-readout")).Grow(1).MinHeight(0), a.pal.identity.nowPlaying, true).
							Children(func() { a.queuePane(c) })
					} else {
						a.queuePane(c)
					}
				})
			})
		})
	}
}

func drawLyricEdge(c *ui.Context, height float32, top bool) {
	edge := ui.Box(c.Key(top)).Absolute().Left(0).Right(0).Height(height).PassThrough()
	angle := float32(180)
	if top {
		edge.Top(0)
		angle = 0
	} else {
		edge.Bottom(0)
	}
	edge.Draw(func(p *ui.Painter, r ui.Rect) {
		lyricsEdgeBlur().Draw(p, r, shader.Options{BackdropBlur: 7})
	}).MaskLinearGradient(ui.LinearGradient{Angle: angle, Stops: []ui.GradientStop{
		{Color: ui.Transparent, At: 0},
		{Color: white.Alpha(0.35), At: 0.5},
		{Color: white, At: 1},
	}})
}

// reveal fades e in while the pointer is in the window, and out when it
// leaves.
func reveal(e ui.Element, shown bool) ui.Element {
	pose := ui.Pose{Fade: 1}
	if shown {
		pose = ui.Pose{}
	}
	return e.AnimatePose(pose, ui.Animation{Duration: 200 * time.Millisecond})
}

// lyricsPaneChosen is the pane of lyrics the listener chose last.
func (a *app) lyricsPaneChosen() int {
	if a.lyricsVisualizerMode() == coverCarouselMode {
		return paneLyrics
	}
	if a.settings.LyricsStage {
		return paneStage
	}
	return paneLyrics
}

// The panes of Now Playing.
const (
	paneLyrics = iota
	paneQueue
	paneStage
	paneMaterialCover
	paneCarousel
)

func (a *app) npTabWidth(c *ui.Context) float32 {
	labels := []string{lyricsName(a.pl.Current()), l10n.T("List"), l10n.T("Stage")}
	if a.lyricsVisualizerMode() == coverCarouselMode {
		labels[2] = l10n.T("Cover Carousel")
	}
	width := float32(0)
	for _, label := range labels {
		w, _ := c.MeasureText(0, ui.Span{Text: label, Size: 13, Weight: 600})
		width = max(width, w+28)
	}
	return width
}

func (a *app) paneTabs(c *ui.Context, width float32) {
	labels := []string{lyricsName(a.pl.Current()), l10n.T("List"), l10n.T("Stage")}
	if a.npPane != paneQueue {
		ui.Row(c.Key("visualizer-slot")).Absolute().Start(-39).Top(0).Bottom(0).AlignItems(ui.Center).
			Children(func() { a.visualizerSelector(c) })
	}
	if a.lyricsVisualizerMode() == coverCarouselMode {
		a.paneTab(c, paneCarousel, l10n.T("Cover Carousel"), width)
		a.paneTab(c, paneLyrics, labels[paneLyrics], width)
		a.paneTab(c, paneQueue, labels[paneQueue], width)
		return
	}
	for _, tab := range []int{paneLyrics, paneStage, paneQueue} {
		a.paneTab(c, tab, labels[tab], width)
	}
}

// stageBar is the slim bar along the foot of the stage: what plays, where
// it is, and the controls.
func (a *app) stageBar(c *ui.Context, tr *spotify.Track, art *artwork, tint, accent ui.Color) {
	a.playbackDeck(c, tr, art, tint, accent, false)
}

func (a *app) playbackDeck(c *ui.Context, tr *spotify.Track, art *artwork, tint, accent ui.Color, deck bool) {
	pl := a.pl
	ui.Column(c).FillWidth().Padding(0, 48, 28, 48).Gap(10).Children(func() {
		progress := accent.Mix(white, .28)
		if !deck {
			progress = a.trackAccent(tr, accent).Mix(white, .28)
		}
		ui.Row(c).Direction(ui.LeftToRight).FillWidth().Children(func() {
			a.scrubber(c.Key("stage-scrub"), &a.npScrub, white.Alpha(0.18), progress, 14, progress).Grow(1)
		})
		ui.Row(c).FillWidth().Gap(14).AlignItems(ui.Center).Children(func() {
			ui.Row(c).Grow(1).Basis(0).MinWidth(0).Gap(12).AlignItems(ui.Center).Children(func() {
				if bmp := bitmap(art); bmp != nil {
					cov := ui.Box(c.Key(tr.ID)).Size(44, 44)
					in := artIn(cov, bmp)
					cov.Children(func() { artImage(c, bmp, 8, in) })
				}
				ui.Column(c).Shrink(1).MinWidth(0).Gap(2).Children(func() {
					ui.Text(c, tr.Name).FontSize(14).FontWeight(700).SingleLine()
					a.artistLinks(c.Key("by"), tr.Artists, 12, white.Alpha(0.55), white)
				})
				a.likeButton(c.Key("like"), tr, 17, white.Alpha(0.6))
				a.nowPlayingSongMenu(c.Key("more"), tr, 17, white.Alpha(0.6), tint).MarginStart(-10)
			})
			a.transport(c, white, white.Alpha(0.45), a.pal.accent, 22)
			ui.Row(c).Grow(1).Basis(0).MinWidth(0).Gap(8).AlignItems(ui.Center).Justify(ui.End).Children(func() {
				a.volumeSlider(c.Key("stage-volume"), white.Alpha(0.85), white.Alpha(0.22), 64)
				if deck && a.connect != nil {
					a.nowPlayingConnectButton(c, tint)
				}
				ui.Text(c, clock(pl.Position())+" / "+clock(pl.Duration())).Direction(ui.LeftToRight).FontSize(11.5).FontFeatures("tnum").TextColor(white.Alpha(0.5))
			})
		})
	})
}

func (a *app) paneTab(c *ui.Context, i int, label string, width float32) {
	b := ui.ButtonBase(c.Key(i)).Width(width).Center().Padding(6, 14).Radius(999).FocusRing(false).Label(label)
	bg, fg := ui.Transparent, white.Alpha(0.55)
	if a.npPane == i {
		bg, fg = white.Alpha(0.14), white
	} else if b.Hovered() {
		bg = white.Alpha(0.06)
	}
	a.glassHighlight(b, b.AnimateColor("bg", bg, ui.Animation{Duration: 120 * time.Millisecond}))
	fg = b.AnimateColor("fg", fg, ui.Animation{Duration: 120 * time.Millisecond})
	b.Children(func() {
		ui.Text(c, label).FontSize(13).FontWeight(600).TextColor(fg)
	})
	if b.Clicked() {
		a.afterNowPlayingView(c, func() {
			if a.npPane != i {
				a.npSongMenuOpen = false
			}
			a.npPane = i
			if a.lyricsVisualizerMode() != coverCarouselMode && (i == paneLyrics || i == paneStage) && a.settings.LyricsStage != (i == paneStage) {
				a.settings.LyricsStage = i == paneStage
				a.settings.save()
			}
		})
	}
}

func sungWordEmphasis(pos time.Duration, word lyrics.Word, nextLine time.Duration) float32 {
	duration := max(120*time.Millisecond, word.End-word.Start)
	elapsed := pos - word.Start
	if elapsed <= duration {
		return smoothWordRamp(float32(elapsed) / float32(duration))
	}
	release := lyricWordRelease(word, nextLine)
	return 1 - smoothWordRamp(float32(elapsed-duration)/float32(release))
}

func lyricWordRelease(word lyrics.Word, nextLine time.Duration) time.Duration {
	duration := max(120*time.Millisecond, word.End-word.Start)
	normal := max(420*time.Millisecond, min(740*time.Millisecond, duration/2))
	return max(normal, nextLine-word.Start-duration-400*time.Millisecond)
}

// The slope and acceleration are zero at both ends, including where the
// growth hands over to the release at the end of the sung word.
func smoothWordRamp(t float32) float32 {
	t = clamp01(t)
	return t * t * t * (10 + t*(-15+6*t))
}

func lyricDirection(text string) ui.Direction {
	for _, r := range text {
		props, _ := bidi.LookupRune(r)
		switch props.Class() {
		case bidi.R, bidi.AL:
			return ui.RightToLeft
		case bidi.L:
			return ui.LeftToRight
		}
	}
	return ui.LeftToRight
}

func lyricTranslationAlignment(original, translation string) ui.Align {
	if lyricDirection(original) == lyricDirection(translation) {
		return ui.Start
	}
	return ui.End
}

// wordsWait schedules the word fill while it is changing. In a gap before
// the first word it waits in wall-clock time; after the last word it rests.
func wordsWait(l *lyrics.Line, pos time.Duration, rate float64) (time.Duration, bool) {
	if len(l.Words) == 0 || pos >= l.Words[len(l.Words)-1].End {
		return 0, false
	}
	return max(40*time.Millisecond, time.Duration(float64(l.Words[0].Start-pos)/rate)), true
}

func lyricWordMotion(words []lyrics.Word, pos, nextLine time.Duration, rich bool) (bool, time.Duration) {
	var next time.Duration
	for i, word := range words {
		if pos < word.Start {
			wait := word.Start - pos
			if next == 0 || wait < next {
				next = wait
			}
			continue
		}
		end := word.Start + max(50*time.Millisecond, word.End-word.Start)
		if rich {
			var releaseBefore time.Duration
			if i == len(words)-1 {
				releaseBefore = nextLine
			}
			end = word.Start + max(120*time.Millisecond, word.End-word.Start) + lyricWordRelease(word, releaseBefore)
		}
		if pos < end {
			return true, 0
		}
	}
	return false, next
}

// liveLyricWordPaint is the original live word rendering envelope. Only
// paint attributes change, not the paragraph's wrapped text or timing.
func liveLyricWordPaint(words []lyrics.Word, i int, pos, nextLine time.Duration, richSong, folio, jewel, reduced bool) ui.InlineSpanFrame {
	wd := words[i]
	lit := clamp01(float32((pos - wd.Start).Seconds() / max(.05, (wd.End-wd.Start).Seconds())))
	opacity := float32(.38 + .62*lit)
	if richSong {
		opacity = .46 + .54*smoothWordRamp(lit)
	}
	if jewel {
		if pos >= wd.Start && pos < wd.End {
			opacity = 1
		} else if pos >= wd.End {
			opacity = .86
		}
	}
	f := ui.InlineSpanFrame{Color: white.Alpha(opacity)}
	if richSong && (!folio || jewel) && !reduced {
		releaseBefore := time.Duration(0)
		if i == len(words)-1 {
			releaseBefore = nextLine
		}
		emphasis := sungWordEmphasis(pos, wd, releaseBefore)
		if emphasis > 0 {
			f.Scale = 1 + .11*emphasis
			blur := float32(12)
			if jewel {
				f.Scale = 1 + .045*emphasis
				blur = 9
			}
			f.Shadow = ui.NewTextShadow(0, 0, blur, white.Alpha(.55*emphasis))
		}
	}
	return f
}

func (a *app) lyricsPane(c *ui.Context, tr *spotify.Track, h float32) {
	a.lyricsPaneStyled(c, tr, h, false)
}

func (a *app) lyricsPaneStyled(c *ui.Context, tr *spotify.Track, h float32, folio bool) {
	a.lyricsPaneSized(c, tr, h, folio, 0)
}

func (a *app) lyricsPaneSized(c *ui.Context, tr *spotify.Track, h float32, folio bool, jewelWidth float32) {
	pl := a.pl
	lines, loaded := pl.Lyrics()
	if len(lines) == 0 {
		col := ui.Column(c).Grow(1)
		if loaded {
			col.Center()
		}
		col.Children(func() {
			if !loaded {
				lyricsSkeleton(c, npShimmer(c))
				return
			}
			label := fmt.Sprintf(l10n.T("%s unavailable"), lyricsName(tr))
			if !tr.Episode {
				label = l10n.T("Lyrics unavailable")
			}
			ui.Text(c, label).FontSize(24).FontWeight(700).TextColor(white.Alpha(0.55))
		})
		return
	}
	focused := a.settings.LyricsStyle == "focused" && !tr.Episode
	lyricSize, translationSize, activeAnchor := float32(30), float32(17), float32(0.3)
	width, _ := c.Size()
	if focused && len(lines) <= lyricsAll {
		lyricSize = min(43, max(32, width*0.03))
		translationSize = lyricSize * 0.52
		activeAnchor = 0.37
	}
	if a.npPane == paneLyrics && a.lyricsVisualizerMode() != "artwork-wash" && !tr.Episode {
		wideSize := min(54, 30+max(0, width-1200)*0.032)
		if a.lyricsFull || a.win != nil && a.win.IsFullScreen() {
			wideSize = max(wideSize, 39)
		}
		if wideSize > lyricSize {
			lyricSize, translationSize = wideSize, wideSize*0.54
		}
	}
	if a.portraitShowing {
		lyricSize, translationSize, activeAnchor = min(29, max(21, width*.064)), min(16, max(13, width*.035)), .16
	}
	if a.npPane == paneLyrics && a.lyricsVisualizerMode() == "artwork-wash" && !tr.Episode {
		lyricSize += min(4, 2+max(0, width-800)*.003)
	}
	jewel := jewelWidth > 0
	if jewel {
		lyricSize = min(36, max(23, jewelWidth*.056))
		translationSize = lyricSize * .52
		activeAnchor = .34
	}
	if lines[0].Unsynced && focused && pl.Duration() > 0 {
		lines = a.lyricEstimate.forTrack(tr.ID, lines, pl.Duration())
	}
	if lines[0].Unsynced {
		if a.lyricTrack != tr.ID {
			a.lyricTrack, a.lyricAt = tr.ID, -2
			a.lyricScroll, a.lyricGlide = ui.ScrollState{}, lyricGlide{}
		}
		ui.Scroll(c.Key("plain-lyrics")).Grow(1).TrackScroll(&a.lyricScroll).Padding(0, 8, 24, 0).Children(func() {
			ui.Column(c).FillWidth().Gap(16).Padding(10, 12).Children(func() {
				for _, line := range lines {
					ui.Text(c, line.Text).Direction(lyricDirection(line.Text)).FillWidth().TextAlign(ui.Start).FontSize(lyricSize).FontWeight(800).LineHeight(1.25).TextColor(white.Alpha(0.85))
					if line.Translation != "" {
						ui.Text(c, line.Translation).Direction(lyricDirection(line.Translation)).FillWidth().TextAlign(lyricTranslationAlignment(line.Text, line.Translation)).FontSize(translationSize).TextColor(white.Alpha(0.70))
					}
				}
			})
		})
		return
	}
	pos := pl.SongPosition()
	cur := lyrics.Index(lines, pos)
	// Redraw as the next line begins.
	if pl.Playing() && cur+1 < len(lines) {
		c.After(max(time.Millisecond, time.Duration(float64(lines[cur+1].At-pos)/pl.Rate())))
	}
	if a.lyricTrack != tr.ID {
		a.lyricTrack, a.lyricAt = tr.ID, -2
		a.lyricScroll, a.lyricGlide = ui.ScrollState{}, lyricGlide{}
	}
	lag := a.lyricGlide.step(c, &a.lyricScroll)
	richSong := focused || jewel

	scroll := ui.Scroll(c.Key("lyrics")).Grow(1).TrackScroll(&a.lyricScroll).Padding(0, 8, h*0.5, 0)
	// Long lyrics, as an episode's transcript, thousands of lines, are built
	// only about what shows, and the lines above and below make room as
	// tall as they are (lyricRows).
	lo, hi := 0, len(lines)
	var rows *lyricRows
	box := scroll.Bounds()
	if len(lines) > lyricsAll {
		rows = &a.lyricRows
		rows.fit(tr.ID, lines, box.W, lyricSize, translationSize)
		view := box.H
		if view <= 0 {
			view = h
		}
		shown := a.lyricScroll.Y + lag
		lo, hi = rows.span(shown-view, shown+2*view)
	}
	var active ui.Element
	measured := false
	// The lines, held back by how far the glide to the line sung has still
	// to go (lyricGlide).
	scroll.Children(func() {
		ui.Column(c).FillWidth().Gap(lyricGap).Translate(0, -lag).Children(func() {
			if lo > 0 {
				ui.Box(c.Key("above")).Height(rows.top(lo) - lyricGap)
			}
			for i := lo; i < hi; i++ {
				l := lines[i]
				line := ui.ButtonBase(c.Key(i)).Column().FillWidth().AlignItems(ui.Start).Padding(10, 12).Radius(12).Gap(6).FocusRing(false).Label(l.Text)
				on := i == cur
				alpha := float32(0.28)
				if !tr.Episode && cur >= 0 && i > cur+2 {
					alpha = max(0.11, 0.28-0.045*float32(i-cur-2))
				}
				if richSong && (i == cur-1 || i == cur+1) {
					alpha = 0.46
				}
				if on {
					alpha = 1
				} else if line.Hovered() {
					alpha = 0.55
				}
				if line.Hovered() {
					line.Background(white.Alpha(0.06))
				}
				scale := float32(0.94)
				if richSong {
					scale = 0.91
				}
				if folio {
					if !jewel {
						alpha = max(.64, alpha)
					}
					line.FocusRing(true)
				}
				if on || c.Preferences().ReduceMotion || folio {
					scale = 1
				}
				origin := float32(0)
				if lyricDirection(l.Text) == ui.RightToLeft {
					origin = 1
				}
				line.TransformOrigin(origin, 0.5).AnimatePose(ui.Pose{Scale: scale}, ui.Animation{Spring: ui.SpringOptions{Duration: 480 * time.Millisecond, Bounce: 0.06}, PacedFPS: activePaintFPS})
				line.Children(func() {
					if folio && on {
						ink := a.pal.accent
						if c.Preferences().HighContrast {
							ink = a.pal.text
						}
						ui.Box(c.Key("folio-active-rail")).Absolute().Start(0).Top(7).Bottom(7).Width(2).Radius(1).Background(ink).PassThrough()
					}
					// The line fades as a pose, in frames that only paint, rather
					// than building the view at the display's rate as it does.
					text := ui.Column(c).FillWidth().AlignItems(ui.Start).Gap(6)
					text.AnimatePose(ui.Pose{Fade: 1 - alpha}, ui.Animation{Duration: 380 * time.Millisecond, PacedFPS: activePaintFPS})
					text.Children(func() {
						showWords := on
						var nextLine time.Duration
						if i+1 < len(lines) {
							nextLine = lines[i+1].At
						}
						if richSong && i == cur-1 && len(l.Words) > 0 {
							last := l.Words[len(l.Words)-1]
							duration := max(120*time.Millisecond, last.End-last.Start)
							showWords = pos < last.Start+duration+lyricWordRelease(last, nextLine)
						}
						if showWords && len(l.Words) > 0 {
							// Keep the shaped paragraph and its inline word geometry.
							// Only its ink, glow and scale change with the song clock.
							reduced := c.Preferences().ReduceMotion
							paintOnly := !reduced && !tr.Episode
							paragraph := ui.RichText(c.Key("words")).Direction(lyricDirection(l.Text)).FillWidth().TextAlign(ui.Start).FontSize(lyricSize).FontWeight(800).LineHeight(1.25).LetterSpacing(-0.4)
							paragraph.Children(func() {
								for wi, wd := range l.Words {
									ink := liveLyricWordPaint(l.Words, wi, pos, nextLine, richSong, folio, jewel, reduced)
									ui.Text(c.Key(wi), wd.Text).TextColor(ink.Color)
								}
							})
							if paintOnly {
								hidden := c.WindowHidden()
								paragraph.AnimatedInlineSpans(func(p *ui.Painter, frame []ui.InlineSpanFrame) {
									at := pl.SongPosition()
									for i := range frame {
										frame[i] = liveLyricWordPaint(l.Words, i, at, nextLine, richSong, folio, jewel, false)
									}
									if !hidden && pl.Playing() && pl.Ready() && !pl.Loading() {
										moving, next := lyricWordMotion(l.Words, at, nextLine, richSong)
										if moving {
											p.AnimationFrameRate(activePaintFPS)
										} else if next > 0 {
											p.After(max(time.Millisecond, time.Duration(float64(next)/pl.Rate())))
										}
									}
								})
								// Previous focused lines return to static white text
								// at release completion even if no other view rebuilds.
								if !on && pl.Playing() {
									last := l.Words[len(l.Words)-1]
									until := last.Start + max(120*time.Millisecond, last.End-last.Start) + lyricWordRelease(last, nextLine) - pos
									if until > 0 {
										c.After(max(time.Millisecond, time.Duration(float64(until)/pl.Rate())))
									}
								}
							} else if pl.Playing() {
								if wait, ok := wordsWait(&l, pos, pl.Rate()); ok {
									c.After(wait)
								}
							}
						} else {
							lineText := ui.Text(c, l.Text).Direction(lyricDirection(l.Text)).FillWidth().TextAlign(ui.Start).FontSize(lyricSize).FontWeight(800).LineHeight(1.25).LetterSpacing(-0.4).TextColor(white)
							if jewel && on && !l.Unsynced && !c.Preferences().ReduceMotion {
								lineText.TextShadow(0, 0, 9, white.Alpha(.36))
							}
						}
						if l.Translation != "" {
							ui.Text(c, l.Translation).Direction(lyricDirection(l.Translation)).FillWidth().TextAlign(lyricTranslationAlignment(l.Text, l.Translation)).FontSize(translationSize).FontWeight(600).TextColor(white.Alpha(0.7))
						}
					})
				})
				if line.Clicked() {
					pl.Seek(l.At)
				}
				if on {
					active = line
				}
				if rows != nil && rows.measure(i, line) {
					measured = true
				}
			}
			if hi < len(lines) {
				ui.Box(c.Key("below")).Height(rows.top(len(lines)) - rows.top(hi) - lyricGap)
			}
		})
	})
	// Bring the sung line to its reading position when it changes.
	if cur != a.lyricAt {
		target := float32(0)
		if rows != nil {
			// Where the heights known put it: it may not be built yet.
			if box.H <= 0 {
				return // not laid out yet: the next frame scrolls
			}
			if cur >= 0 {
				target = rows.top(cur) - box.H*activeAnchor
			}
		} else if active.Valid() {
			// Where the glide is going, without where it still is.
			if lb := active.LayoutBounds(); lb.H > 0 && box.H > 0 {
				target = lb.Y - box.Y + a.lyricScroll.Y - box.H*activeAnchor
			} else {
				return // not laid out yet: the next frame scrolls
			}
		}
		a.lyricAt = cur
		a.lyricGlide.to(c, &a.lyricScroll, min(max(0, target), a.lyricScroll.MaxY))
	} else if measured && rows != nil && cur >= 0 && box.H > 0 && a.lyricScroll.Y == a.lyricGlide.set {
		// Measured lines above cur can differ from their guessed height
		// (e.g. under Windows font metrics or wrapped text): adjust the
		// glide target while the listener has not scrolled away.
		target := min(max(0, rows.top(cur)-box.H*activeAnchor), a.lyricScroll.MaxY)
		if math.Abs(float64(target-a.lyricGlide.target)) > 0.5 {
			a.lyricGlide.to(c, &a.lyricScroll, target)
		}
	}
}

// lyricGap is the room between two lines of the lyrics.
const lyricGap = 6

// lyricsAll is how many lines of lyrics are built all at once, as a
// song's: more, as an episode's transcript, and only those about what
// shows are, a frame of thousands taking a tenth of a second.
const lyricsAll = 150

type lyricEstimate struct {
	track    string
	duration time.Duration
	source   []lyrics.Line
	lines    []lyrics.Line
}

func (e *lyricEstimate) forTrack(id string, source []lyrics.Line, duration time.Duration) []lyrics.Line {
	if e.track == id && e.duration == duration && len(e.source) == len(source) && &e.source[0] == &source[0] {
		return e.lines
	}
	lines := make([]lyrics.Line, len(source))
	step := duration / time.Duration(len(source))
	for i, line := range source {
		line.At = time.Duration(i) * step
		line.End = time.Duration(i+1) * step
		line.Unsynced = false
		line.Words = lyrics.SpreadWords(line.Text, line.At, line.End)
		lines[i] = line
	}
	*e = lyricEstimate{track: id, duration: duration, source: source, lines: lines}
	return lines
}

// lyricRows is what long lyrics know of how tall their lines are: as laid
// out, those built so far, the others as their text would wrap. A line
// built once and left keeps the room it took, so that what shows does not
// move as lines are built and let go about it.
type lyricRows struct {
	track                     string
	width                     float32
	textSize, translationSize float32
	lines                     []lyrics.Line
	h                         []float32 // as laid out; 0 for a line never built
	guess                     []float32 // as its text would wrap; 0 until asked
}

// fit makes r track's lines', as wide as width: laid out again at another
// width, they are measured again.
func (r *lyricRows) fit(track string, lines []lyrics.Line, width, textSize, translationSize float32) {
	if r.track != track || len(r.h) != len(lines) || math.Abs(float64(r.width-width)) > 0.5 || r.textSize != textSize || r.translationSize != translationSize {
		*r = lyricRows{track: track, width: width, textSize: textSize, translationSize: translationSize, lines: lines, h: make([]float32, len(lines)), guess: make([]float32, len(lines))}
	}
	r.lines = lines
}

// height is how tall line i is: as laid out, or as its text would wrap at
// the current font size, using full-width estimates for CJK.
func (r *lyricRows) height(i int) float32 {
	if r.h[i] > 0 {
		return r.h[i]
	}
	if r.guess[i] > 0 {
		return r.guess[i]
	}
	width := float32(0)
	for _, ch := range r.lines[i].Text {
		if unicode.In(ch, unicode.Han, unicode.Hiragana, unicode.Katakana, unicode.Hangul) {
			width += r.textSize
		} else {
			width += r.textSize / 2
		}
	}
	room := max(r.width-8-24, 120)
	h := float32(math.Ceil(float64(max(width, 1)/room)))*r.textSize*1.25 + 20
	if r.lines[i].Translation != "" {
		h += 6 + r.translationSize*(22.0/17)
	}
	r.guess[i] = h
	return h
}

// top is where line i begins, from the top of the lyrics.
func (r *lyricRows) top(i int) float32 {
	y := float32(0)
	for j := range i {
		y += r.height(j) + lyricGap
	}
	return y
}

// span returns the lines from lo up to hi that are between from and to.
func (r *lyricRows) span(from, to float32) (lo, hi int) {
	y := float32(0)
	lo, hi = len(r.h), len(r.h)
	for i := range r.h {
		bottom := y + r.height(i)
		if lo == len(r.h) && bottom >= from {
			lo = i
		}
		if y > to {
			hi = i
			break
		}
		y = bottom + lyricGap
	}
	return min(lo, hi), hi
}

// measure notes how tall line i, built as e, was laid out, reporting
// whether its height changed.
func (r *lyricRows) measure(i int, e ui.Element) bool {
	b := e.LayoutBounds()
	if b.H <= 0 || math.Abs(float64(r.h[i]-b.H)) < 0.01 {
		return false
	}
	r.h[i] = b.H
	return true
}

// lyricGlide scrolls the lyrics to the line sung, as a critically damped
// spring, as ScrollTo's would. ScrollTo moves the offset in every frame,
// and MyGo builds the view again in the frame after each that moved it,
// and its spring creeps over the last pixel for half a second: with a line
// following another every second or two, most of a song. So the offset
// goes to the line at once, in one frame, and the lines are held back by
// what the glide has still to go, its lag, which settles to nothing within
// half a pixel.
type lyricGlide struct {
	on bool
	// The lag t after start: (a + b·t)·e^(−ωt), in DIPs.
	a, b  float64
	start time.Time
	// The offset it goes to, set in the next frame (pending), with the lag
	// that holds the lines back from it: the layout of the frame that
	// chose it takes the offset too, the lines built without the lag.
	target  float32
	pending bool
	set     float32 // the offset it set
}

// lyricOmega is the spring's ω: a line or two away, it comes within half a
// pixel in about 900 ms.
const lyricOmega = 9

// at returns the lag at now, and how fast it changes, in DIPs a second.
func (g *lyricGlide) at(now time.Time) (lag, v float64) {
	if !g.on {
		return 0, 0
	}
	t := now.Sub(g.start).Seconds()
	e := math.Exp(-lyricOmega * t)
	return (g.a + g.b*t) * e, (g.b - lyricOmega*(g.a+g.b*t)) * e
}

// to scrolls s to target from the next frame, gliding from where it
// shows, at the speed it went if it was on its way.
func (g *lyricGlide) to(c *ui.Context, s *ui.ScrollState, target float32) {
	now := c.Now()
	lag, v := g.at(now)
	shown := float64(s.Y) + lag
	g.target, g.pending = target, true
	g.on = !c.Preferences().ReduceMotion
	g.start, g.a = now, shown-float64(target)
	g.b = v + lyricOmega*g.a
	c.AnimationFrame()
}

// step returns the lag of the lines in this frame, and asks for the next
// while there is one. The listener scrolling stops the glide where it
// shows.
func (g *lyricGlide) step(c *ui.Context, s *ui.ScrollState) float32 {
	if g.pending {
		s.Y, g.set, g.pending = g.target, g.target, false
	}
	if !g.on {
		return 0
	}
	lag, v := g.at(c.Now())
	if s.Y != g.set {
		// The listener took over: the offset takes what showed.
		s.Y, g.on = max(0, min(s.Y+float32(lag), s.MaxY)), false
		return 0
	}
	if math.Abs(lag) < 0.5 && math.Abs(v) < 20 {
		g.on = false
		return 0
	}
	c.PacedAnimationFrame(activePaintFPS)
	return float32(lag)
}

// queuePane lists the whole queue in play order, the track playing marked
// among the others: a click plays one there, and the list stays as it is.
func (a *app) queuePane(c *ui.Context) {
	pl := a.pl
	order, at := pl.PlayOrder()
	spotifyQueue := a.spotifyOwnsUpNext()
	if spotifyQueue {
		pl.DiscardQueueMoveUndo()
	}
	q, f := pl.Queue(), &a.queueFinder
	if at < 0 || at+1 >= len(order) {
		f.clear()
	}
	w, h := c.Size()
	jewelQueue := a.jewelCaseActive(w, h)
	materialQueue := !jewelQueue && (a.materialTheme() || a.lyricsVisualizerMode() == materialDeckMode)
	queueTile, activeTile := white.Alpha(.05), white.Alpha(.12)

	if materialQueue {
		deck := a.materialDeckColors(ui.Hex("#33446A"), c.Preferences().HighContrast)
		activeTile = deck.primary.Mix(deck.bed, .69)
		queueTile = activeTile.Alpha(.27)
		ui.Column(c.Key("material-queue-tools")).FillWidth().Padding(3, 8).Radius(19).Background(queueTile).
			Children(func() { a.queueCoverToggle(c, q, order, at) })
	} else {
		a.queueCoverToggle(c, q, order, at)
	}
	// The toolbar can turn off Smart Shuffle and remove suggestions
	// immediately. Rows must use a consistent snapshot after that action.
	order, at = pl.PlayOrder()
	q = pl.Queue()
	if a.queueCovers.open {
		if spotifyQueue {
			drawUpNextSection(c, l10n.T("Spotify Connect queue"), white.Alpha(.75))
		}
		a.drawQueueCoverStrip(c, pl.Queue(), order, at)
		return
	}
	// Opened, it shows the track playing at its top; after, it follows it
	// as little as keeps it in view.
	if at >= 0 && at != a.queueAt {
		if a.queueAt < 0 {
			a.queueList.ScrollTo(at, ui.Start)
		} else {
			a.queueList.ScrollIntoView(at)
		}
		a.queueAt = at
	}
	if f.highlight && !f.located.stillAt(q, order, at) {
		f.highlight, f.pending = false, false
	}
	if f.pending {
		a.queueList.ScrollTo(f.located.row, ui.Center)
		f.pending = false
	}
	if spotifyQueue {
		drawUpNextSection(c, l10n.T("Spotify Connect queue"), white.Alpha(0.75))
	} else if pl.CanUndoQueueMove() {
		ui.Row(c.Key("queue-undo")).FillWidth().Justify(ui.End).Padding(3, 10).Children(func() {
			if motionButton(c.Key("undo"), l10n.T("Undo last queue move")).Clicked() && !a.spotifyOwnsUpNext() {
				pl.UndoQueueMove()
			}
		})
	}
	a.queueList.Key = func(row int) any { return order[row] }
	// Dragged, rows of what is to come move; the song playing and those
	// played stay.
	a.queueList.Reorder = nil
	if !spotifyQueue {
		a.queueList.Reorder = func(rows []int, to int) {
			if !a.spotifyOwnsUpNext() {
				pl.MoveInQueue(rows, to)
			}
		}
	}
	ui.List(c.Key("queue"), &a.queueList, len(order), func(r int) {
		i := order[r]
		tr := &q[i]
		playing := r == at
		label := ""
		if !spotifyQueue {
			label = upNextSection(pl.QueueSourceAt, order, at, r)
		}
		upNextRow(c.Key(i), label, white.Alpha(0.75), func() {
			row := ui.ButtonBase(c.Key(i)).Height(58).PaddingX(10).Gap(14).Radius(12).AlignItems(ui.Center).FocusRing(false).Label(tr.Name).
				PopoverMenu(func(m *ui.Menu) {
					if !a.spotifyOwnsUpNext() {
						if r > at+1 && m.Item(l10n.T("Move up")).Icon(a.menuIcon(iconMoveUp)).Chosen() {
							pl.MoveInQueue([]int{r}, r-1)
						}
						if r > at && r+1 < len(order) && m.Item(l10n.T("Move down")).Icon(a.menuIcon(iconMoveDown)).Chosen() {
							pl.MoveInQueue([]int{r}, r+2)
						}
						if r > at+1 || r > at && r+1 < len(order) {
							m.Separator()
						}
					}
					a.songItems(tr, "")(m)
				}, a.frostedContextMenu())
			if materialQueue {
				row.Radius(18).FocusRing(true).Background(queueTile)
			} else if jewelQueue {
				// Glass case queue: compact covers, actual ordinal and a
				// fine separating rule rather than nested opaque tiles.
				row.Height(54).PaddingX(5).Gap(8).Radius(5).FocusRing(true).
					DrawOver(func(p *ui.Painter, r ui.Rect) {
						p.Fill(ui.Rect{X: r.X + 8, Y: r.Y + r.H - .65, W: max(0, r.W-16), H: .65}, white.Alpha(.12), 0)
					})
			}
			switch {
			case playing:
				row.Background(activeTile)
			case f.highlight && f.located.row == r:
				row.Background(activeTile).Border(1, white.Alpha(.52))
			case row.Hovered():
				if materialQueue {
					row.Background(queueTile.Mix(white.Alpha(.32), .25))
				} else {
					row.Background(white.Alpha(0.08))
				}
			}
			if !tr.Playable() {
				row.Opacity(0.4)
			}
			row.Children(func() {
				if jewelQueue {
					ui.Text(c, fmt.Sprint(r+1)).Width(25).Shrink(0).FontSize(11).FontWeight(650).FontFeatures("tnum").TextColor(white.Alpha(.65)).TextAlign(ui.Center)
				}
				a.cover(c, tr.Album.PicURL, 96, 42, 7)
				ui.Column(c).Grow(1).MinWidth(0).Gap(3).Children(func() {
					ui.Text(c, tr.Name).FontSize(14).FontWeight(600).SingleLine()
					ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
						if tr.Video {
							ui.Text(c, mvName(tr)).FontSize(9).FontWeight(800).TextColor(white.Alpha(0.6)).Padding(0, 4).Radius(3).Border(1, white.Alpha(0.35))
						}
						a.artistLinks(c, tr.Artists, 12.5, white.Alpha(0.62), white)
						if jewelQueue && tr.Album.Name != "" {
							ui.Text(c, "·").FontSize(11).TextColor(white.Alpha(.5))
							metadataText(c.Key("queue-album"), tr.Album.Name).FontSize(11).TextColor(white.Alpha(.55)).Grow(1).MinWidth(0).SingleLine()
						}
					})
				})
				if at >= 0 && r == at+1 && label == "" {
					ui.Text(c, l10n.T("Up next")).FontSize(10.5).FontWeight(700).TextColor(white.Alpha(0.85)).Padding(2, 7).Radius(5).Background(white.Alpha(0.14))
				}
				ui.Text(c, clock(tr.Length())).FontSize(12).FontFeatures("tnum").TextColor(white.Alpha(0.4))
			})
			if row.Clicked() && tr.Playable() && !playing {
				pl.Jump(i)
			}
		})
	}).Grow(1).Padding(8, 14, 40, 0).Gap(2) // the right, the scrollbar's: it does not cover the rows
}

func (a *app) lyricsTranslationNotice() string {
	if a.pl == nil || a.pl.Current() == nil || a.pl.Current().Episode || !a.translationEnabled() || a.pl.HasLyricsTranslation() {
		return ""
	}
	if a.translationSetup != "" && managedTranslationEndpoint(a.settings.lyricsOptions().Endpoint) {
		return a.translationSetup
	}
	return a.pl.LyricsTranslationStatus()
}

func (a *app) translationEnabled() bool {
	if a.settings.LyricsLanguage == "zh" {
		return a.settings.usesM2M()
	}
	switch a.settings.LyricsLanguage {
	case "", "off":
		return false
	default:
		return true
	}
}
