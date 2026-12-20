package app

import (
	"bytes"
	_ "embed"
	"image"
	"image/png"
	"sync"

	"github.com/egoist/mygo/ui"
)

const (
	photographicIconPack = "photographic"
	photoTileSide        = 96
	photoTileColumns     = 3
	photoTileCount       = 9
)

// Only the original optical cutouts that retain their silhouette on both
// dark and light surfaces are packed. The spare Pause and edge-stop
// studies aren't used: those real rubber parts disappeared on charcoal,
// which could make Next look like Play. The native marks stay available.
//
//go:embed photographic_icons_atlas.png
var photoAtlasPNG []byte

var photoTiles = map[*ui.SVG]int{
	iconPlay:     0,
	iconQueue:    1,
	iconLyrics:   2,
	folderIcon:   3,
	iconSearch:   4,
	iconHome:     5,
	iconDevice:   6,
	iconSettings: 7,
	iconListen:   8,
}

type photoAtlasImage interface {
	SubImage(image.Rectangle) image.Image
}

func decodePhotographicAtlas() photoAtlasImage {
	img, err := png.Decode(bytes.NewReader(photoAtlasPNG))
	if err != nil || img.Bounds() != image.Rect(0, 0, photoTileSide*photoTileColumns, photoTileSide*photoTileColumns) {
		return nil
	}
	sheet, _ := img.(photoAtlasImage)
	return sheet
}

func photoSourceRectangle(i int) image.Rectangle {
	x, y := i%photoTileColumns*photoTileSide, i/photoTileColumns*photoTileSide
	return image.Rect(x, y, x+photoTileSide, y+photoTileSide)
}

var photoIconBitmaps = sync.OnceValue(func() *[photoTileCount]*ui.Bitmap {
	sheet := decodePhotographicAtlas()
	if sheet == nil {
		return nil
	}
	var tiles [photoTileCount]*ui.Bitmap
	for i := range tiles {
		tiles[i] = ui.NewBitmap(sheet.SubImage(photoSourceRectangle(i)))
	}
	return &tiles
})

// Native adapters encode their small menu/thumbnail images once. The UI
// never needs to hold this original pixel sheet unless a native host uses it.
var nativePhotoAtlas = sync.OnceValue(decodePhotographicAtlas)

func nativePhotoIconImage(i int) image.Image {
	if i < 0 || i >= photoTileCount {
		return nil
	}
	if sheet := nativePhotoAtlas(); sheet != nil {
		return sheet.SubImage(photoSourceRectangle(i))
	}
	return nil
}

// The regular themed SVG is always the fallback, so High Contrast never
// depends on the album beneath an icon. One immutable image per mapped
// mark is decoded only when this pack is selected and actually paints it.
func photographicIcon(c *ui.Context, mark *ui.SVG) *ui.Bitmap {
	if c.Theme().IconPack != photographicIconPack || c.Preferences().HighContrast {
		return nil
	}
	slot, ok := photoTiles[mark]
	if !ok {
		return nil
	}
	if tiles := photoIconBitmaps(); tiles != nil {
		return tiles[slot]
	}
	return nil
}
