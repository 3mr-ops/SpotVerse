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
	photoTransportSide  = 64
	photoTransportCols  = 4
	photoTransportRows  = 3
	photoTransportCount = photoTransportCols * photoTransportRows
)

// These are twelve individually cropped original metal and enamel cutouts.
// The pack remains partial and continues to use SVG for unmatched roles.
//
//go:embed photographic_transport_atlas.png
var photoTransportAtlasPNG []byte

var photoTransportSlots = map[IconID]int{
	iconIDPause:        0,
	iconIDPrev:         1,
	iconIDNext:         2,
	iconIDShuffle:      3,
	iconIDSmartShuffle: 4,
	iconIDRepeat:       5,
	iconIDRepeat1:      6,
	iconIDVolume:       7,
	iconIDVolumeLow:    8,
	iconIDMute:         9,
	iconIDHeart:        10,
	iconIDHeartFill:    11,
}

func photoTransportRect(i int) image.Rectangle {
	x, y := i%photoTransportCols*photoTransportSide, i/photoTransportCols*photoTransportSide
	return image.Rect(x, y, x+photoTransportSide, y+photoTransportSide)
}

// Window and native host share one small decode, with immutable cropped views.
// The normal in-app bitmaps aren't constructed unless that context paints them.
var photoTransportImages = sync.OnceValue(func() *[photoTransportCount]image.Image {
	img, err := png.Decode(bytes.NewReader(photoTransportAtlasPNG))
	if err != nil || img.Bounds() != image.Rect(0, 0, photoTransportSide*photoTransportCols, photoTransportSide*photoTransportRows) {
		return nil
	}
	sheet, ok := img.(photoAtlasImage)
	if !ok {
		return nil
	}
	var images [photoTransportCount]image.Image
	for i := range images {
		images[i] = sheet.SubImage(photoTransportRect(i))
	}
	return &images
})

var photoTransportBitmaps = sync.OnceValue(func() *[photoTransportCount]*ui.Bitmap {
	images := photoTransportImages()
	if images == nil {
		return nil
	}
	var bitmaps [photoTransportCount]*ui.Bitmap
	for slot, img := range images {
		bitmaps[slot] = ui.NewBitmap(img)
	}
	return &bitmaps
})

func resolvePhotographicAsset(id IconID, native bool) iconResolution {
	if slot, ok := photoTransportSlots[id]; ok {
		if native {
			if images := photoTransportImages(); images != nil {
				return iconResolution{raster: images[slot]}
			}
		} else if tiles := photoTransportBitmaps(); tiles != nil && tiles[slot] != nil {
			return iconResolution{bitmap: tiles[slot]}
		}
		return iconResolution{fallback: iconFallbackAsset}
	}
	slot, ok := photoTiles[iconDefaultsByID[id]]
	if !ok {
		if supplement := photoSupplementByID[id]; supplement.load != nil {
			return supplement.resolve(native)
		}
		return iconResolution{fallback: iconFallbackUnmapped}
	}
	if native {
		if raster := nativePhotoIconImage(slot); raster != nil {
			return iconResolution{raster: raster}
		}
	} else if tiles := photoIconBitmaps(); tiles != nil && tiles[slot] != nil {
		return iconResolution{bitmap: tiles[slot]}
	}
	return iconResolution{fallback: iconFallbackAsset}
}
