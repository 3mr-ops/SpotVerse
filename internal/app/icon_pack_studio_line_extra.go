package app

import "github.com/egoist/mygo/ui"

// Studio Line's additions use technical pen outlines, tabular geometry and
// a few registration ticks. Each silhouette is authored for its semantic
// role; its single ink is inherited from the host, including High Contrast.
func studioLineDrawing(path string) *ui.SVG {
	return strokeIcon(`<path d="` + path + `"/>`)
}

var studioLineExtraGlyphs = map[IconID]*ui.SVG{
	// Transport, navigation and window controls.
	iconIDSmartShuffle:		studioLineDrawing(`M3 6h3l5 4m2 3 4 5h4m-3-3 3 3-3 3M3 18h3L17 6h4m-3-3 3 3-3 3M13 3v4m-2-2h4`),
	iconIDShuffle:			studioLineDrawing(`M3 5h3l5 5m3 3 4 5h3m-3-3 3 3-3 3M3 18h3L18 5h3m-3-3 3 3-3 3M3 9h2`),
	iconIDRepeat:			studioLineDrawing(`M5 10V6h13l-3-3m3 3-3 3m4 5v4H6l3 3m-3-3 3-3M5 13v1m14-4v1`),
	iconIDRepeat1:			studioLineDrawing(`M5 10V6h13l-3-3m3 3-3 3m4 5v4H6l3 3m-3-3 3-3M10 12l2-2v5`),
	iconIDSort:				studioLineDrawing(`M4 5h14M4 10h10M4 15h6m7-3v8m-3-3 3 3 3-3M4 20h3`),
	iconIDDown:				studioLineDrawing(`M5 8v2l7 6 7-6V8m-7 11h0.1`),
	iconIDBack:				studioLineDrawing(`M14 4 6 12l8 8m-8-8h14M3 9v6`),
	iconIDForward:			studioLineDrawing(`m10 4 8 8-8 8m8-8H4m17-3v6`),
	iconIDExpand:			studioLineDrawing(`M4 10V4h6m4 16h6v-6m0 6-5-5M4 4l5 5`),
	iconIDTaskbarPlayer:	studioLineDrawing(`M3 4h18v16H3zm0 11h18m-15 2.5h2m2 0h6`),
	iconIDShrink:			studioLineDrawing(`M3 3l7 7M7 10h3V7m11 14-7-7m0 3v-3h3`),
	iconIDExitFullScreen:	studioLineDrawing(`M3 8h5V3m8 0v5h5M3 16h5v5m8 0v-5h5M11 12h2`),
	iconIDUpDown:			studioLineDrawing(`m8 8 4-5 4 5M8 16l4 5 4-5M5 12h3m8 0h3`),
	iconIDSidebarArrowLeft:	studioLineDrawing(`M8 6h13v12H8m0-14v16m7-11-3 3 3 3 M2 12h3`),
	iconIDSidebarArrowRight:	studioLineDrawing(`M3 6h13v12H3m13-14v16m-7-11 3 3-3 3m10-3h3`),
	iconIDSidebarRecentDown:	studioLineDrawing(`M3 6h6m-6 4h6m-6 4h5m5-2 4 4 4-4`),
	iconIDSidebarRecentUp:	studioLineDrawing(`M3 6h6m-6 4h6m-6 4h5m5 2 4-4 4 4`),

	// Library, people and editing.
	iconIDLock:				studioLineDrawing(`M6 10V7l3-4h6l3 4v3M4 10h16v10H4zm5 5h6m-3 0v3`),
	iconIDUnlock:			studioLineDrawing(`M6 10V7l3-4h6l3 3M4 10h16v10H4zm6 6h4`),
	iconIDNote:				studioLineDrawing(`M10 18V5l10-2v10m-10-4 10-2M6 15h4v4l-3 2-3-2v-2zm10-5h4v4l-3 2-3-2v-2z`),
	iconIDUser:				studioLineDrawing(`M9 4h6l2 2v3l-2 2H9L7 9V6zm-4 15v-3l3-2h8l3 2v3M4 19h16m-9-3h2`),
	iconIDListen:			studioLineDrawing(`M3 12h2l2-4 3 9 3-11 3 9 2-3h3m-17 7h3m10 0h3`),
	iconIDStop:				studioLineDrawing(`M6 6h12v12H6zM3 8V3h5m8 18h5v-5M9 9h6v6H9z`),
	iconIDHeadset:			studioLineDrawing(`M4 12V9l4-5h8l4 5v3M4 11h4v8H4zm12 0h4v8h-4zm0 8-2 2h-3`),
	iconIDRadio:			studioLineDrawing(`M3 9h18v11H3zm3 0 12-6m-6 10h5m-5 4h5m-9-5 2 2v2l-2 2-2-2v-2z`),
	iconIDTrash:			studioLineDrawing(`M4 6h16M8 6V3h8v3M6 6l1 14h10l1-14m-8 4v7m4-7v7M4 9h2`),
	iconIDThumb:			studioLineDrawing(`M3 10h4v10H3zm7 10H7V10l4-6h3v6h6l1 3-3 7h-5m3-4h3`),
	iconIDComment:			studioLineDrawing(`M3 5h18v12h-9l-5 4v-4H3zm4 4h10m-10 4h7`),
	iconIDCheck:			studioLineDrawing(`m5 12 4 5L19 6M5 16v4h15v-7`),
	iconIDX:				studioLineDrawing(`m7 7 10 10M17 7 7 17M3 9V3h6m6 18h6v-6`),
	iconIDMore:				studioLineDrawing(`M3 9V7h18v2M3 15v2h18v-2M6 11h2v2H6zm5 0h2v2h-2zm5 0h2v2h-2z`),
	iconIDMinus:			studioLineDrawing(`M4 12h16M5 8v2m0 4v2m14-8v2m0 4v2`),
	iconIDSignOut:			studioLineDrawing(`M11 4H4v16h7m-3-8h13m-4-4 4 4-4 4m-10 0h1`),
	iconIDCopy:				studioLineDrawing(`M9 7h11v13H9zm6 0V4H4v12h5m2-5h5m-5 3h7`),
	iconIDLink:				studioLineDrawing(`m10 8 4-4h4l2 2v4l-4 4m-2 2-4 4H6l-2-2v-4l4-4m0 6 8-8`),
	iconIDMoveUp:			studioLineDrawing(`m6 10 6-5 6 5m-6-5v12m-5-2v4h10v-4`),
	iconIDMoveDown:			studioLineDrawing(`m6 14 6 5 6-5m-6 5V7m-5 2V5h10v4`),
	iconIDEdit:				studioLineDrawing(`M3 20h16m-15-3 1-4L16 3l4 4L9 18zm10-12 4 4m-8 3 3-3`),
	iconIDArtistWebsite:	studioLineDrawing(`M3 5h18v14H3zm0 3h18m-12 7 2-2m-2 2h6m-2-3 2 3-2 2M6 6.5h0.1`),
	iconIDFolder:			studioLineDrawing(`M3 6h7l3 3h8v11H3zm0 6h18m-13 3h1m2 0h5`),
	iconIDTrackMoment:		studioLineDrawing(`M6 4h12v16l-6-4-6 4zm6 3v5m0 0h3`),

	// Endpoints and studio surfaces.
	iconIDComputer:			studioLineDrawing(`M3 4h18v12H3zm0 9h18m-9 3v4m-5 0h10m-2-13h3`),
	iconIDPhone:			studioLineDrawing(`M7 3h10v18H7zm0 4h10m-10 10h10m-6 2h2`),
	iconIDTablet:			studioLineDrawing(`M4 3h16v18H4zm3 2.5h10v13H7zm4 14h2`),
	iconIDSpeaker:			studioLineDrawing(`M6 3h12v18H6zm4 4h4m-4 5 2-2 2 2v3l-2 2-2-2zm-1 6h6`),
	iconIDTV:				studioLineDrawing(`M3 6h18v12H3zm5 12-2 3m10-3 2 3M8 11h8m-8 3h4`),
	iconIDCoverMode:		studioLineDrawing(`M3 4h18v16H3zm3 3h12v10H6zm1 8 3-4 3 3 2-2 2 3`),
	iconIDTurntableMode:	studioLineDrawing(`M3 5h18v14H3zm11 7a4 4 0 1 1-8 0 4 4 0 1 1 8 0m-4 0h0.1M19 8v6l-3 2`),
	iconIDCassetteMode:		studioLineDrawing(`M3 5h18v14H3zm3 3h12v5H6zm2 2h1m6 0h1M8 19l2-3h4l2 3`),
	iconIDRecordMode:		studioLineDrawing(`M21 12a9 9 0 1 1-18 0 9 9 0 1 1 18 0m-7 0a2 2 0 1 1-4 0 2 2 0 1 1 4 0m-7-2 2-3h3m5 7-2 3h-3`),
	iconIDDiscMode:			studioLineDrawing(`M21 12a9 9 0 1 1-18 0 9 9 0 1 1 18 0m-5 0a4 4 0 1 1-8 0 4 4 0 1 1 8 0m-4 0h0.1M17 6l-2 2m4 6-2-1`),
	iconIDSleepTimer:		studioLineDrawing(`M8 4a8 8 0 1 0 12 11 8 8 0 0 1-12-11zM14 4h6l-6 5h6`),
	iconIDListeningConsole:	studioLineDrawing(`M3 4h18v16H3zm0 4h18m-14 3v6m4-6v6m5-6v6M6 13h2m2 2h2m3-3h2`),
	iconIDOpenNowPlaying:	studioLineDrawing(`M3 5h18v14H3zm0 4h18m-11 2 5 3-5 3z`),
	iconIDLyricQuote:		studioLineDrawing(`M3 4h18v12H9l-5 4v-4H3zM7 8h3v4H7zm7 0h3v4h-3z`),
	iconIDDeepGlassMode:	studioLineDrawing(`M3 10h13v10H3zm5-6h13v11m-16-2h6m-6 3h4m7-8h2`),
	iconIDPrismMode:		studioLineDrawing(`M12 3 3 19h18zM12 3v11m-9 5 9-5 9 5m-9-5v5`),
	iconIDSleeveMode:		studioLineDrawing(`M3 4h16v16H3zm5 0h10l3 3v10l-2 2m-13-3h10m-8-4 3-4 3 4`),
	iconIDEtchedDeck:		studioLineDrawing(`M3 4h18v16H3zm11 8a4 4 0 1 1-8 0 4 4 0 1 1 8 0m-4 0h0.1m6-4h3v8h-3 M6 18h8`),
	iconIDMaterialDeck:		studioLineDrawing(`M3 5h18v14H3zm2 3h8v8H5zm10 2h3m-3 4h4m-3 2h2`),
	iconIDPlayingIndicator:	studioLineDrawing(`M3 18h18M5 15v-5h2v5m3 0V6h2v9m3 0V8h2v7m3-1v-3`),

	// Settings and physical grips.
	iconIDSparkleSettings:	studioLineDrawing(`m10 3 2 5 5 2-5 2-2 5-2-5-5-2 5-2zm9 10 1 3 3 1-3 1-1 3-1-3-3-1 3-1zM4 19h3`),
	iconIDTuneSettings:		studioLineDrawing(`M5 4v16m7-16v16m7-16v16M3 8h4v3H3zm7 6h4v3h-4zm7-7h4v3h-4`),
	iconIDDatabaseSettings:	studioLineDrawing(`M4 6l3-3h10l3 3-3 3H7zm0 0v12l3 3h10l3-3V6M4 12l3 2h10l3-2M4 16l3 2h10l3-2`),
	iconIDInfoSettings:		studioLineDrawing(`M7 3h10l4 4v10l-4 4H7l-4-4V7zm5 8v5m-2 0h4m-2-8h0.1`),
	iconIDKeyboardSettings:	studioLineDrawing(`M3 5h18v14H3zm3 4h2m3 0h2m3 0h2m-12 3h2m3 0h2m3 0h2m-10 3h8`),
	iconIDResizeGrip:		studioLineDrawing(`M4 10h16v4H4zm3 2h0.1m3 0h0.1m4 0h0.1m3 0h0.1`),
	iconIDReorderGrip:		studioLineDrawing(`M8 5h3m2 0h3m-8 7h3m2 0h3m-8 7h3m2 0h3`),

}

func init() {
	registerAppIconExtras("studio-line", studioLineExtraGlyphs)
}
