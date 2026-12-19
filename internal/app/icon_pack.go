package app

import "github.com/egoist/mygo/ui"

// These alternate silhouettes are drawn on the same grid as the default icons.
// One immutable set serves every window; there is no per-frame SVG parsing.
var roundedSymbols = map[*ui.SVG]*ui.SVG{
	iconPlay:    fillIcon(`<path d="M7 5c0-1 1-1.6 1.8-1.1l11.5 7.1a1.2 1.2 0 0 1 0 2l-11.5 7.1C8 20.6 7 20 7 19z"/>`),
	iconPause:   fillIcon(`<rect x="5" y="5" width="5.5" height="14" rx="2.2"/><rect x="13.5" y="5" width="5.5" height="14" rx="2.2"/>`),
	iconNext:    fillIcon(`<path d="M5 6c0-1 1-1.5 1.8-.9l8.4 6a1.1 1.1 0 0 1 0 1.8l-8.4 6c-.8.6-1.8.1-1.8-.9z"/><rect x="17" y="5" width="3" height="14" rx="1.5"/>`),
	iconPrev:    fillIcon(`<g transform="translate(24) scale(-1 1)"><path d="M5 6c0-1 1-1.5 1.8-.9l8.4 6a1.1 1.1 0 0 1 0 1.8l-8.4 6c-.8.6-1.8.1-1.8-.9z"/><rect x="17" y="5" width="3" height="14" rx="1.5"/></g>`),
	iconHome:    fillIcon(`<path d="M10.8 3.8a2 2 0 0 1 2.4 0l6.5 4.8a2 2 0 0 1 .8 1.6V19a2 2 0 0 1-2 2H15v-6a1 1 0 0 0-1-1h-4a1 1 0 0 0-1 1v6H5.5a2 2 0 0 1-2-2v-8.8a2 2 0 0 1 .8-1.6z"/>`),
	iconCharts:  fillIcon(`<rect x="3" y="10" width="4" height="11" rx="2"/><rect x="10" y="3" width="4" height="18" rx="2"/><rect x="17" y="7" width="4" height="14" rx="2"/>`),
	iconSearch:  fillIcon(`<path fill-rule="evenodd" d="M10.5 3a7.5 7.5 0 0 1 5.9 12.1l4.3 4.3a1 1 0 1 1-1.4 1.4l-4.3-4.3A7.5 7.5 0 1 1 10.5 3Zm0 2.5a5 5 0 1 0 0 10 5 5 0 0 0 0-10Z"/>`),
	iconSidebar: fillIcon(`<path fill-rule="evenodd" d="M5 4h14a2 2 0 0 1 2 2v12a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V6a2 2 0 0 1 2-2Zm4 2h10v12H9V6Z"/>`),
	iconBrowse:  fillIcon(`<path fill-rule="evenodd" d="M12 2.5a9.5 9.5 0 1 1 0 19 9.5 9.5 0 0 1 0-19Zm4.8 4.7-6.7 2.9-2.9 6.7 6.7-2.9z"/>`),
	iconQueue:   fillIcon(`<rect x="3" y="5" width="13" height="2.7" rx="1.3"/><rect x="3" y="10.6" width="11" height="2.7" rx="1.3"/><rect x="3" y="16.3" width="9" height="2.7" rx="1.3"/><path d="M16 8.5c0-.7.8-1 1.3-.6l5.2 4.5a.8.8 0 0 1 0 1.2l-5.2 4.5c-.5.4-1.3.1-1.3-.6z"/>`),
	iconUser:    fillIcon(`<circle cx="12" cy="8" r="4.25"/><path d="M4.2 19.3c.4-4.1 4.2-6 7.8-6s7.4 1.9 7.8 6c.1 1-.7 1.7-1.7 1.7H6c-1 0-1.8-.7-1.8-1.7z"/>`),
	iconVolume:  fillIcon(`<path d="M3 9a1 1 0 0 1 1-1h3l4.8-4a1 1 0 0 1 1.7.8v14.4a1 1 0 0 1-1.7.8L7 16H4a1 1 0 0 1-1-1zM16 8a4.5 4.5 0 0 1 0 8V8Zm1.5-3.6a8.6 8.6 0 0 1 0 15.2v-2.3a6.6 6.6 0 0 0 0-10.6z"/>`),
	iconLyrics:  fillIcon(`<path fill-rule="evenodd" d="M3 4h18a1.5 1.5 0 0 1 1.5 1.5v13A1.5 1.5 0 0 1 21 20H3a1.5 1.5 0 0 1-1.5-1.5v-13A1.5 1.5 0 0 1 3 4Zm2.2 5v2.5h5.3V9zm8.3 0v2.5h5.3V9zm-8.3 4.5V16h13.6v-2.5z"/>`),
	iconMore:    fillIcon(`<circle cx="5" cy="12" r="2"/><circle cx="12" cy="12" r="2"/><circle cx="19" cy="12" r="2"/>`),
	iconRecent:  fillIcon(`<path fill-rule="evenodd" d="M12 2.5a9.5 9.5 0 1 1 0 19 9.5 9.5 0 0 1 0-19Zm1 4.5a1 1 0 0 0-2 0v5.5l4 2.5a1 1 0 0 0 1-1.7l-3-1.9z"/>`),
}

// Studio Line uses compact geometric outlines and tabular accents. The
// SVGs are parsed once and inherit the control's existing contrast color.
var studioLineSymbols = map[*ui.SVG]*ui.SVG{
	iconPlay:      strokeIcon(`<path d="M7 5l12 7-12 7z"/><path d="M4 8v8"/>`),
	iconPause:     strokeIcon(`<rect x="5.5" y="5" width="4.5" height="14" rx=".7"/><rect x="14" y="5" width="4.5" height="14" rx=".7"/>`),
	iconNext:      strokeIcon(`<path d="M5 5.5 15 12 5 18.5zM19 5.5v13"/>`),
	iconPrev:      strokeIcon(`<path d="M19 5.5 9 12l10 6.5zM5 5.5v13"/>`),
	iconHome:      strokeIcon(`<path d="M4 11 12 4l8 7M6 10v10h12V10m-9 10v-6h6v6"/>`),
	iconCharts:    strokeIcon(`<path d="M3 20h18M5 17v-4h3v4m3 0V5h3v12m3 0V9h3v8"/>`),
	iconSearch:    strokeIcon(`<circle cx="10" cy="10" r="5.5"/><path d="m14 14 5.5 5.5M7.5 10h5"/>`),
	iconSidebar:   strokeIcon(`<rect x="3.5" y="5" width="17" height="14" rx="1"/><path d="M10 5v14m3-10h4m-4 3h4m-4 3h4"/>`),
	iconBrowse:    strokeIcon(`<rect x="4" y="4" width="16" height="16" rx="1"/><path d="M4 10h16M9.5 10v10m3-6h4m-4 3h4"/>`),
	iconQueue:     strokeIcon(`<path d="M4 6h16M4 11h10M4 16h7m4-3 5 3.5-5 3.5z"/>`),
	iconVolume:    strokeIcon(`<path d="M4 9h3l5-4v14l-5-4H4zM16 9l2 3-2 3m3-8 3 5-3 5"/>`),
	iconVolumeLow: strokeIcon(`<path d="M4 9h3l5-4v14l-5-4H4zM16 9l2 3-2 3"/>`),
	iconMute:      strokeIcon(`<path d="M4 9h3l5-4v14l-5-4H4zm12 1 4 4m0-4-4 4"/>`),
	iconLyrics:    strokeIcon(`<path d="M4 5h16v13H9l-5 3zm4 5h8m-8 4h5"/>`),
	iconRecent:    strokeIcon(`<path d="M6 7a8 8 0 1 1-2 6M6 3v5H2m10-1v6l4 2"/>`),
}

func iconForPack(pack string, svg *ui.SVG) *ui.SVG {
	var symbols map[*ui.SVG]*ui.SVG
	switch pack {
	case "rounded":
		symbols = roundedSymbols
	case "instrument":
		symbols = instrumentMarks
	case "studio-line":
		symbols = studioLineSymbols
	}
	if alternative := symbols[svg]; alternative != nil {
		return alternative
	}
	return svg
}

func identityIcon(c *ui.Context, svg *ui.SVG) ui.Element {
	return ui.Icon(c, iconForPack(c.Theme().IconPack, svg))
}
