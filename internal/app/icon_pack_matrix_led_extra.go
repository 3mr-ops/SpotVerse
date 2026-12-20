package app

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
)

// Draw the completed Theme icons as one-ink silhouettes from a seven-by-seven
// LED matrix. The authored patterns are parsed once; each lit cell becomes
// one subpath in the same SVG, not an image or a new widget.
func matrixLEDIcon(pattern string) *ui.SVG {
	const matrixSide, stride = 7, 8
	if len(pattern) != matrixSide*stride-1 {
		panic("invalid LED icon dimensions")
	}
	var outline strings.Builder
	for i, cell := range pattern {
		x, y := i%stride, i/stride
		if x == matrixSide {
			if cell != '/' {
				panic("invalid LED icon row separator")
			}
			continue
		}
		switch cell {
		case '.':
			continue
		case '#':
			fmt.Fprintf(&outline, "M%d %dh2.25v2.25h-2.25z", 2+x*3, 2+y*3)
		default:
			panic("invalid LED icon cell")
		}
	}
	return fillIcon(`<path d="` + outline.String() + `"/>`)
}

var matrixLEDExtraGlyphs = map[IconID]*ui.SVG{
	// Playback and listening history.
	iconIDNext:		matrixLEDIcon("......./#...##./##..##./###.##./##..##./#...##./......."),
	iconIDPrev:		matrixLEDIcon("......./.##...#/.##..##/.##.###/.##..##/.##...#/......."),
	iconIDSmartShuffle:	matrixLEDIcon("#...#.#/.#...#./..#.#.#/...#.../..#.#../.#...##/#...###"),
	iconIDShuffle:		matrixLEDIcon("....#../##...#./..#.###/...#.../..#.#../##...#./....###"),
	iconIDRepeat:		matrixLEDIcon("..####./.##..##/#.....#/......./#.....#/##..##./.####.."),
	iconIDRepeat1:		matrixLEDIcon("..####./.##..##/#..#..#/..##.../#..#..#/##..##./.####.."),
	iconIDVolume:		matrixLEDIcon("...#.../..##.#./####..#/####..#/####..#/..##.#./...#..."),
	iconIDVolumeLow:	matrixLEDIcon("...#.../..##.../####.../####.#./####.../..##.../...#..."),
	iconIDMute:		matrixLEDIcon("...#.../..##.../####.#./#####../####.#./..##.../...#..."),
	iconIDDaily:		matrixLEDIcon(".#...#./#######/#.....#/###.###/#.#.#.#/#.....#/#######"),
	iconIDCharts:		matrixLEDIcon(".....##/.....##/...#.##/...#.##/.#.#.##/.#.#.##/#######"),
	iconIDDesk:		matrixLEDIcon("#######/#.....#/#.###.#/#.#.#.#/#.###.#/#.....#/#######"),
	iconIDListen:		matrixLEDIcon("......./....#../..#.#../.##.#.#/..###.#/..#..##/......."),
	iconIDStop:		matrixLEDIcon("......./.#####./.#####./.#####./.#####./.#####./......."),
	iconIDHeadset:		matrixLEDIcon("..###../.#...#./#.....#/##...##/##...##/.#...#./.....#."),
	iconIDBrowse:		matrixLEDIcon("..###../.#...#./#..##.#/#.###.#/#.##..#/.#...#./..###.."),
	iconIDRecent:		matrixLEDIcon("..###../.#...#./#..#..#/##.#..#/..###.#/.#...#./..###.."),
	iconIDRadio:		matrixLEDIcon(".....#./...##../.#####./#.....#/##.#.##/#..####/.#####."),
	iconIDSleepTimer:	matrixLEDIcon("..#..##/.#...#./#...##./#....../#.....#/.#...#./..###.."),

	// Library actions and badges.
	iconIDSort:		matrixLEDIcon("#####../......./####.#./.....#./###..#./....###/.....#."),
	iconIDLock:		matrixLEDIcon("..###../.#...#./.#...#./#######/#..#..#/#..#..#/#######"),
	iconIDUnlock:		matrixLEDIcon("..###../.#...#./.....#./#######/#..#..#/#..#..#/#######"),
	iconIDNote:		matrixLEDIcon("...###./...#.##/...#.../...#.../.###.../.###.../..#...."),
	iconIDHeart:		matrixLEDIcon(".##.##./#..#..#/#.....#/.#...#./..#.#../...#.../......."),
	iconIDHeartFill:	matrixLEDIcon(".##.##./#######/#######/.#####./..###../...#.../......."),
	iconIDUser:		matrixLEDIcon("..###../..#.#../..###../......./.#####./.#...#./##...##"),
	iconIDTrash:		matrixLEDIcon("..###../#######/......./.#.#.#./.#.#.#./.#...#./.#####."),
	iconIDThumb:		matrixLEDIcon("...#.../...##../.#.#.../.#.###./.#....#/.#....#/.#####."),
	iconIDComment:		matrixLEDIcon(".#####./#.....#/#.#.#.#/#.....#/.#####./..#..../.#....."),
	iconIDPlus:		matrixLEDIcon("......./...#.../...#.../.#####./...#.../...#.../......."),
	iconIDCheck:		matrixLEDIcon("......./......#/.....#./#...#../.#.#.../..#..../......."),
	iconIDX:		matrixLEDIcon("......./.#...#./..#.#../...#.../..#.#../.#...#./......."),
	iconIDMore:		matrixLEDIcon("......./......./......./.#.#.#./......./......./......."),
	iconIDMinus:		matrixLEDIcon("......./......./......./.#####./......./......./......."),
	iconIDCopy:		matrixLEDIcon("#####../#...#../#.#####/#.#...#/###.#.#/..#...#/..#####"),
	iconIDLink:		matrixLEDIcon("....##./...#..#/..#...#/.#.##.#/#...#../#..#.../.##...."),
	iconIDEdit:		matrixLEDIcon(".....##/....#.#/...#.#./..#.#../.#.#.../.##..../.#....."),
	iconIDArtistWebsite:	matrixLEDIcon("#######/#.#.#.#/#.#.#.#/#######/#.#.#.#/#.#.#.#/#######"),
	iconIDLyricQuote:	matrixLEDIcon("#######/#.....#/#.##.##/#.##.##/#.#..##/##....#/#######"),
	iconIDTrackMoment:	matrixLEDIcon(".#####./.#.#.#./.#.#.#./.#.###./.#...#./.#.#.#./..#.#.."),

	// Windows, directional actions and devices.
	iconIDDevice:			matrixLEDIcon("#####../#...#../#.#####/#.#...#/###...#/..#.#.#/..#####"),
	iconIDDown:			matrixLEDIcon("......./......./.#...#./..#.#../...#.../......./......."),
	iconIDBack:			matrixLEDIcon("......./..#..../.#...../#######/.#...../..#..../......."),
	iconIDForward:			matrixLEDIcon("......./....#../.....#./#######/.....#./....#../......."),
	iconIDExpand:			matrixLEDIcon("....###/.....##/....#.#/...#.../#.#..../##...../###...."),
	iconIDMini:			matrixLEDIcon("#######/#.....#/#.....#/#..####/#..#..#/#..#..#/#######"),
	iconIDTaskbarPlayer:		matrixLEDIcon("#######/#.....#/#.....#/#.....#/#######/#.#.#.#/#######"),
	iconIDSidebar:			matrixLEDIcon("#######/#.#...#/###...#/#.#...#/###...#/#.#...#/#######"),
	iconIDShrink:			matrixLEDIcon("#.....#/.#...#./..#.#../..###../..#.#../.#...#./#.....#"),
	iconIDFullScreen:		matrixLEDIcon("###.###/#.....#/#.....#/......./#.....#/#.....#/###.###"),
	iconIDExitFullScreen:		matrixLEDIcon("..#.#../..#.#../###.###/......./###.###/..#.#../..#.#.."),
	iconIDUpDown:			matrixLEDIcon("...#.../..#.#../.#...#./......./.#...#./..#.#../...#..."),
	iconIDSignOut:			matrixLEDIcon("####.../#..#.../#...#../#..###./#...#../#..#.../####..."),
	iconIDComputer:			matrixLEDIcon("#######/#.....#/#.....#/#.....#/#######/...#.../.#####."),
	iconIDPhone:			matrixLEDIcon("..###../.#...#./.#...#./.#...#./.#...#./.#.#.#./..###.."),
	iconIDTablet:			matrixLEDIcon(".#####./.#...#./.#...#./.#...#./.#...#./.#####./..###.."),
	iconIDSpeaker:			matrixLEDIcon(".#####./.#...#./.#.#.#./.#...#./.##.##./.#...#./.#####."),
	iconIDTV:			matrixLEDIcon("#.....#/.#...#./#######/#.....#/#.....#/#######/.#...#."),
	iconIDMoveUp:			matrixLEDIcon("...#.../..###../.#.#.#./...#.../...#.../......./.#####."),
	iconIDMoveDown:			matrixLEDIcon(".#####./......./...#.../...#.../.#.#.#./..###../...#..."),
	iconIDSidebarArrowLeft:		matrixLEDIcon(".#...../##...../.#..#../.#.####/.#..#../##...../.#....."),
	iconIDSidebarArrowRight:	matrixLEDIcon(".....#./.....##/..#..#./####.#./..#..#./.....##/.....#."),
	iconIDSidebarRecentDown:	matrixLEDIcon("#....../###..#./#.....#/###..#./#...#../###..../......."),
	iconIDSidebarRecentUp:		matrixLEDIcon("#....../###.#../#....#./###...#/#....#./###..../......."),
	iconIDListeningConsole:		matrixLEDIcon("#######/#.....#/#.#.#.#/##.##.#/#.#.###/#.#.#.#/#######"),
	iconIDOpenNowPlaying:		matrixLEDIcon("#######/#.....#/#.#...#/#.##..#/#.#...#/#.....#/#######"),

	// Visualizers, settings and physical affordances.
	iconIDCoverMode:	matrixLEDIcon("#######/#.#...#/#....##/#.#.#.#/###...#/#.....#/#######"),
	iconIDTurntableMode:	matrixLEDIcon("#######/#.....#/#.##.##/#.#.#.#/#.##..#/#.....#/#######"),
	iconIDCassetteMode:	matrixLEDIcon("#######/#.....#/#.#.#.#/#.###.#/#.....#/##...##/#######"),
	iconIDRecordMode:	matrixLEDIcon("..###../.#...#./#.....#/#..#..#/#.....#/.#...#./..###.."),
	iconIDDiscMode:		matrixLEDIcon("..###../.#.#.#./#.....#/#..#..#/#.....#/.#.#.#./..###.."),
	iconIDSpectrum:		matrixLEDIcon("...#.../...#.../.#.#.#./.#.#.#./#######/.#.#.#./...#..."),
	iconIDDeepGlassMode:	matrixLEDIcon("..#####/..#...#/#######/#.#...#/#.#####/#...#../#####.."),
	iconIDPrismMode:	matrixLEDIcon("...#.../..#.#../..###../.#.#.#./.#...#./#..#..#/#######"),
	iconIDSleeveMode:	matrixLEDIcon("#####../#...##./#..#..#/#..#..#/#...##./#####../......."),
	iconIDEtchedDeck:	matrixLEDIcon("#######/#.....#/#.##..#/#.#.#.#/#..##.#/#.....#/####.##"),
	iconIDSparkleSettings:	matrixLEDIcon("..#..#./.#.#.#./..#.#.#/.....#./.#...../#.#..../.#....."),
	iconIDTuneSettings:	matrixLEDIcon("..#.#../.#...#./.##.##./..#.#../.#...#./.#.#.#./..#.#.."),
	iconIDDatabaseSettings:	matrixLEDIcon(".#####./#.....#/.#####./#.....#/.#####./#.....#/.#####."),
	iconIDInfoSettings:	matrixLEDIcon("..###../.#...#./#..#..#/#.....#/#..#..#/.#.#.#./..###.."),
	iconIDKeyboardSettings:	matrixLEDIcon("#######/#.....#/#.#.#.#/#.....#/#.###.#/#.....#/#######"),
	iconIDMaterialDeck:	matrixLEDIcon("#######/#.....#/#.###.#/#.#.#.#/#.###.#/#.....#/####.##"),
	iconIDPlayingIndicator:	matrixLEDIcon("......./..#..../..#.#../#.#.#.#/#.#.#.#/#.#.#.#/......."),
	iconIDResizeGrip:	matrixLEDIcon("......./......./......./#######/......./......./......."),
	iconIDReorderGrip:	matrixLEDIcon("......./..#.#../......./..#.#../......./..#.#../......."),

}

func init() {
	registerAppIconExtras(dotMatrixTheme, matrixLEDExtraGlyphs)
}
