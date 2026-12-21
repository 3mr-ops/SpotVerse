package app

import "github.com/egoist/mygo/ui"

const y2kIconPackID = "y2k-native"

// Drawing ink comes from the current surround, so this pack can use the
// same quality of contrast and native accessibility as the stock icons.
func y2kGlyph(paths string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="square" stroke-linejoin="miter">` + paths + `</svg>`))
}

func init() {
	registerAppIconExtras(y2kIconPackID, map[IconID]*ui.SVG{
		iconIDHome:       y2kGlyph(`<path d="M3 11h2V9h2V7h2V5h2V3h2v2h2v2h2v2h2v2h2M6 11v9h4v-5h4v5h4v-9"/>`),
		iconIDFolder:     y2kGlyph(`<path d="M3 6h7l2 3h9v11H3zM4 13h16"/>`),
		iconIDSearch:     y2kGlyph(`<path d="M5 4h8v2h2v8h-2v2H5v-2H3V6h2zM15 15h2v2h2v2h2v2"/>`),
		iconIDQueue:      y2kGlyph(`<path d="M3 4h18v16H3zM7 8h2m3 0h5M7 12h2m3 0h5M7 16h2m3 0h5"/>`),
		iconIDLyrics:     y2kGlyph(`<path d="M3 4h18v13H10l-4 4v-4H3zM7 8h10M7 12h6"/>`),
		iconIDBrowse:     y2kGlyph(`<path d="M3 3h7v7H3zm11 0h7v7h-7zM3 14h7v7H3zm11 0h7v7h-7z"/>`),
		iconIDRecent:     y2kGlyph(`<path d="M4 4h16v16H4zM12 7v6h6M2 7h3m-3 5h3m-3 5h3"/>`),
		iconIDSettings:   y2kGlyph(`<path d="M3 5h18M3 12h18M3 19h18M8 3v4m8 3v4m-6 3v4"/>`),
		iconIDFullScreen: y2kGlyph(`<path d="M9 4H4v5m11-5h5v5M4 15v5h5m6 0h5v-5"/>`),
		iconIDMini:       y2kGlyph(`<path d="M3 4h18v16H3zM4 7h16m-9 5h6v4h-6z"/>`),
		iconIDPlay:       fillIcon(`<path d="M8 4h3v2h3v2h3v2h3v4h-3v2h-3v2h-3v2H8z"/>`),
		iconIDPause:      fillIcon(`<path d="M6 5h4v14H6zm8 0h4v14h-4z"/>`),
		iconIDVolume:     y2kGlyph(`<path d="M3 10h4l5-4v12l-5-4H3zM16 9h2v6h-2m4-8h2v10h-2"/>`),
	})
}
