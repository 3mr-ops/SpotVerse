package app

import "github.com/egoist/mygo/ui"

const presscutIconPack = "presscut"

// Presscut takes its shape from paper sleeves and ink stamps. Its windows
// are transparent, not white paint, so they read against light, dark,
// album-colored and Windows high-contrast surfaces without a second ink.
// The 24-unit drawings are parsed once; using them never changes the
// existing button, label, focus behavior or playback action.
const (
	pressRecord = `M12 2a10 10 0 1 1 0 20 10 10 0 1 1 0-20Z`
	pressGate   = `M4 3H20L22 5V19L20 21H4L2 19V5Z M6 7V17L14 12Z M16 7H19V17H16Z`
	pressHorn   = `M2 8H6L11 4H14V20H11L6 16H2Z M5 10V14H7L11 17V7L7 10Z`
	pressHeart  = `M2 7L5 3H10L12 5L14 3H19L22 7V12L12 22L2 12Z`
)

func presscut(path string) *ui.SVG {
	return fillIcon(`<path fill-rule="evenodd" d="` + path + `"/>`)
}

var presscutGlyphs = map[*ui.SVG]*ui.SVG{
	iconPlay:       presscut(pressRecord + ` M9 7V17L17 12Z`),
	iconPause:      presscut(pressRecord + ` M7.5 7H11V17H7.5Z M13 7H16.5V17H13Z`),
	iconPrev:       fillIcon(`<g transform="matrix(-1 0 0 1 24 0)"><path fill-rule="evenodd" d="` + pressGate + `"/></g>`),
	iconNext:       presscut(pressGate),
	iconShuffle:    presscut(`M3 4H20L22 6V18L20 20H3V15L6 13V11L3 9Z M7 7V10H9L11 12L9 14H7V17H10L15 12L17 14V16L20 13L20 11L17 8V10L15 12L10 7Z`),
	iconRepeat:     presscut(`M6 3H20L22 6V17L18 21H4L2 18V7Z M6 10V8L8 6H14V4L19 8L14 12V10H9L8 11V12H6Z M18 14V16L16 18H10V20L5 16L10 12V14H15L16 13V12H18Z`),
	iconRepeat1:    presscut(`M6 3H20L22 6V17L18 21H4L2 18V7Z M10 8L12 6H15V18H12V10L10 11Z`),
	iconVolume:     presscut(pressHorn + ` M16 8Q20 12 16 16V13Q17 12 16 11Z M19 4Q26 12 19 20V16Q22 12 19 8Z`),
	iconVolumeLow:  presscut(pressHorn + ` M16 7Q22 12 16 17V14Q18 12 16 10Z`),
	iconMute:       presscut(pressHorn + ` M15.5 9L17.5 7L19 9L21 7L23 9L21 11L23 13L21 15L19 13L17.5 15L15.5 13L17.5 11Z`),
	iconHome:       presscut(`M1 10L12 2L23 10V13H21V22H3V13H1Z M9 22V15A3 3 0 0 1 15 15V22Z`),
	iconDaily:      presscut(`M6 2H9V5H15V2H18V5H22V19L19 22H2V5H6Z M5 9V12H19V9Z M6 15V19H10V15Z M14 15V19H18V15Z`),
	iconCharts:     presscut(`M4 3H22V19L19 22H2V5Z M5 14V19H8V14Z M10.5 10V19H13.5V10Z M16 6V19H19V6Z`),
	iconBrowse:     presscut(`M12 2L22 7V17L12 22L2 17V7Z M12 6L8 12L12 18L16 12Z M4 10V14L6.5 12Z M20 10L17.5 12L20 14Z`),
	iconRecent:     presscut(`M12 2A10 10 0 1 1 2 12H5V9L1 8L4 2L6 4Q9 2 12 2Z M10.5 6V13.5L16 17L17.5 14.5L13.5 12V6Z`),
	iconSearch:     presscut(`M17.5 9.5A8 8 0 1 1 1.5 9.5A8 8 0 1 1 17.5 9.5Z M13.5 9.5A4 4 0 1 0 5.5 9.5A4 4 0 1 0 13.5 9.5Z M14.5 17L17 14.5L23 20.5L20.5 23Z`),
	iconUser:       presscut(`M4 3H20L22 5V19L20 21H4L2 19V5Z M16 9a4 4 0 1 0-8 0 4 4 0 0 0 8 0Z M6 18H18V17Q12 10 6 17Z`),
	folderIcon:     presscut(`M2 5H10L13 8H22V19L19 22H2Z M6 11V18H9V11Z M12 12L14 18H17L15 12Z`),
	iconQueue:      presscut(`M3 3H18V5H3Z M6 7H21V9H6Z M5 11H22V19L19 22H5Z M8 14V18H11V14Z M13 15V17H19V15Z`),
	iconLyrics:     presscut(`M2 4H20L22 6V17L19 20H8L4 23V20H2Z M6 8V11H18V8Z M6 14V17H14V14Z`),
	iconDesk:       presscut(`M2 5H20L22 7V19H2Z M5 9V12H19V9Z M8 14V16H16V14Z`),
	iconDevice:     presscut(`M2 4H17V7H5V15H10V18H2Z M12 8H22V21H12Z M19 16a2 2 0 1 0-4 0 2 2 0 0 0 4 0Z M15 10V12H19V10Z`),
	iconSettings:   presscut(`M4 3H20L22 5V19L20 21H4L2 19V5Z M6 6V18H8.5V12H11V9H8.5V6Z M15.5 6V13H13V16H15.5V18H18V6Z`),
	iconSpectrum:   presscut(`M2 5H20L22 7V19H2Z M5 11V15H8V11Z M10.5 8V16H13.5V8Z M16 10V14H19V10Z`),
	iconMini:       presscut(`M2 4H20L22 6V20H2Z M6 8V16H10V11H18V8Z M13 14V17H19V14Z`),
	iconHeart:      presscut(pressHeart + ` M5 8V11L12 18L19 11V8L17 6H15L12 9L9 6H7Z`),
	iconHeartFill:  presscut(pressHeart),
	iconMore:       presscut(`M2 7H20L22 9V17H4L2 15Z M5 10V14H8V10Z M10.5 10V14H13.5V10Z M16 10V14H19V10Z`),
	iconListen:     presscut(`M2 4H20L22 6V18L20 20H2Z M5 10V14H8V10Z M10.5 7V17H13.5V7Z M16 9V15H19V9Z`),
	iconBack:       presscut(`M3 4H20L22 6V20H3Z M6 12L12 6V10H19V14H12V18Z`),
	iconForward:    fillIcon(`<g transform="matrix(-1 0 0 1 24 0)"><path fill-rule="evenodd" d="M3 4H20L22 6V20H3Z M6 12L12 6V10H19V14H12V18Z"/></g>`),
	iconFullScreen: presscut(`M2 3H20L22 5V21H2Z M5 6V12H8V9H11V6Z M19 6H13V9H16V12H19Z M5 18H11V15H8V12H5Z M19 18V12H16V15H13V18Z`),
}
