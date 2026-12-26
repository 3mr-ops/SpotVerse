package app

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
)

const pinpointIconPack = "pinpoint"

// Pinpoint's icons are true circular apertures laid out on a coarse grid,
// not raster stair steps. Each symbol is assembled into a static SVG once.
// Large apertures convey the shape at 17 DIPs, with room between dots.
func pointMark(rows ...string) *ui.SVG {
	var paths strings.Builder
	for y, row := range rows {
		for x, cell := range row {
			if cell == 'o' {
				fmt.Fprintf(&paths, `<circle cx="%d" cy="%d" r="1.25"/>`, 3+x*3, 3+y*3)
			}
		}
	}
	return fillIcon(paths.String())
}

func pointMirror(rows ...string) *ui.SVG {
	for i, row := range rows {
		var flipped [7]byte
		for j := range flipped {
			flipped[j] = row[len(row)-1-j]
		}
		rows[i] = string(flipped[:])
	}
	return pointMark(rows...)
}

var pinpointGlyphs = map[*ui.SVG]*ui.SVG{
	iconPlay: pointMark(
		"..o....", "..oo...", "..ooo..", "..oooo.", "..ooo..", "..oo...", "..o...."),
	iconPause: pointMark(
		".......", ".oo.oo.", ".oo.oo.", ".oo.oo.", ".oo.oo.", ".oo.oo.", "......."),
	iconNext: pointMark(
		".......", ".o...o.", ".oo..o.", ".ooo.o.", ".oo..o.", ".o...o.", "......."),
	iconPrev: pointMirror(
		".......", ".o...o.", ".oo..o.", ".ooo.o.", ".oo..o.", ".o...o.", "......."),
	iconStop: pointMark(
		".......", ".ooooo.", ".ooooo.", ".ooooo.", ".ooooo.", ".ooooo.", "......."),
	iconVolume: pointMark(
		"...o.o.", "..oo..o", "oooo.o.", "o..o.oo", "oooo.o.", "..oo..o", "...o.o."),
	iconVolumeLow: pointMark(
		".......", "...o...", "..oo...", "oooo.o.", "oooo..o", "..oo.o.", "...o..."),
	iconMute: pointMark(
		".......", "...o...", "..ooo.o", "oooo.o.", "ooooo.o", "..oo...", "...o..."),
	iconHome: pointMark(
		"...o...", "..o.o..", ".o...o.", "o.....o", ".o.o.o.", ".o.o.o.", ".oo.oo."),
	iconSearch: pointMark(
		".ooo...", "o...o..", "o...o..", "o...o..", ".ooo.o.", ".....o.", "......o"),
	folderIcon: pointMark(
		".......", ".oo....", "o..ooo.", "o.....o", "o.ooo.o", "o.....o", ".ooooo."),
	iconQueue: pointMark(
		".ooooo.", ".......", ".oooo..", ".......", ".ooo.o.", ".....oo", ".ooo.o."),
	iconLyrics: pointMark(
		".ooooo.", "o.....o", "o.ooo.o", "o.....o", "o.oo..o", ".ooooo.", "..o...."),
	iconDevice: pointMark(
		".ooooo.", "o.....o", "o..oo.o", "o..o..o", ".o.o..o", "....o.o", "....oo."),
	iconSettings: pointMark(
		".......", "ooooooo", "..o....", "ooooooo", "....o..", "ooooooo", "......."),
	iconSpectrum: pointMark(
		"...o...", "...o...", ".o.o...", ".o.o.o.", ".o.o.o.", "...o.o.", "...o..."),
	iconListen: pointMark(
		"...o...", "...o...", ".o.o.o.", "oo.oo.o", ".o.o.o.", "...o...", "...o..."),
	iconHeart: pointMark(
		".oo.oo.", "o..o..o", "o.....o", "o.....o", ".o...o.", "..o.o..", "...o..."),
	iconHeartFill: pointMark(
		".oo.oo.", "ooooooo", "ooooooo", "ooooooo", ".ooooo.", "..ooo..", "...o..."),
	iconMore: pointMark(
		".......", ".......", ".......", "o..o..o", ".......", ".......", "......."),
}
