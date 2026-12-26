package app

import (
	"bytes"
	_ "embed"
	"image"
	"image/png"
	"sync"

	"github.com/egoist/mygo/ui"
)

const photoSupplementSide = 64

//go:embed photo-navigation-1.png
var photoNavigationOnePNG []byte

//go:embed photo-navigation-2.png
var photoNavigationTwoPNG []byte

//go:embed photo-navigation-3.png
var photoNavigationThreePNG []byte

//go:embed photo-navigation-4.png
var photoNavigationFourPNG []byte

//go:embed photo-actions-1.png
var photoActionsOnePNG []byte

//go:embed photo-actions-2.png
var photoActionsTwoPNG []byte

//go:embed photo-actions-3.png
var photoActionsThreePNG []byte

//go:embed photo-actions-4.png
var photoActionsFourPNG []byte

//go:embed photographic_hardware_atlas.png
var photoHardwarePNG []byte

//go:embed photographic_visualizer_atlas.png
var photoVisualizerPNG []byte

//go:embed photographic_controls_atlas.png
var photoControlsPNG []byte

//go:embed photo-exit-fullscreen-graphite.png
var photoExitFullScreenPNG []byte

// Order is the row-major order of the verified cutouts in each sheet.
// Unused cells in the last row are deliberately absent from the ID list.
var photoSupplementSpecs = [...]photoSupplementSpec{
	{png: photoNavigationOnePNG, columns: 3, rows: 1, maxBytes: 24 << 10,
		ids: []IconID{iconIDDaily, iconIDCharts, iconIDBrowse},
	},
	{png: photoNavigationTwoPNG, columns: 3, rows: 1, maxBytes: 24 << 10,
		ids: []IconID{iconIDRecent, iconIDUser, iconIDNote},
	},
	{png: photoNavigationThreePNG, columns: 3, rows: 1, maxBytes: 24 << 10,
		ids: []IconID{iconIDDesk, iconIDSidebar, iconIDMini},
	},
	{png: photoNavigationFourPNG, columns: 3, rows: 1, maxBytes: 24 << 10,
		ids: []IconID{iconIDMore, iconIDPlus, iconIDCheck},
	},
	{png: photoActionsOnePNG, columns: 3, rows: 1, maxBytes: 24 << 10,
		ids: []IconID{iconIDX, iconIDTrash, iconIDEdit},
	},
	{png: photoActionsTwoPNG, columns: 3, rows: 1, maxBytes: 24 << 10,
		ids: []IconID{iconIDLink, iconIDCopy, iconIDLock},
	},
	{png: photoActionsThreePNG, columns: 3, rows: 1, maxBytes: 24 << 10,
		ids: []IconID{iconIDUnlock, iconIDDown, iconIDBack},
	},
	{png: photoActionsFourPNG, columns: 3, rows: 1, maxBytes: 24 << 10,
		ids: []IconID{iconIDForward, iconIDSleepTimer, iconIDCoverMode},
	},
	{png: photoHardwarePNG, columns: 4, rows: 3, maxBytes: 80 << 10,
		ids: []IconID{
			iconIDComputer, iconIDPhone, iconIDTablet, iconIDSpeaker, iconIDTV,
			iconIDTaskbarPlayer, iconIDHeadset, iconIDStop, iconIDRadio, iconIDTurntableMode,
			iconIDCassetteMode, iconIDRecordMode,
		},
	},
	{png: photoVisualizerPNG, columns: 3, rows: 3, maxBytes: 64 << 10,
		ids: []IconID{
			iconIDDiscMode, iconIDSpectrum, iconIDDeepGlassMode, iconIDPrismMode, iconIDSleeveMode,
			iconIDEtchedDeck, iconIDMaterialDeck, iconIDOpenNowPlaying, iconIDListeningConsole,
		},
	},
	{png: photoControlsPNG, columns: 8, rows: 4, maxBytes: 112 << 10,
		ids: []IconID{
			iconIDSort, iconIDThumb, iconIDComment, iconIDExpand, iconIDShrink,
			iconIDFullScreen, iconIDMinus, iconIDUpDown, iconIDSignOut, iconIDMoveUp,
			iconIDMoveDown, iconIDSidebarArrowLeft, iconIDSidebarArrowRight, iconIDSidebarRecentDown, iconIDSidebarRecentUp,
			iconIDArtistWebsite, iconIDLyricQuote, iconIDSparkleSettings, iconIDTuneSettings, iconIDDatabaseSettings,
			iconIDInfoSettings, iconIDKeyboardSettings, iconIDTrackMoment, iconIDPlayingIndicator, iconIDResizeGrip,
			iconIDReorderGrip,
		},
	},
	{png: photoExitFullScreenPNG, columns: 1, rows: 1, maxBytes: 4 << 10,
		ids: []IconID{iconIDExitFullScreen},
	},
}

type photoSupplementSpec struct {
	png                     []byte
	columns, rows, maxBytes int
	ids                     []IconID
}

type photoSupplementCell struct {
	source image.Image
	once   sync.Once
	bitmap *ui.Bitmap
}

type photoSupplementSlot struct {
	load  func() []photoSupplementCell
	index int
}

// Construct only the metadata index at startup. Neither the picker nor a
// non-Photo theme decodes any PNG. A first consumer decodes just its bounded
// sheet, and native callers don't build in-app bitmaps they don't need.
var photoSupplementByID = newPhotoSupplementIndex(photoSupplementSpecs[:], decodePhotoSupplement)

func newPhotoSupplementIndex(specs []photoSupplementSpec, decode func(photoSupplementSpec) []photoSupplementCell) map[IconID]photoSupplementSlot {
	slots := make(map[IconID]photoSupplementSlot)
	for _, spec := range specs {
		if !validPhotoSupplementDimensions(spec) {
			panic("invalid Photo icon sheet metadata")
		}
		load := sync.OnceValue(func() []photoSupplementCell { return decode(spec) })
		for i, id := range spec.ids {
			if iconDefaultsByID[id] == nil || legacyPhotoIconAuthored(id) || slots[id].load != nil {
				panic("invalid or duplicate Photo supplement role: " + string(id))
			}
			slots[id] = photoSupplementSlot{load: load, index: i}
		}
	}
	return slots
}

func validPhotoSupplementDimensions(spec photoSupplementSpec) bool {
	return spec.columns > 0 && spec.columns <= 8 && spec.rows > 0 && spec.rows <= 4 &&
		spec.maxBytes > 0 && spec.maxBytes <= 128<<10 &&
		len(spec.ids) > 0 && len(spec.ids) <= spec.columns*spec.rows
}

func decodePhotoSupplement(spec photoSupplementSpec) []photoSupplementCell {
	if !validPhotoSupplementDimensions(spec) || len(spec.png) == 0 || len(spec.png) > spec.maxBytes {
		return nil
	}
	w, h := spec.columns*photoSupplementSide, spec.rows*photoSupplementSide
	cfg, err := png.DecodeConfig(bytes.NewReader(spec.png))
	if err != nil || cfg.Width != w || cfg.Height != h {
		return nil
	}
	decoded, err := png.Decode(bytes.NewReader(spec.png))
	if err != nil {
		return nil
	}
	sheet, ok := decoded.(photoAtlasImage)
	if !ok || decoded.Bounds() != image.Rect(0, 0, w, h) {
		return nil
	}
	cells := make([]photoSupplementCell, len(spec.ids))
	for i := range cells {
		x, y := i%spec.columns*photoSupplementSide, i/spec.columns*photoSupplementSide
		cells[i].source = sheet.SubImage(image.Rect(x, y, x+photoSupplementSide, y+photoSupplementSide))
	}
	return cells
}

func (s photoSupplementSlot) resolve(native bool) iconResolution {
	cells := s.load()
	if s.index < 0 || s.index >= len(cells) || cells[s.index].source == nil {
		return iconResolution{fallback: iconFallbackAsset}
	}
	c := &cells[s.index]
	if native {
		return iconResolution{raster: c.source}
	}
	c.once.Do(func() { c.bitmap = ui.NewBitmap(c.source) })
	if c.bitmap == nil {
		return iconResolution{fallback: iconFallbackAsset}
	}
	return iconResolution{bitmap: c.bitmap}
}

func legacyPhotoIconAuthored(id IconID) bool {
	if _, ok := photoTransportSlots[id]; ok {
		return true
	}
	_, ok := photoTiles[iconDefaultsByID[id]]
	return ok
}

func photoIconAuthored(id IconID) bool {
	return legacyPhotoIconAuthored(id) || photoSupplementByID[id].load != nil
}
