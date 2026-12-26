package app

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/egoist/mygo"

	"vinyl/internal/player"
)

// settings are the listener's choices, kept in settings.json in the user
// data directory.
type settings struct {
	appearances       appearanceIndex // local-only, stored apart from account/settings JSON
	appearanceProblem bool
	// OnboardingTourCompleted persists completion or dismissal of the first-use tour.
	OnboardingTourCompleted bool `json:"onboardingTourCompleted"`

	// Language is empty to follow the system, or zh-Hans / zh-Hant / en / it / ja.
	Language             string `json:"language"`
	LyricsProvider       string `json:"lyricsProvider,omitempty"`
	LyricsLanguage       string `json:"lyricsLanguage,omitempty"`
	LyricsEndpoint       string `json:"lyricsEndpoint,omitempty"`
	LyricsEngine         string `json:"lyricsEngine,omitempty"`
	LyricsSourceLanguage string `json:"lyricsSourceLanguage,omitempty"`
	LyricsTheme          string `json:"lyricsTheme,omitempty"`
	LyricsStyle          string `json:"lyricsStyle,omitempty"`
	// Notch shows the quick player around the notch: the listener turns
	// it on.
	Notch bool `json:"notch"`
	// NotchActivity shows the cover and the music's levels beside the
	// notch while music plays, which hides the menu bar there.
	NotchActivity bool `json:"notchActivity"`
	// NotchVirtual keeps a notch of the app's own showing at the top of a
	// display without one; else it shows only while the pointer asks.
	NotchVirtual bool `json:"notchVirtual"`
	// NotchWidth is the open notch player's width in points, 0 for the
	// default (notchOpenW).
	NotchWidth float64 `json:"notchWidth,omitempty"`
	// NotchWing is how far the notch reaches out on each side as music
	// plays, in points, 0 for just enough for the cover and the levels.
	NotchWing float64 `json:"notchWing,omitempty"`
	// NotchGreeted says the notch showed itself, once, as the first song
	// played (greet).
	NotchGreeted bool `json:"notchGreeted"`
	// DeskLyrics floats the line sung over every app (desk); DeskLocked
	// lets clicks through it, but for the key that unlocks it.
	DeskLyrics     bool `json:"deskLyrics"`
	DeskTrackTitle bool `json:"deskTrackTitle,omitempty"`
	DeskLocked     bool `json:"deskLocked"`
	// DeskHidePaused hides the desk lyrics while paused and shows them
	// again as the music plays.
	DeskHidePaused bool `json:"deskHidePaused,omitempty"`
	// DeskSize is "small" or "large", empty for the middle size; DeskColor
	// the id of the color words sung take (deskColors), empty for the
	// cover's; DeskUnder what shows under the line (deskUnders), empty for
	// its translation, else the next line.
	DeskSize  string `json:"deskSize,omitempty"`
	DeskColor string `json:"deskColor,omitempty"`
	DeskUnder string `json:"deskUnder,omitempty"`
	// DeskStyle is the id of the way the desktop lyrics show the line sung
	// (deskStyles), empty for words rising and dissolving.
	DeskStyle string `json:"deskStyle,omitempty"`
	// Appearance is light, dark, or system to follow the system.
	Appearance            string                   `json:"appearance"`
	Zoom                  float64                  `json:"zoom,omitempty"` // 0 follows system text size
	CarbonFullscreen      string                   `json:"carbonFullscreen,omitempty"`
	BlackoutArtwork       int                      `json:"blackoutArtwork,omitempty"`
	CarbonHome            string                   `json:"carbonHome,omitempty"`
	AppTheme              string                   `json:"appTheme,omitempty"`
	MaterialVariant       string                   `json:"materialVariant,omitempty"` // last explicit Light/Dark renderer when another app theme is active
	IconPack              string                   `json:"iconPack,omitempty"`
	GlassIntensity        float64                  `json:"glassIntensity"`
	FixedAlbumColors      bool                     `json:"fixedAlbumColors,omitempty"`
	SidebarCollapsed      bool                     `json:"sidebarCollapsed,omitempty"`
	HiddenSidebar         []string                 `json:"hiddenSidebar,omitempty"`
	HiddenPlaylists       []string                 `json:"hiddenPlaylists,omitempty"`
	HidePlaylistDates     map[string]bool          `json:"hidePlaylistDates,omitempty"`
	DisableStats          bool                     `json:"disableStats,omitempty"`
	Friends               []friendShortcut         `json:"friends,omitempty"`
	HiddenHomeShelves     []string                 `json:"hiddenHomeShelves,omitempty"`
	HideHomeShortcuts     bool                     `json:"hideHomeShortcuts,omitempty"`
	HomeShortcutHeight    float32                  `json:"homeShortcutHeight,omitempty"`
	CoverStyle            string                   `json:"coverStyle,omitempty"`
	LyricsVisualizer      string                   `json:"lyricsVisualizer,omitempty"`
	PixelDeckColor        string                   `json:"pixelDeckColor,omitempty"`
	MiniVisible           bool                     `json:"miniVisible,omitempty"`
	MiniTop               bool                     `json:"miniTop,omitempty"`
	MiniTaskbar           bool                     `json:"miniTaskbar,omitempty"`
	TaskbarSide           string                   `json:"taskbarSide,omitempty"`
	TaskbarPosition       float64                  `json:"taskbarPosition"`
	TaskbarFullPosition   *float64                 `json:"taskbarFullPosition,omitempty"`
	TaskbarDisplay        string                   `json:"taskbarDisplay,omitempty"`
	TaskbarWidth          float64                  `json:"taskbarWidth,omitempty"`
	TaskbarRadius         *float64                 `json:"taskbarRadius,omitempty"`
	TaskbarPauseMinutes   int                      `json:"taskbarPauseMinutes,omitempty"`
	TaskbarShowFullscreen bool                     `json:"taskbarShowFullscreen,omitempty"`
	TaskbarHideIdle       bool                     `json:"taskbarHideIdle,omitempty"`
	TaskbarTheme          string                   `json:"taskbarTheme,omitempty"`
	TaskbarPalette        string                   `json:"taskbarPalette,omitempty"`
	TaskbarMode           string                   `json:"taskbarMode,omitempty"`
	TaskbarLyrics         bool                     `json:"taskbarLyrics,omitempty"`
	TaskbarLyricsPosition *float64                 `json:"taskbarLyricsPosition,omitempty"`
	TaskbarLyricsWidth    float64                  `json:"taskbarLyricsWidth,omitempty"`
	TaskbarLyricsDisplay  string                   `json:"taskbarLyricsDisplay,omitempty"`
	TaskbarColor          string                   `json:"taskbarColor,omitempty"`
	CustomThemeColor      string                   `json:"customThemeColor,omitempty"`
	ThemeColors           map[string]themeColorSet `json:"themeColors,omitempty"`
	CarbonCustomColors    *themeColorSet           `json:"carbonCustomColors,omitempty"`
	SidebarWidth          float32                  `json:"sidebarWidth,omitempty"`
	MiniCompact           bool                     `json:"miniCompact,omitempty"`
	MiniNoCover           bool                     `json:"miniNoCover,omitempty"`
	MiniTheme             string                   `json:"miniTheme,omitempty"`
	MiniLyricsUnlinked    bool                     `json:"miniLyricsUnlinked,omitempty"`
	// MyPlaylistGrid shows the listener's own and saved playlists in the
	// sidebar as a two-column grid of covers rather than a list.
	MyPlaylistGrid     bool   `json:"myPlaylistGrid"`
	SidebarLibraryView string `json:"sidebarLibraryView,omitempty"`
	SidebarLibrarySort string `json:"sidebarLibrarySort,omitempty"`
	// Smoke makes the progress bars comets trailing smoke as music plays,
	// for a few percent of a core: the listener turns it on.
	Smoke bool `json:"smoke"`
	// LyricsStage shows lyrics on the stage, Folia's style, in Now
	// Playing, rather than scrolling.
	LyricsStage bool `json:"lyricsStage"`
	// HighQuality plays tracks at the highest bitrate, 256k, where the
	// account is licensed to: Premium.
	HighQuality bool `json:"highQuality"`
	// EQ turns the equalizer on; EQGains is the gain of each of its six
	// bands, in dB.
	EQ      bool       `json:"eq"`
	EQGains [6]float64 `json:"eqGains,omitempty"`
	// Crossfade is how many seconds a song overlaps the next, 0 for none.
	Crossfade float64 `json:"crossfade,omitempty"`
	// Volume is where the volume was left, from 0 to 1.
	Volume float64 `json:"volume"`
	// PodcastRate is how fast episodes play, 0 at their own pace.
	PodcastRate float64 `json:"podcastRate,omitempty"`
	// Fog fills Now Playing's backdrop with fog of the cover's color,
	// rising and swelling with the bass: an experiment the listener turns
	// on.
	Fog      bool    `json:"fog"`
	FogSpeed float64 `json:"fogSpeed"`
	// MVFill has music videos fill Now Playing, rather than show where
	// the cover goes; and MVLyrics shows the lines sung over them then.
	MVFill   bool `json:"mvFill"`
	MVLyrics bool `json:"mvLyrics"`
	// MVLeads is how many milliseconds the listener has the music videos
	// of songs, by their IDs, run ahead of them: the lyrics follow.
	MVLeads map[string]int64 `json:"mvLeads,omitempty"`
	// MVQueue shows the queue beside music videos filling Now Playing.
	MVQueue bool `json:"mvQueue"`
	// QuitOnClose quits the app as its window closes, rather than hiding
	// it as music plays on.
	QuitOnClose bool `json:"quitOnClose"`

	// CacheMB is how many megabytes the parts of tracks kept on disk may
	// take; 0 keeps none.
	CacheMB int `json:"cacheMB"`
	// CacheDir is the folder the listener chose for them, empty for the
	// app's cache directory.
	CacheDir string `json:"cacheDir,omitempty"`

	// AutoUpdate looks for a new version on opening and twice a day.
	AutoUpdate bool `json:"autoUpdate"`

	// Proxy is the proxy the listener set, as spotify.ParseProxy reads
	// it; empty goes by the system's.
	Proxy string `json:"proxy,omitempty"`
	// Hotkeys are the global shortcuts the listener set, accelerators by
	// what they do (hotkeyActions).
	Hotkeys                  map[string]string `json:"hotkeys,omitempty"`
	GlobalSingleKeyShortcuts bool              `json:"globalSingleKeyShortcuts,omitempty"`

	HomeResume *homeResumeEntry `json:"homeResume,omitempty"`

	path         string // where they were loaded from, and are saved to
	m2mInstalled bool   // checked at startup or after explicit setup

	TaskbarLyricsBackground   string `json:"taskbarLyricsBackground,omitempty"`
	TaskbarLyricsPresentation string `json:"taskbarLyricsPresentation,omitempty"`
	TaskbarLyricsFont         string `json:"taskbarLyricsFont,omitempty"`
}

func (s settings) lyricsOptions() player.LyricsOptions {
	o := player.LyricsOptions{Provider: s.LyricsProvider, Language: s.LyricsLanguage, Endpoint: s.LyricsEndpoint}
	if s.usesM2M() {
		o.Endpoint, o.SourceLanguage = player.M2MTranslationURL, s.LyricsSourceLanguage
	}
	return o
}

func defaultSettings() settings {
	return settings{NotchActivity: true, Appearance: "system", Volume: 0.8, CacheMB: 1024, MVLyrics: true, MVQueue: true, AutoUpdate: true,
		Language: "en", LyricsLanguage: "ar", LyricsEndpoint: player.BundledTranslationURL, TaskbarPosition: 100, TaskbarWidth: 344, GlassIntensity: 1, FogSpeed: 0.45, EQ: true}
}

func settingsPath() (string, error) {
	dir, err := mygo.App.Path(mygo.PathUserData)
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "settings.json"), nil
}

// loadSettings reads the settings, or returns the defaults.
func loadSettings() settings {
	s := defaultSettings()
	s.m2mInstalled = m2mReady()
	if path, err := settingsPath(); err == nil {
		if b, err := os.ReadFile(path); err == nil {
			// An existing settings file predates the tour unless it explicitly records an unfinished tour.
			s.OnboardingTourCompleted = true
			json.Unmarshal(b, &s)
		} else if !os.IsNotExist(err) {
			// An unreadable profile is not evidence that this is a first launch.
			s.OnboardingTourCompleted = true
		}
		s.path = path
		var ae error
		s.appearances, ae = readAppearanceIndex(appearanceDir(path))
		s.appearanceProblem = ae != nil
	} else {
		s.OnboardingTourCompleted = true
	}
	s.Zoom = normalizeInterfaceZoom(s.Zoom)
	if !supportedLanguage(s.Language) {
		s.Language = "en"
	}
	if s.LyricsLanguage == "zh" && !s.usesM2M() {
		s.LyricsLanguage = "ar"
	}
	// Keep retired theme palettes on disk, but use Simple or
	// Follow app theme for a retired selection.
	if s.AppTheme == studioPaperTheme || s.AppTheme == dotMatrixTheme {
		s.AppTheme = ""
	}
	if s.MiniTheme == studioPaperTheme || s.MiniTheme == dotMatrixTheme {
		s.MiniTheme = ""
	}
	if s.CoverStyle == "sleeve" || s.CoverStyle == sleeveMode {
		s.CoverStyle = ""
	}
	if s.LyricsVisualizer == "mirror" || s.LyricsVisualizer == sleeveMode {
		s.LyricsVisualizer = ""
	}
	switch s.CoverStyle {
	case "turntable", "spectrum", "cassette":
		if s.LyricsVisualizer == "" {
			s.LyricsVisualizer = s.CoverStyle
		}
		s.CoverStyle = ""
	}
	switch s.LyricsTheme {
	case "reactive", "visualizer", "scenes":
		s.LyricsTheme = ""
	}
	if s.TaskbarTheme == "liquid" {
		s.TaskbarTheme = ""
	}
	if s.TaskbarPalette == "" {
		s.TaskbarPalette = map[string]string{"frost": "ocean", "midnight": "lavender", "pearl": "rose", "ember": "peach"}[s.TaskbarTheme]
		if s.TaskbarPalette == "" {
			s.TaskbarPalette = "cover"
		}
	}
	if s.LyricsEndpoint == "http://127.0.0.1:17865" || s.LyricsEndpoint == "http://127.0.0.1:17865/translate" {
		s.LyricsEndpoint = player.BundledTranslationURL
	}
	return s
}

// save keeps the settings where they were loaded from; defaults that were
// never loaded, as in tests, are not saved.
func (s settings) save() error {
	path := s.path
	if path == "" {
		return nil
	}
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o600)
}

// applyAppearance makes the windows light, dark, or follow the system.
func (s settings) applyAppearance() {
	if theme := selectedAppTheme(s.AppTheme); theme != nil {
		if theme.dark {
			mygo.Theme.SetSource(mygo.ThemeDark)
		} else {
			mygo.Theme.SetSource(mygo.ThemeLight)
		}
		return
	}
	switch s.Appearance {
	case "light":
		mygo.Theme.SetSource(mygo.ThemeLight)
	case "dark":
		mygo.Theme.SetSource(mygo.ThemeDark)
	default:
		mygo.Theme.SetSource(mygo.ThemeSystem)
	}
}
