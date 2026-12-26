package app

import (
	"context"
	"io"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"vinyl/internal/player"
	"vinyl/internal/qtweb"
	"vinyl/internal/spotify"
)

type pageKind int

const (
	pageHome pageKind = iota
	pageDaily
	pageCharts
	pagePlaylist
	pageSearch
	pageArtist
	pageRecent
	pageTrack
	pageBrowse
	pageCategory
	pageUser
	pageSection
	pageSettings
	pageListen
	pageStats
	pageFriends
	pagePlaylistAudit
	pagePlaylistFolders
)

type route struct {
	folderID      int    // local folder deep link from Home
	folderAccount string // guards numeric IDs when accounts change
	page          pageKind
	playlist      string
	artist        string // its URI
	track         string // its ID
	category      string // its page's URI
	user          string // their username
	section       string // a home section's key (sectionKey)
}

// app is the state both windows show. Everything in it is read and changed
// on the main thread: by the views, and by goroutines through post.
type app struct {
	appearanceEditor *appearanceEditor
	appearanceScope  string
	appearanceLookup map[string]string
	tour             onboardingTour
	coverPreview     listCoverPreview
	win              *mygo.Window
	notch            *notch
	desk             *desk      // the desktop lyrics, where they can be had
	tray             *mygo.Tray // the icon in the notification area, where there is one
	art              *artCache
	pl               *player.Player
	pal              palette
	zoomRequested    float32 // last requested interface zoom, to grow only on a change
	settingsSection  settingsSection
	settingsGroup    string
	themeColorPicker themeColorPickerState
	themeColorMemo   map[string]paletteMemo
	appThemeBackdrop appThemeBackgroundMotion
	signalMemoEdit   themeColorSet
	signalMemo       signalSkin

	settingsColorOpen        bool
	settingsThemePreviewOpen bool
	settingsPreviews         [2]settingsPreviewMotion
	settingsTabMoved         bool
	friends                  friendsPanel
	playlistAudit            playlistAuditReport
	folders                  playlistFolderView
	homeLayout               homeLayoutPanel

	collectionMotion          *collectionArtworkMotion
	collectionViewport        ui.Rect
	collectionSidebarViewport ui.Rect
	collectionMotionAbort     bool

	route   route
	history []route
	forward []route // the pages gone back from, the last first to go to
	// Where each page was left. shortcut: by page, not by visit, so a page
	// in the history twice comes back where it was last left.
	spots map[route]pageSpot

	connect      *connectState
	castRegistry *spotify.SpeakerRegistry
	castWakeup   *spotify.CastWakeupClient
	castConnect  func(context.Context, *spotify.CastSpeaker) (string, error)
	mineLoading  bool
	mineAgain    bool
	mineGen      int
	mineChecked  time.Time
	mineTimer    *time.Timer

	profile                             *spotify.Profile
	mine, saved                         []spotify.Playlist // replace with setLibraryMine/setLibrarySaved
	libraryMembership                   libraryMembership
	libraryEpoch                        uint64
	followed                            []spotify.ArtistCard // the artists the listener follows
	next                                *route               // the page to open once the frame is built (goTo)
	nextSearch                          string               // a search to run once the frame is built, as goTo opens a page
	signin                              signin               // the web player's window, which signs the listener in
	accountOpen                         bool                 // the dropdown of the account row shows
	npSongMenuOpen                      bool                 // the Liquid Glass song menu in Now Playing shows
	liked                               map[string]bool      // the songs the listener likes
	liking                              map[string]*liking   // the songs liked or unliked here, by ID
	toast                               string               // a message to show once
	naming                              nameDialog           // the name of a playlist asked for
	deleting                            deleteDialog         // whether to delete a playlist, asked
	radioStarting                       string               // the radio asked for its first songs, or ""
	played                              []spotify.Track      // the songs Vinyl played, the latest first
	playedFrom                          []spotify.HomeItem   // the lists, artists and podcasts Vinyl played them from
	playingFrom                         string               // the collection that started the active queue
	queuedFrom                          *queued              // what the queue was played from, until it plays
	recentLists                         []spotify.Playlist   // what the listener played in Spotify's apps
	recentArtists                       []spotify.ArtistCard
	recentLoading                       bool
	foundAlbums, foundLists, foundShows []spotify.Playlist // the albums, playlists and podcasts a search found

	daily       []spotify.Track
	dailyErr    string
	dailySpin   spinState // the record on the daily card
	dailyBars   barState  // the bars on its play button
	charts      []spotify.Playlist
	homeErr     string
	homeLoading bool
	homeLoadGen int
	languageGen int // ignores localized responses requested before a language change

	homeShelves   map[string]*ui.ScrollState
	homeSections  []spotify.HomeSection // what the home page shows: Spotify's sections
	homeShortcuts []spotify.HomeItem    // what the listener played lately, for the grid over them
	coverWallPage int
	homeFacet     string                           // the chip chosen over the home page, "" for all
	facets        map[string][]spotify.HomeSection // the home's sections with a chip chosen, by chip
	sectionAll    map[string][]spotify.HomeItem    // all of a section's cards, by its URI
	homeTint      ui.Color                         // the color over the top of the home page

	playlists map[string]*spotify.Playlist
	loadingPl map[string]bool
	plErr     map[string]string

	artists               map[string]*spotify.ArtistPage
	loadingAr             map[string]bool
	arErr                 map[string]string
	loadingRel            map[string]bool // an artist's releases of a kind, all asked for
	discographyArtist     string
	artistPopularExpanded bool
	discographyFilter     spotify.ReleaseKind

	tracks    map[string]*spotify.TrackPage
	loadingTr map[string]bool
	trErr     map[string]string

	credits   map[string]*spotify.Credits // who made a track, by its ID
	loadingCr map[string]bool
	crErr     map[string]string
	creditsOf creditsDialog // whose credits the dialog shows

	cats      []spotify.Category               // the tiles of the browse page
	catPages  map[string]*spotify.CategoryPage // by URI
	users     map[string]*spotify.UserPage     // profiles, by username
	shelfOpen map[string]bool                  // a category's rows shown whole
	loading   map[string]bool                  // what fetch loads, by key
	loadErr   map[string]string                // why it did not, by key
	trackList ui.ListState
	// chosen are the songs of the list shown picked with Cmd- or
	// Shift-click, by chosenKey; chosenFrom is the one Shift chooses from.
	chosen     ui.Selection[string]
	chosenFrom string
	// Where the page and the sidebar are scrolled, kept while Now Playing
	// covers them, unbuilt.
	pageScroll ui.ScrollState
	navScroll  ui.ScrollState

	query            string
	searched         string
	results          []spotify.Track
	found            []spotify.ArtistCard // the artists matching the search
	songsOpen        bool                 // the search lists all its songs, not the first few
	searching        bool
	searchErr        string
	quickActions     quickActionsState
	listeningConsole bool
	searchBox        ui.Handle
	searchFocus      bool
	searchHistory    []string
	searchGeneration uint64
	suggestions      searchSuggestions
	streamDetails    map[string]spotify.TrackRowInfo
	streamRequests   []streamRequest
	streamFetching   int
	smartShuffleUI   smartShuffleControls

	likedBrowser   likedShelfBrowser
	plFilter       string    // the playlist filter as typed in its field
	filterBox      ui.Handle // the playlist filter's field, for focusing it
	filterOpen     bool      // the filter shows its field, rather than its icon
	filterHadFocus bool      // the field has had the focus since it opened
	plSort         sortKey   // how the playlist's songs are ordered
	plDesc         bool      // the sort runs from last to first
	plOrder        sortCache // the order last worked out, kept while it holds

	nowPlaying           bool
	npOpen               bool       // Now Playing as it last showed: open or not
	npChangedAt          time.Time  // when it last opened or closed
	npFrom               float32    // how far into the cover it was then (genieAmount)
	npDockCover          ui.Handle  // artwork in the main window's actual playback dock
	npHeroCover          ui.Handle  // actual artwork in the open visualizer
	npMaterialFlightArt  *ui.Bitmap // only while the sheet moves
	npMaterialFlightRect ui.Rect    // actual screen-space artwork flight for geometry proof
	npDockTrack          ui.Handle  // track button when that dock deliberately hides its artwork
	npPane               int        // paneLyrics, paneQueue, paneStage or paneMaterialCover
	npPaneTop            float32    // how far the cover beside the pane starts below its top
	portraitMinimum      bool
	portraitCompact      bool
	portraitShowing      bool
	lyricDeckLayout      bool
	portraitGlow         portraitGlowCache
	verticalPlayer       verticalPlayerSize
	lyricScroll          ui.ScrollState
	lyricGlide           lyricGlide
	lyricsFind           lyricsFindState
	lyricQuote           lyricQuoteState
	quoteExporting       bool
	sleepTimer           sleepTimerState
	trackMoments         trackMomentsState
	albumVisualizer      albumVisualizerState

	materialCompanion materialCompanionState

	lyricAt             int
	lyricTrack          string
	materialLyricLayout bool
	lyricRows           lyricRows
	lyricEstimate       lyricEstimate
	queueList           ui.ListState
	queueCovers         queueCoverState
	coverCarousel       carouselMotionState
	carouselLyrics      carouselLyricCache
	queueFinder         queueFinder
	queueAt             int // the row of the queue pane last scrolled to, -1 while it is hidden

	scrub          float64
	scrubbing      bool
	volume         float64
	localVolume    float64
	hasLocalVolume bool
	volumeOpen     bool // the volume popover of the player bar shows
	mutedFrom      float64

	// underTop and underBottom say whether the page has content under its
	// bars, which show their scroll edges then.
	underTop, underBottom bool
	barScrub              scrubState
	npScrub               scrubState
	miniScrub             scrubState
	backdropCache         backdropCache // the backdrop of Now Playing, as last painted
	spectrum              *spectrumMeter
	spectrumVisual        spectrumVisualState
	spectrumWanted        bool // current main view built an explicit Spectrum effect
	fogSpectrum           fogSpectrumDemand
	turntableAccent       ui.Color
	turntableTintEffect   coverTintEffect
	settingsQuery         string
	visualizerOpen        bool
	npViewBuilding        bool
	npViewActions         []func()
	mini                  *mygo.Window
	miniPage              int
	miniExpanded          bool
	taskbarWidget         *mygo.Window
	taskbarLyricsWindow   *mygo.Window
	taskbarLyricsStatus   string
	taskbarRegionRadius   uintptr
	taskbarSizing         bool
	taskbarScrub          scrubState
	taskbarColorOpen      bool
	taskbarRefreshTimer   *time.Timer
	taskbarPausedAt       time.Time
	taskbarTab            int
	taskbarThemeGroup     int
	taskbarSettingsGroup  string
	materialLibraryLead   materialLibraryLeadState
	sidebarViewport       float32
	sidebarWidthRendered  float32
	sidebarWidthFrom      float32
	sidebarWidthTarget    float32
	sidebarWidthStart     time.Time

	sidebarRecent      sidebarRecentState
	sidebarRecentFocus ui.Handle

	sidebarToggleBox     ui.Handle
	sidebarRailBox       ui.Handle
	librarySearchBox     ui.Handle
	sidebarToggleRestore bool
	librarySearchFocus   bool
	sidebarSizing        bool
	libraryMenuOpen      bool
	librarySearchOpen    bool
	libraryFilter        string
	libraryAdded         map[string]string
	shortcutSizing       bool
	miniQueueList        ui.ListState
	miniLyricsList       ui.ListState
	miniLyricsTrack      string
	miniLyricsAt         int
	lyricsFull           bool
	carbonScreenArtwork  carbonScreenArt
	blackoutArtwork      blackoutArtwork
	carbonLyricMotion    carbonLineMotion
	npArt                *artwork   // the cover whose colors Now Playing shows
	npCoverState         coverState // the cover of Now Playing, as it is tilted and flicked
	sig                  playerSig
	dockSig              string // what the Dock's menu was last set for
	thumbSig             string // what the taskbar preview's buttons were last set for
	thumbDark            bool   // whether the taskbar, and so its previews, is dark
	quitting             bool

	// How the music video shows (mvInCover, mvTheater, mvFullScreen), and
	// the way it showed before full screen, which leaving it goes back to.
	mvMode, mvFrom int
	mvMadeFull     bool      // the window went full screen for the video, to leave with it
	mvShown        bool      // the video filled Now Playing in the last frame
	mvMoved        bool      // the pointer moved over the video since the last frame
	mvMovedAt      time.Time // when the pointer last moved over the video
	lyricsToast    string    // how far the lyrics over a video were moved, to show
	undo           undoToast // a toast with an Undo button, to show

	hear                 hearing // the song playing, and how long it was heard, for the stats
	playsFile            string  // plays.jsonl, where the stats are kept; "" to keep none
	statsView            listeningStatsView
	albumHeard           albumHearing
	albumListenTimer     *time.Timer
	albumContextUpdating bool

	settings             settings
	proxyText            string // the proxy as typed in the settings, till it is set
	lyricsEndpointText   string
	translationLifecycle *bundledTranslationLifecycle
	translationSetup     string
	proxyErr             string          // why what was typed cannot be set
	proxyTyping          bool            // the proxy's field had the focus last frame
	recording            string          // the action whose global shortcut the settings wait for
	recFocused           bool            // and its button has had the focus since
	eqDrag               eqDrag          // the band of the equalizer's curve being dragged
	listen               listening       // the song recognition page's recording and what it found
	hotkeyErr            map[string]bool // the actions whose shortcut the system would not take
	cacheUsed            int64           // the bytes the cache of tracks takes, -1 until measured
	cacheViewMeasured    bool            // this Settings visit has requested its initial storage measurement
	cacheDirErr          string          // why the folder chosen for it was not taken
	upd                  updates         // a newer version, looked for and installed

	restored     bool   // playback picked up where it was left
	accountGen   int    // signed in or out how many times: a sign-in asked before is no one's
	savedSession string // the session as last kept
	sessionDue   bool   // a save of the session is due
	sessionTrack string // the track the session was last kept of
	homeFile     string // where what the home page shows is kept, "" to keep none
}

// playbackChanged follows what the player did to what plays.
func (a *app) playbackChanged() {
	a.keepSleepTimer()
	a.notePlayed()
	a.heardNow()
	// The app may be killed before any timer comes due: the track playing
	// is kept as it changes, so that a start made after finds it; the
	// position is kept every little while instead.
	if cur := a.pl.Current(); cur != nil && cur.ID != a.sessionTrack {
		a.sessionTrack = cur.ID
		a.saveSession()
	}
	a.keepSession()
	a.reportConnect()
	// Here, not as a window draws: with the main window hidden and the desk
	// lyrics hidden by a pause, no window draws to bring them back.
	a.syncDesk()
}

// post runs fn on the main thread and redraws both windows. Without a
// window, as in tests, it drops fn.
func (a *app) post(fn func()) {
	if a.win == nil {
		return
	}
	a.win.Update(func() {
		fn()
		// A synchronized result can arrive while the main window is minimized.
		// Create the independent strip immediately, not only on a later
		// taskbar poll. Normal placement still enforces the taskbar bounds.
		if runtime.GOOS == "windows" && a.settings.TaskbarLyrics && a.taskbarLyricsWindow == nil && a.pl != nil && a.pl.Current() != nil {
			if lines, loaded := a.pl.Lyrics(); loaded && timed(lines) {
				a.syncTaskbarWidget()
			}
		}
		a.redraw()
	})
}

func (a *app) redraw() {
	a.syncTranslationDemand()
	if a.win != nil {
		a.win.Invalidate()
		a.syncDockMenu()
		a.syncThumbBar()
	}
	if a.notch != nil && a.notch.win != nil {
		a.notch.win.Invalidate()
	}
	if a.desk != nil && a.desk.win != nil && a.settings.DeskLyrics {
		a.desk.win.Invalidate()
	}
	if a.mini != nil {
		a.mini.Invalidate()
	}
	if a.taskbarWidget != nil {
		a.taskbarWidget.Invalidate()
	}
	if a.taskbarLyricsWindow != nil {
		a.taskbarLyricsWindow.Invalidate()
	}
}

// readsTraditional reports whether the first Chinese among the listener's
// languages is written in traditional characters (zh-Hant, zh-TW, zh-HK).
// The script wins over the region: zh-Hans-TW is simplified Chinese read
// by someone whose region is Taiwan.
func readsTraditional(langs []string) bool {
	for _, l := range langs {
		if strings.HasPrefix(l, "zh") {
			if strings.Contains(l, "Hans") {
				return false
			}
			return strings.Contains(l, "Hant") || strings.Contains(l, "TW") || strings.Contains(l, "HK") || strings.Contains(l, "MO")
		}
	}
	return false
}

// shotHook, when set, drives the app to check its design.
var shotHook func(a *app)

func (a *app) showMain() {
	if a.win != nil {
		a.win.Show()
		if a.win.IsMinimized() {
			a.win.Restore()
		}
		a.win.Focus()
	}
}

// Run runs the app until it quits.
// appName is the name the app shows.
const appName = "Vynero"

// runtimeAppNames separates the public brand from the shared private storage
// and instance names. Existing users retain both normal and Preview profiles.
func runtimeAppNames(preview bool) (display, storage string) {
	if preview {
		return appName + " Preview", "SpotVerse Preview"
	}
	if ReusePreviewProfile {
		return appName, "SpotVerse Preview"
	}
	return appName, "Vinyl Lyrics"
}

func (a *app) isRemote() bool {
	if state := a.connect; state != nil && state.isRemoteActive() {
		return true
	}
	return a.pl != nil && a.pl.IsRemote()
}

func (a *app) restoreLocalVolume() {
	if a.hasLocalVolume || a.localVolume > 0 {
		a.volume = a.localVolume
	} else {
		a.volume = a.settings.Volume
		a.localVolume = a.volume
	}
	if a.connect != nil {
		a.connect.volLocal = time.Time{}
	}
	if a.pl != nil && !a.isRemote() {
		a.here(func() { a.pl.SetVolume(a.volume) })
	}
}

func (a *app) syncLocalVolume(v float64) {
	a.localVolume = v
	a.hasLocalVolume = true
	a.settings.Volume = v
}

func (a *app) setVolume(v float64) {
	a.volume = v
	if !a.isRemote() {
		a.syncLocalVolume(v)
	}
	a.pl.SetVolume(v)
}

func (a *app) syncVolumeBeforeQuit() {
	if !a.isRemote() {
		a.settings.Volume = a.volume
	} else if a.hasLocalVolume || a.localVolume > 0 {
		a.settings.Volume = a.localVolume
	}
}

// desktopMemoryLimit bounds the Go runtime's own memory without forcing
// the collector to run almost continuously when the live artwork cache,
// scene data and text atlases alone exceed the old 64 MiB allowance.
// This is a soft limit, not a reservation or an RSS cap: native GPU and
// WebView allocations are outside the Go runtime. The ordinary GOGC
// growth heuristic still collects smaller heaps before the limit, and
// an explicitly set GOMEMLIMIT always takes precedence.
const desktopMemoryLimit = 512 << 20

func configureDesktopMemoryLimit() {
	if os.Getenv("GOMEMLIMIT") == "" {
		debug.SetMemoryLimit(desktopMemoryLimit)
	}
}

func Run(translationAssets fs.FS) error {
	a := &app{
		playlists:  map[string]*spotify.Playlist{},
		loadingPl:  map[string]bool{},
		plErr:      map[string]string{},
		artists:    map[string]*spotify.ArtistPage{},
		loadingAr:  map[string]bool{},
		arErr:      map[string]string{},
		loadingRel: map[string]bool{},
		lyricAt:    -1,
		cacheUsed:  -1,
		queueAt:    -1,
	}
	// Cast discovery starts when the device picker first opens (it asks
	// macOS for the local network, which shouldn't be asked at launch).
	defer a.closeCastResources()
	defer func() {
		a.fogSpectrum.reset()
		a.syncSpectrum(false)
	}()
	// Preserve the existing profile, WebView2 sign-in and single-instance
	// lock across the display-name change. These private storage identities
	// intentionally remain unchanged; no account data is moved or copied.
	displayName, storageName := runtimeAppNames(PrivatePreview)
	mygo.App.SetName(displayName)
	mygo.App.SetStorageName(storageName)
	mygo.App.SetVersion(releaseVersion)
	// One runs: launched again, it shows the window of the one running,
	// hidden in the notification area perhaps. The scenes run beside it.
	if shotHook == nil && !mygo.App.RequestSingleInstanceLock() {
		return nil
	}
	if dir, err := mygo.App.Path(mygo.PathUserData); err == nil {
		log.SetOutput(io.MultiWriter(&logFile{path: filepath.Join(dir, "vinyl.log")}, os.Stderr))
		spotify.OpsFile = filepath.Join(dir, "queries.json")
		spotify.LoadOps()
		spotify.ClientTokenFile = filepath.Join(dir, "client-token")
	}
	log.Printf("start, pid %d", os.Getpid())
	a.translationLifecycle = &bundledTranslationLifecycle{assets: translationAssets}
	defer a.stopTranslation()
	// MyGo's updater asks GitHub with http.DefaultClient: through the
	// proxy the requests to Spotify go through.
	if t, ok := http.DefaultTransport.(*http.Transport); ok {
		t.Proxy = spotify.Proxy
	}
	// The app shows Windows what plays itself (mygo.NowPlaying): the page
	// showed it too, as a second media session of msedgewebview2.exe titled
	// Vinyl, which could take the media keys.
	os.Setenv("WEBVIEW2_ADDITIONAL_BROWSER_ARGUMENTS", strings.TrimSpace(os.Getenv("WEBVIEW2_ADDITIONAL_BROWSER_ARGUMENTS")+" --autoplay-policy=no-user-gesture-required --in-process-gpu --disable-gpu --disable-features=HardwareMediaKeyHandling,MediaSessionService"))
	configureDesktopMemoryLimit()
	mygo.App.WhenReady(func() {
		a.settings = loadSettings()
		if shotHook == nil && !a.settings.OnboardingTourCompleted {
			a.tour.begin()
		}
		a.lyricsEndpointText = a.settings.LyricsEndpoint
		if os.Getenv("MYGO_LOCALE") == "" {
			mygo.App.SetLocale(a.settings.Language)
		}
		a.settings.applyAppearance()
		// Before anything asks Spotify, or a web page loads.
		a.applyProxy()
		a.npPane = a.lyricsPaneChosen()
		a.mvMode = a.mvModeChosen()
		// Before the window: on Windows it lays out its content as it is
		// made, and the view asks the player what plays.
		a.art = newArtCache(a.post)
		if dir, err := mygo.App.Path(mygo.PathCache); err == nil {
			a.art.dir = filepath.Join(dir, "covers")
			go pruneCovers(a.art.dir, coversMax)
		}
		player.SimplifyLyrics = !readsTraditional(mygo.App.PreferredLanguages())
		a.pl = player.New(a.post)
		a.pl.SetLyricsTranslationDemand(false, false)
		a.pl.SetLyricsOptions(a.settings.lyricsOptions())
		a.pl.Leads = a.mvLead
		a.pl.Cache = newPartCache(a.settings.CacheMB, a.settings.CacheDir)
		a.pl.NewWeb = func() (*player.Web, error) {
			web, err := player.NewWeb()
			if err == nil {
				web.Cache = a.pl.Cache
			}
			return web, err
		}
		a.pl.Changed = a.playbackChanged
		a.pl.ConfirmGapless = a.confirmGapless
		a.serveScripts()
		a.applyHotkeys()
		a.played, a.playedFrom = loadPlayed()
		a.searchHistory = loadSearchHistory()
		a.volume = a.settings.Volume
		a.syncLocalVolume(a.volume)
		a.pl.SetVolume(a.volume)
		a.pl.SetRate(a.settings.PodcastRate)
		spotify.SetHighQuality(a.settings.HighQuality)
		a.applyEqualizer()
		if crossfadeHere {
			a.pl.SetCrossfade(a.settings.Crossfade)
		}
		a.win = mygo.NewWindow(mygo.WindowOptions{
			Title:         appName,
			Width:         1180,
			Height:        780,
			MinWidth:      mainWindowMinWidth,
			MinHeight:     mainWindowMinHeight,
			StateKey:      "main",
			TitleBarStyle: mygo.TitleBarHidden,
			// As tall as the edge over a page (Linux, Windows).
			TitleBarHeight: buttonsHeight,
			// Inset from the corner, within the sidebar, as macOS 26's
			// apps with a sidebar place them.
			TrafficLightPosition: &mygo.Point{X: 20, Y: 20},
			Vibrancy:             sidebarVibrancy(),
			BackgroundColor:      "light-dark(#ffffff, #141416)",
			Content:              ui.View(a.view),
		})
		a.watchLyricsWindow(a.win)
		a.win.OnHide(a.suspendMainPlaybackVisuals)
		a.win.OnMinimize(a.suspendMainPlaybackVisuals)
		// Fullscreen is an explicit action for the current session.
		if a.win.IsFullScreen() {
			a.win.SetFullScreen(false)
		}
		// Music videos play in a web view of the window, which Now Playing
		// shows where the cover goes.
		a.pl.NewVideo = func() (*player.Web, error) { return player.NewVideoWeb(a.win) }
		// Full screen left with the system's own button or keys: the video
		// shows as it did before.
		a.win.OnLeaveFullScreen(func() {
			a.lyricsFull = false
			a.post(func() {
				if a.mvMadeFull {
					a.mvMadeFull = false
					if a.mvMode == mvFullScreen {
						a.mvMode = a.mvFrom
					}
				}
			})
		})
		// What the home page and the sidebar showed last time shows at
		// once, while the app signs in and loads them again. Not before the
		// window: their covers, from disk, would load as it lays out its
		// content, before a.win is set, and post would drop them. The
		// scenes show what loads.
		if dir, err := mygo.App.Path(mygo.PathUserData); err == nil && shotHook == nil {
			a.homeFile = filepath.Join(dir, "home.json")
			a.playsFile = filepath.Join(dir, "plays.jsonl")
			a.ensureAlbumTrackingStart()
			a.restoreHome()
			a.redraw()
		}
		a.win.OnFocus(func() { a.refreshMine(time.Now()) })
		a.scheduleMine()
		a.upd = myGoUpdates(a.post, a.win)
		if PrivatePreview {
			a.upd.enabled = false
		}
		a.setMenu()
		mygo.App.OnLocaleChanged(func(string) { a.languageChanged() })
		a.boot()
		if shotHook == nil {
			a.watchUpdates()
		}
		// The notch player is macOS's, over its menu bar: elsewhere it would
		// hang at the top of the screen as a black box, and the app sits in
		// the notification area instead.
		if runtime.GOOS == "darwin" {
			a.notch = newNotch(a)
		} else {
			a.tray = a.newTray()
		}
		if deskHere {
			a.desk = newDesk(a)
		}
		if shotHook != nil {
			shotHook(a)
		}
		a.syncMiniPlayer()
		a.syncTaskbarWidget()
		if runtime.GOOS == "windows" {
			a.win.OnMove(a.dockMini)
		}
		// Closing the window hides it: music plays on, and the Dock icon
		// (macOS) or the one in the notification area brings it back.
		// Without either, nothing would bring it back, so closing it quits.
		a.win.OnClose(func(e *mygo.CloseEvent) {
			if a.quitting {
				return
			}
			e.PreventDefault()
			if !a.settings.QuitOnClose && (runtime.GOOS == "darwin" || a.tray != nil || a.mini != nil) {
				a.win.Hide()
			} else {
				mygo.App.Quit()
			}
		})
	})
	sleepWakeOff := mygo.Power.OnResume(a.sleepTimerResume)
	mygo.App.OnBeforeQuit(func(*mygo.QuitEvent) {
		a.quitting = true
		if a.taskbarRefreshTimer != nil {
			a.taskbarRefreshTimer.Stop()
			a.taskbarRefreshTimer = nil
		}
		if a.taskbarLyricsWindow != nil {
			w := a.taskbarLyricsWindow
			a.taskbarLyricsWindow = nil
			w.Close()
		}
		sleepWakeOff()
		a.cancelSleepTimer()
		a.stopTranslation()
		a.closeSignin()
		a.stopConnect()
		if a.mineTimer != nil {
			a.mineTimer.Stop()
		}
		a.syncVolumeBeforeQuit()
		a.settings.save()
		a.saveSession()
		a.finishAlbumListen()
		// The song playing counts as far as it was heard.
		if n, ok := a.hear.hear(time.Now(), nil, false); ok && a.playsFile != "" {
			if err := writePlay(a.playsFile, n); err != nil {
				log.Printf("plays: %v", err)
			}
		}
		if a.pl != nil {
			a.pl.CloseWeb()
		}
	})
	mygo.App.OnWindowAllClosed(func() {})
	mygo.App.OnActivate(func(bool) { a.showMain() })
	mygo.App.OnSecondInstance(func([]string, string) { a.showMain() })
	defer qtweb.Shutdown()
	return mygo.App.Run()
}

// sidebarVibrancy is the material behind the sidebar: macOS's. Windows'
// stays light under a dark theme, the sidebar's text unreadable on it, so
// the sidebar is painted there. So it is for the README's screenshots too:
// a capture holds only what the app paints, the material none of it, and
// the sidebar would come out black.
func sidebarVibrancy() mygo.Vibrancy {
	if runtime.GOOS == "darwin" && os.Getenv("NM_SCENE") != "readme" {
		return mygo.VibrancySidebar
	}
	return mygo.VibrancyNone
}
