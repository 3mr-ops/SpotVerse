package app

import "github.com/egoist/mygo/ui"

// Instrument's engraved silhouettes extend the original 44 controls. Broad
// facets and transparent openings keep the landmarks readable in one ink at
// small sizes. Directional marks use physical axes: the caller chooses their
// semantic placement; the glyphs themselves never mirror with locale.
func instrumentEngraving(path string) *ui.SVG {
	return fillIcon(`<path fill-rule="evenodd" d="` + path + `"/>`)
}

var instrumentExtraGlyphs = map[IconID]*ui.SVG{
	// Routing and security states keep the original controls' meanings.
	iconIDSmartShuffle:      instrumentEngraving(`M2 5H6L10 9L8 11L5 8H2Z M2 17H5L12 10L14 12L7 20H2Z M13 16L15 14L18 17V14H20L23 18L20 22H18V20Z M17 1H20V4H23V7H20V10H17V7H14V4H17Z`),
	iconIDLock:              instrumentEngraving(`M8 2H16L19 5V10H21V22H3V10H5V5Z M8 6V10H16V6L14 4H10Z M10 14V18H14V14Z`),
	iconIDUnlock:            instrumentEngraving(`M3 11H21V22H3Z M10 15V19H14V15Z M5 11V6L8 2H14L18 6V8H14V7L13 6H9L8 7V11Z`),
	iconIDDown:              instrumentEngraving(`M3 7H7L12 12L17 7H21V10L13 18H11L3 10Z`),
	iconIDListen:            instrumentEngraving(`M2 10H5V14H2Z M7 12L9 5H11L14 16L16 9H22V12H18L16 20H13L10 10L9 15H7Z`),
	iconIDHeadset:           instrumentEngraving(`M7 3H17L22 8V19L20 22H15V12H19V9L16 6H8L5 9V12H9V22H4L2 19V8Z`),
	// User actions and window controls use positive, bevel-cut silhouettes.
	iconIDTrash:             instrumentEngraving(`M4 6H7L9 3H15L17 6H20L22 8V9H2V8Z M4 11H20L18 22H6Z M8 13L9 19H11V13Z M13 13V19H15L16 13Z`),
	iconIDThumb:             instrumentEngraving(`M3 9H7V22H3Z M9 9L12 4V2H15L17 4V9H21L23 11L20 20L18 22H9Z`),
	iconIDComment:           instrumentEngraving(`M5 3H19L22 6V16L19 19H10L4 22V18L2 16V6Z M6 9V13H9V9Z M11 9V13H14V9Z M16 9V13H19V9Z`),
	iconIDExpand:            instrumentEngraving(`M14 2H22V10H19V7L13 13L11 11L17 5H14Z M10 22H2V14H5V17L11 11L13 13L7 19H10Z`),
	iconIDShrink:            instrumentEngraving(`M3 2L8 7V4H11V11H4V8H6L1 4Z M21 22L16 17V20H13V13H20V16H18L23 20Z`),
	iconIDMinus:             instrumentEngraving(`M3 11L5 9H21V13L19 15H3Z`),
	iconIDUpDown:            instrumentEngraving(`M11 3H13L21 11H16L12 7L8 11H3Z M3 13H8L12 17L16 13H21L13 21H11Z`),
	iconIDSignOut:           instrumentEngraving(`M3 2H12V5H6V19H12V22H3Z M9 10H16V6H18L23 11V13L18 18H16V14H9Z`),
	iconIDTablet:            instrumentEngraving(`M6 2H18L20 4V20L18 22H6L4 20V4Z M7 5V16H17V5Z M10 18V20H14V18Z`),
	// Devices and media modes have their own distinct apertures.
	iconIDTV:                instrumentEngraving(`M4 3H20L22 5V16L20 18H14V20H18V22H6V20H10V18H2V5Z M5 6V15H19V6Z M8 8H16V10H8Z`),
	iconIDCoverMode:         instrumentEngraving(`M4 2H20L22 4V20L20 22H4L2 20V4Z M5 5V18L9 13L12 16L16 10L19 14V5Z M7 7H10V10H7Z`),
	iconIDTurntableMode:     instrumentEngraving(`M4 3H20L22 5V19L20 21H2V5Z M5 8V16L8 19H12L15 16V8L12 5H8Z M17 7V12L15 14L17 16L20 13V7Z M9 10H11V14H9Z`),
	iconIDCassetteMode:      instrumentEngraving(`M4 4H20L22 6V18L20 20H4L2 18V6Z M5 8V12H19V8Z M7 14L5 17H19L17 14Z M8 9H10V11H8Z M14 9H16V11H14Z`),
	iconIDRecordMode:        instrumentEngraving(`M8 2H16L22 8V16L16 22H8L2 16V8Z M8 5L5 8V11H8V9L10 7H13V5Z M10 10V14H14V10Z M16 13V15L14 17H11V19H16L19 16V13Z`),
	iconIDDiscMode:          instrumentEngraving(`M8 2H16L22 8V16L16 22H8L2 16V8Z M10 10V14H14V10Z M15 6L18 9L19 7L17 5Z M5 17L7 19L9 18L6 15Z`),
	iconIDCopy:              instrumentEngraving(`M3 2H15V5H6V16H3Z M9 7H19L22 10V22H9Z M12 10V19H19V11L18 10Z`),
	iconIDLink:              instrumentEngraving(`M13 3H19L22 6V10L17 15H13V12H16L19 9V7L18 6H14L11 9H7Z M11 9V12H8L5 15V17L6 18H10L13 15H17L11 21H5L2 18V14L7 9Z M9 13L13 9L15 11L11 15Z`),
	iconIDMoveUp:            instrumentEngraving(`M10 21H14V11H20V9L13 2H11L4 9V11H10Z`),
	iconIDMoveDown:          instrumentEngraving(`M10 3H14V13H20V15L13 22H11L4 15V13H10Z`),
	iconIDEdit:              instrumentEngraving(`M4 14L15 3H18L22 7V10L11 21H3Z M6 16L5.5 18.5H8L9 17Z M14 7L17 10L19 8L16 5Z`),
	// Left/right and up/down are physical pairs; the caller owns direction.
	iconIDSidebarArrowLeft:  instrumentEngraving(`M15 5H20V8H16L11 12L16 16H20V19H15L7 13V11Z M3 5H6V19H3Z`),
	iconIDSidebarArrowRight: instrumentEngraving(`M9 5H4V8H8L13 12L8 16H4V19H9L17 13V11Z M21 5H18V19H21Z`),
	iconIDSidebarRecentDown: instrumentEngraving(`M3 4H21V7H3Z M5 10H9L12 13L15 10H19V13L13 19H11L5 13Z`),
	iconIDSidebarRecentUp:   instrumentEngraving(`M3 17H21V20H3Z M5 11L11 5H13L19 11V14H15L12 11L9 14H5Z`),
	iconIDSleepTimer:        instrumentEngraving(`M8 1H16V4H8Z M6 6H17L21 10V17L17 22H6L2 17V10Z M10 8V14L14 18L16 16L13 13V8Z M17 4L20 2L22 4L20 7Z`),
	// Page tools are drawn as separate marks, not reused housings.
	iconIDArtistWebsite:     instrumentEngraving(`M8 2H16L22 8V16L16 22H8L2 16V8Z M6 8H9L10 5H9Z M12 5L11 9H13L12 5Z M15 8H18L15 5H14Z M5 11V13H9V11Z M11 11V13H13V11Z M15 11V13H19V11Z M6 16L9 19H10L9 16Z M11 15L12 19L13 15Z M15 16L14 19H15L18 16Z`),
	iconIDListeningConsole:  instrumentEngraving(`M4 3H20L22 5V19L20 21H4L2 19V5Z M5 6V9H13V6Z M16 6V9H19V6Z M5 12V18H8V12Z M11 12V18H14V12Z M17 12V18H20V12Z`),
	iconIDOpenNowPlaying:    instrumentEngraving(`M2 3H20L22 5V19L20 21H2Z M5 6V18H19V6Z M8 8H10V10H13V12H15V14H13V16H10V18H8Z`),
	iconIDLyricQuote:        instrumentEngraving(`M4 4H20L22 6V17L19 20H5L2 17V6Z M7 8V12H10L8 15H11L13 12V8Z M14 8V12H17L15 15H18L20 12V8Z`),
	iconIDDeepGlassMode:     instrumentEngraving(`M3 3H17L21 7V19L17 23H3L1 21V5Z M5 6V19H15L18 16V9L15 6Z M7 15L12 8H16L11 15Z`),
	iconIDPrismMode:         instrumentEngraving(`M11 2H13L23 20V22H1V20Z M12 7L6 18H18Z M11 11H13V16H11Z`),
	iconIDSleeveMode:        instrumentEngraving(`M4 3H20L22 5V17H20V21H2V5Z M5 6V17H17V14L13 10L10 12Z M7 7H10V10H7Z M14 7H19V11H17Z`),
	iconIDEtchedDeck:        instrumentEngraving(`M4 4H20L22 6V18L20 20H2V6Z M5 9V15L8 18H12L15 15V9L12 6H8Z M9 10H11V14H9Z M17 8H19V14H17Z`),
	iconIDFolder:            instrumentEngraving(`M2 5H10L13 8H22V18L19 21H2Z M5 11V18H18V11Z M7 13H13V15H7Z`),
	iconIDTuneSettings:      instrumentEngraving(`M2 5H7V3H12V5H22V8H12V10H7V8H2Z M2 15H13V13H18V15H22V18H18V20H13V18H2Z`),
	iconIDDatabaseSettings:  instrumentEngraving(`M5 3H19L22 6V10H2V6Z M5 7H8V8H5Z M2 12H22V15H2Z M2 17H22V19L19 22H5L2 19Z M16 18H19V20H16Z`),
	iconIDInfoSettings:      instrumentEngraving(`M5 3H18L21 6V21H3V5Z M10 6V9H14V6Z M10 11V18H14V11Z`),
	iconIDKeyboardSettings:  instrumentEngraving(`M4 4H20L22 6V18L20 20H4L2 18V6Z M5 7V10H8V7Z M10 7V10H13V7Z M15 7V10H19V7Z M5 12V16H8V12Z M10 13V16H19V13Z`),
	iconIDTrackMoment:       instrumentEngraving(`M4 3H18L21 6V22L12 17L4 22Z M7 6V9H18V6Z M9 11V14H11V16L15 13L11 10V11Z`),
	iconIDMaterialDeck:      instrumentEngraving(`M4 3H20L22 5V19L20 21H4L2 19V5Z M5 6V17H12V6Z M15 6V11H19V6Z M15 14V17H19V14Z`),
	// Built-in UI markers: four playback peaks and a compact resize grip.
	iconIDPlayingIndicator:  instrumentEngraving(`M2 12H5V19H2Z M7 7H10V19H7Z M12 4H15V19H12Z M17 9H20V19H17Z`),
	iconIDResizeGrip:        instrumentEngraving(`M2 9H5V12H2Z M8 9H11V12H8Z M14 9H17V12H14Z M20 9H23V12H20Z M5 14H8V17H5Z M11 14H14V17H11Z M17 14H20V17H17Z`),
}

func init() {
	registerAppIconExtras("instrument", instrumentExtraGlyphs)
}
