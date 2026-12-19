package app

import "github.com/egoist/mygo/ui"

// Instrument panel marks use one ink and a two-unit engraving grid. They are
// silhouettes rather than stroked paths (even at the compact transport size).
// Playback direction stays physical; navigation chooses back/forward upstream.
// Parsing happens once, not when a song, theme, or frame changes.
const (
	deckStep    = `<path d="M3 4H6V6H9V8H12V10H15V14H12V16H9V18H6V20H3Z M17 4H21V20H17Z"/>`
	deckSpeaker = `<path d="M2 9H6L10 5H13V19H10L6 15H2Z"/>`
	deckLoop    = `<path d="M3 11V8L6 5H16V2L22 6L16 10V8H7L6 9V11Z M21 13V16L18 19H8V22L2 18L8 14V16H17L18 15V13Z"/>`
	deckBack    = `<path d="M4 10L11 3H15L9 10H21V14H9L15 21H11L4 14Z"/>`
)

var instrumentMarks = map[*ui.SVG]*ui.SVG{
	iconPlay:      fillIcon(`<path d="M5 3H8V5H11V7H14V9H17V11H20V13H17V15H14V17H11V19H8V21H5Z"/>`),
	iconPause:     fillIcon(`<path d="M4 4H10V18L8 20H4Z M14 6L16 4H20V20H14Z"/>`),
	iconStop:      fillIcon(`<path d="M5 4H17L20 7V20H7L4 17V5Z"/>`),
	iconNext:      fillIcon(deckStep),
	iconPrev:      fillIcon(`<g transform="matrix(-1 0 0 1 24 0)">` + deckStep + `</g>`),
	iconShuffle:   fillIcon(`<path d="M2 6H7L10 9L8 11L6 9H2Z M2 16H6L16 6H17V3L23 7L17 11V9L8 19H2Z M12 14L14 12L18 16V13L23 17L18 21V19H17Z"/>`),
	iconRepeat:    fillIcon(deckLoop),
	iconRepeat1:   fillIcon(deckLoop + `<path d="M10 11L12 9H14V15H12V12H10Z"/>`),
	iconVolume:    fillIcon(deckSpeaker + `<path d="M15 8H17V16H15Z M19 5H21V19H19Z"/>`),
	iconVolumeLow: fillIcon(deckSpeaker + `<path d="M15 9H18V15H15Z"/>`),
	iconMute:      fillIcon(deckSpeaker + `<path d="M15 10L17 8L19 10L21 8L23 10L21 12L23 14L21 16L19 14L17 16L15 14L17 12Z"/>`),
	iconHome:      fillIcon(`<path d="M2 10H5V7H8V4H11V2H13V4H16V7H19V10H22V13H20V21H14V15H10V21H4V13H2Z"/>`),
	iconSearch:    fillIcon(`<path fill-rule="evenodd" d="M7 2H13L17 6V12L15 14L22 19L19 22L13 15L12 16H7L3 12V6Z M8 5L6 7V11L8 13H11L14 10V7L12 5Z"/>`),
	iconBrowse:    fillIcon(`<path d="M3 3H10V10H3Z M13 3H21V10H13Z M3 13H10V21H3Z M13 13H18L21 16V21H13Z"/>`),
	iconQueue:     fillIcon(`<path d="M3 4H17V7H3Z M3 10H12V13H3Z M3 16H10V19H3Z M15 10H17V12H20V14H22V16H20V18H17V20H15Z"/>`),
	iconLyrics:    fillIcon(`<path fill-rule="evenodd" d="M2 4H20L22 6V17H11L6 21H4V17H2Z M5 7V10H12V7Z M14 7V10H19V7Z M5 12V14H16V12Z"/>`),
	iconCharts:    fillIcon(`<path d="M2 16H7V21H2Z M2 12H7V14H2Z M9 9H14V21H9Z M9 5H14V7H9Z M16 12H21V21H16Z M16 8H21V10H16Z"/>`),
	iconRecent:    fillIcon(`<path fill-rule="evenodd" d="M7 2H17L22 7V17L17 22H7L2 17V7Z M10 5V13L15 17L17 15L13 12V5Z"/>`),
	iconSidebar:   fillIcon(`<path fill-rule="evenodd" d="M2 4H20L22 6V20H4L2 18Z M5 7V9H8V7Z M5 11V13H8V11Z M5 15V17H8V15Z M11 7V17H19V7Z"/>`),
	iconUser:      fillIcon(`<path d="M9 2H15L17 4V9L15 11H9L7 9V4Z M7 13H17L21 17V21H3V17Z"/>`),
	iconRadio:     fillIcon(`<path fill-rule="evenodd" d="M3 6L18 2L19 4L9 7H20L22 9V20H2V8Z M5 10V13H19V10Z M6 16V18H10V16Z M15 15V18H18V15Z"/>`),
	iconNote:      fillIcon(`<path d="M8 6L20 3V16L18 19H14L12 17V15L14 13H17V8L11 10V18L9 21H5L3 19V17L5 15H8Z"/>`),
	iconMore:      fillIcon(`<path d="M2 10H6V14H2Z M10 10H14V14H10Z M18 10H22V14H18Z"/>`),
	iconBack:      fillIcon(deckBack),
	iconForward:   fillIcon(`<g transform="matrix(-1 0 0 1 24 0)">` + deckBack + `</g>`),
}
