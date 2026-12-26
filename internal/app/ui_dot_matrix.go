package app

import "github.com/egoist/mygo/ui"

const dotMatrixTheme = "dot-matrix"

var (
	matrixRoutingIcon   = strokeIcon(`<rect x="3" y="3" width="18" height="18" rx="3"/><path d="M7 16h10M7 12h3m4 0h3m-10-4h5m4 0h1"/>`)
	matrixFolderIcon    = strokeIcon(`<path d="M3 7h7l2 2h9v10H3zM7 15h2m2 0h2m2 0h2"/>`)
	matrixTransportIcon = strokeIcon(`<path d="M4 19V5h16v14zM10 8l5 4-5 4z"/>`)
	matrixSearchIcon    = strokeIcon(`<circle cx="10" cy="10" r="5.5"/><path d="m14 14 5 5M8 10h4"/>`)
	matrixSettingsIcon  = strokeIcon(`<path d="M4 6h16M4 12h16M4 18h16M8 4v4m8 2v4m-5 2v4"/>`)
)
var matrixGlyphs = map[*ui.SVG]*ui.SVG{
	iconHome: matrixRoutingIcon, iconSearch: matrixSearchIcon, iconSettings: matrixSettingsIcon, folderIcon: matrixFolderIcon,
	iconQueue:  strokeIcon(`<path d="M4 5h16v14H4zm4 4h8m-8 3h8m-8 3h8"/>`),
	iconPlay:   strokeIcon(`<path d="M7 4h3v2h3v2h3v2h3v4h-3v2h-3v2h-3v2H7z"/>`),
	iconPause:  strokeIcon(`<rect x="5" y="4" width="5" height="16"/><rect x="14" y="4" width="5" height="16"/>`),
	iconLyrics: strokeIcon(`<path d="M4 5h16v14H4zm3 4h10M7 12h7m-7 3h4"/>`),
}
