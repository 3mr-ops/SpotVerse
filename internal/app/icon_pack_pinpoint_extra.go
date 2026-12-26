package app

import "github.com/egoist/mygo/ui"

// Extend Pinpoint with the same seven-by-seven apertures as the original
// twenty. The dot paths are assembled once. Blanks are negative space,
// not a different mask, color, or effect chosen at runtime.
var pinpointExtraGlyphs = map[IconID]*ui.SVG{
	// Playback states and list order.
	iconIDSmartShuffle:      pointMark("....o..", ".o.ooo.", "..o.o..", "...o...", "..o.o.o", ".o...oo", "o...ooo"),
	iconIDShuffle:           pointMark(".....o.", "oo....o", "..o.oo.", "...o...", "..o.oo.", "oo....o", ".....o."),
	iconIDRepeat:            pointMark(".....o.", ".oooooo", "o....o.", "o.....o", ".o....o", "oooooo.", ".o....."),
	iconIDRepeat1:           pointMark(".....o.", ".oooooo", "o..o.o.", "o.oo..o", ".o.o..o", "oooooo.", ".o....."),
	iconIDSort:              pointMark(".....o.", ".o..ooo", ".o...o.", ".o...o.", ".o...o.", "ooo..o.", ".o....."),
	iconIDDaily:             pointMark(".o...o.", "ooooooo", "o.o.o.o", "o.....o", "o.o.o.o", "o.....o", "ooooooo"),
	iconIDCharts:            pointMark("...o...", "...o...", "...o.o.", ".o.o.o.", ".o.o.o.", ".o.o.o.", "ooooooo"),

	// Navigation, utilities and full-size controls.
	iconIDDesk:              pointMark("......o", ".ooooo.", "o.....o", "o.ooo.o", "o.oo..o", ".ooooo.", "......."),
	iconIDLock:              pointMark("..ooo..", ".o...o.", ".o...o.", "ooooooo", "o..o..o", "o..o..o", "ooooooo"),
	iconIDUnlock:            pointMark("...ooo.", "...o..o", "...o...", "ooooooo", "o..o..o", "o..o..o", "ooooooo"),
	iconIDDown:              pointMark(".......", ".......", "o.....o", ".o...o.", "..o.o..", "...o...", "......."),
	iconIDBack:              pointMark("....o..", "...o...", "..o....", ".o.....", "..o....", "...o...", "....o.."),
	iconIDForward:           pointMark("..o....", "...o...", "....o..", ".....o.", "....o..", "...o...", "..o...."),
	iconIDNote:              pointMark("...oooo", "...o..o", "...o..o", "...o..o", ".ooo.oo", "oooo.oo", ".oo...."),
	iconIDUser:              pointMark("..ooo..", "..o.o..", "..ooo..", ".......", ".ooooo.", "o.....o", "o.....o"),
	iconIDHeadset:           pointMark("..ooo..", ".o...o.", "o.....o", "o.....o", "oo...oo", "oo...oo", ".o...o."),
	iconIDBrowse:            pointMark("ooo.ooo", "o.o.o.o", "ooo.ooo", ".......", "ooo.ooo", "o.o.o.o", "ooo.ooo"),
	iconIDRecent:            pointMark(".oooo..", "o....o.", "o..o..o", "...oo.o", "o....o.", ".oooo..", "......."),
	iconIDRadio:             pointMark(".o...o.", "o.o.o.o", "o.....o", "o..o..o", "o.....o", "..o.o..", "...o..."),
	iconIDTrash:             pointMark("..ooo..", "ooooooo", ".o...o.", ".o.o.o.", ".o.o.o.", ".o...o.", ".ooooo."),
	iconIDThumb:             pointMark("...o...", "...o...", "..oo...", "oo.oooo", "o.o...o", "o.o..o.", "oo.oo.."),
	iconIDComment:           pointMark("..ooo..", ".o...o.", "o.....o", "o.ooo.o", "o.....o", ".ooooo.", "o......"),
	iconIDPlus:              pointMark(".......", "...o...", "...o...", ".ooooo.", "...o...", "...o...", "......."),
	iconIDCheck:             pointMark(".......", "......o", ".....o.", "....o..", "o..o...", ".oo....", "......."),
	iconIDX:                 pointMark("o.....o", ".o...o.", "..o.o..", "...o...", "..o.o..", ".o...o.", "o.....o"),
	iconIDExpand:            pointMark("....ooo", ".....oo", "....o.o", "...o...", "o.o....", "oo.....", "ooo...."),
	iconIDMini:              pointMark(".......", "ooooooo", "o.....o", "o...ooo", "o...ooo", "ooooooo", "......."),
	iconIDTaskbarPlayer:     pointMark(".......", ".......", "ooooooo", "o.o.o.o", "o.ooooo", "ooooooo", "......."),
	iconIDSidebar:           pointMark("ooooooo", "o.o...o", "ooo...o", "o.o...o", "ooo...o", "o.o...o", "ooooooo"),
	iconIDShrink:            pointMark("......o", "...o.o.", "...oo..", "...ooo.", ".ooo...", ".oo....", "o.o...."),
	iconIDFullScreen:        pointMark("ooo.ooo", "o.....o", "o.....o", ".......", "o.....o", "o.....o", "ooo.ooo"),
	iconIDMinus:             pointMark(".......", ".......", ".......", ".ooooo.", ".......", ".......", "......."),
	iconIDExitFullScreen:    pointMark("..o.o..", "..o.o..", "ooo.ooo", ".......", "ooo.ooo", "..o.o..", "..o.o.."),
	iconIDUpDown:            pointMark("...o...", "..o.o..", ".o...o.", ".......", ".o...o.", "..o.o..", "...o..."),
	iconIDSignOut:           pointMark("ooo....", "o......", "o....o.", "o.ooooo", "o....o.", "o......", "ooo...."),

	// Devices: separate optical profiles, not the same outline.
	iconIDComputer:          pointMark("ooooooo", "o.....o", "o.....o", "o.....o", "ooooooo", "...o...", ".ooooo."),
	iconIDPhone:             pointMark("..ooo..", "..o.o..", "..o.o..", "..o.o..", "..o.o..", "..ooo..", "...o..."),
	iconIDTablet:            pointMark(".ooooo.", ".o...o.", ".o...o.", ".o...o.", ".o...o.", ".o.o.o.", ".ooooo."),
	iconIDSpeaker:           pointMark(".ooooo.", ".o.o.o.", ".o...o.", ".oo.oo.", ".o.o.o.", ".oo.oo.", ".ooooo."),
	iconIDTV:                pointMark(".o...o.", "..o.o..", "ooooooo", "o.....o", "o.....o", "ooooooo", ".o...o."),

	// Artwork and playback surfaces.
	iconIDCoverMode:         pointMark("ooooooo", "o.....o", "o.o...o", "o...o.o", "o..o.oo", "oo....o", "ooooooo"),
	iconIDTurntableMode:     pointMark("ooooooo", "o.....o", "oo..o.o", "o.o.o.o", "oo.o..o", "o...o.o", "ooooooo"),
	iconIDCassetteMode:      pointMark(".......", ".ooooo.", "o.....o", "o.ooo.o", "o.....o", "o.ooo.o", "ooooooo"),
	iconIDRecordMode:        pointMark("..ooo..", ".oo.oo.", "oo.o.oo", "o.o.o.o", "oo.o.oo", ".oo.oo.", "..ooo.."),
	iconIDDiscMode:          pointMark("..ooo..", ".o...o.", "o...ooo", "o..oo.o", "ooo...o", ".o...o.", "..ooo.."),
	iconIDCopy:              pointMark("oooo...", "o..o...", "o.ooooo", "o.o...o", "ooo...o", "..o...o", "..ooooo"),
	iconIDLink:              pointMark("....oo.", "...o..o", "...o..o", "..ooo..", "o..o...", "o..o...", ".oo...."),
	iconIDMoveUp:            pointMark("...o...", "..ooo..", ".o.o.o.", "...o...", "...o...", "...o...", "......."),
	iconIDMoveDown:          pointMark(".......", "...o...", "...o...", "...o...", ".o.o.o.", "..ooo..", "...o..."),
	iconIDEdit:              pointMark(".....o.", "....o.o", "...o.o.", "..o.o..", ".o.o...", ".oo....", "o......"),

	// Library navigation and listening tools.
	iconIDSidebarArrowLeft:  pointMark("o..o...", "o.o....", "oo.....", "oooooo.", "oo.....", "o.o....", "o..o..."),
	iconIDSidebarArrowRight: pointMark("...o..o", "....o.o", ".....oo", ".oooooo", ".....oo", "....o.o", "...o..o"),
	iconIDSidebarRecentDown: pointMark("ooooooo", ".......", ".......", ".o...o.", "..o.o..", "...o...", "......."),
	iconIDSidebarRecentUp:   pointMark(".......", "...o...", "..o.o..", ".o...o.", ".......", ".......", "ooooooo"),
	iconIDSleepTimer:        pointMark("..o..oo", ".oo...o", "o.o..oo", "o..o...", "o...ooo", ".o...o.", "..ooo.."),
	iconIDArtistWebsite:     pointMark("..ooo..", ".o.o.o.", "o..o..o", "ooooooo", "o..o..o", ".o.o.o.", "..ooo.."),
	iconIDListeningConsole:  pointMark("ooooooo", "o......", "o.o....", "o..o...", "o.o.ooo", "o.....o", "ooooooo"),
	iconIDOpenNowPlaying:    pointMark(".ooooo.", "o.....o", "o.o...o", "o.ooo.o", "o.o...o", "o.....o", ".ooooo."),
	iconIDLyricQuote:        pointMark("ooooooo", "o.....o", "o.oo.oo", "o..o..o", "o.....o", "ooooooo", ".o....."),
	iconIDDeepGlassMode:     pointMark("..oooo.", "..o...o", "ooooo.o", "o...o.o", "o...ooo", "o...o..", "ooooo.."),
	iconIDPrismMode:         pointMark("...o...", "..o.o..", "..o.o..", ".o.o.o.", ".o.o.o.", "o..o..o", "ooooooo"),
	iconIDSleeveMode:        pointMark(".oooo..", "o....o.", "o.o..oo", "o..o.oo", "o...ooo", "o....o.", ".oooo.."),
	iconIDEtchedDeck:        pointMark("..ooo.o", ".o...oo", "o.o.o.o", "o...oo.", "o.o.o..", ".o...o.", "..ooo.."),

	// Settings and direct manipulation.
	iconIDSparkleSettings:   pointMark("...o..o", "...o...", "..ooo..", "ooooooo", "..ooo..", "...o...", "o..o..."),
	iconIDTuneSettings:      pointMark(".o...o.", ".o.o.o.", "ooo..o.", ".o.o.oo", ".oooooo", ".o.o.o.", ".o.o.o."),
	iconIDDatabaseSettings:  pointMark("..ooo..", ".o...o.", ".ooooo.", ".o...o.", ".ooooo.", ".o...o.", "..ooo.."),
	iconIDInfoSettings:      pointMark("oo...oo", "o..o..o", ".......", "..oo...", "...o...", "o.ooo.o", "oo...oo"),
	iconIDKeyboardSettings:  pointMark(".......", "ooooooo", "o.o.o.o", "oo.o.oo", "o.ooo.o", "ooooooo", "......."),
	iconIDTrackMoment:       pointMark(".ooooo.", ".o...o.", ".o.o.o.", ".o.o.o.", ".o...o.", ".oo.oo.", ".o...o."),
	iconIDMaterialDeck:      pointMark(".......", "..ooo..", ".ooooo.", ".ooooo.", "..ooo..", "oo.o.oo", "oo.o.oo"),
	iconIDPlayingIndicator:  pointMark("..o....", "..o..o.", "..o..o.", "o.o..oo", "o.o..oo", "o....oo", "......."),
	iconIDResizeGrip:        pointMark(".......", ".......", ".o.o.o.", "o.o.o.o", ".o.o.o.", ".......", "......."),
	iconIDReorderGrip:       pointMark(".......", "..o.o..", ".......", "..o.o..", ".......", "..o.o..", "......."),
}

func init() {
	registerAppIconExtras(pinpointIconPack, pinpointExtraGlyphs)
}
