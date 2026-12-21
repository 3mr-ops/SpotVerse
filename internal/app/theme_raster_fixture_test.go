package app

import (
	"github.com/egoist/mygo/ui"
	"image"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"vinyl/internal/spotify"
)

func matrixProofImage(v *ui.Tester) *image.Gray {
	img := v.Image()
	gray := image.NewGray(img.Bounds())
	draw.Draw(gray, gray.Bounds(), img, img.Bounds().Min, draw.Src)
	return gray
}

func saveMatrixGrayProof(t *testing.T, name string, standard, matrix *image.Gray) {
	t.Helper()
	dir := os.Getenv("NM_FRAMES")
	if dir == "" {
		return
	}
	const gutter = 6
	size := standard.Bounds().Size()
	out := image.NewGray(image.Rect(0, 0, size.X*2+gutter, size.Y))
	draw.Draw(out, image.Rectangle{Max: size}, standard, standard.Bounds().Min, draw.Src)
	draw.Draw(out, image.Rect(size.X+gutter, 0, size.X*2+gutter, size.Y), matrix, matrix.Bounds().Min, draw.Src)
	f, err := os.Create(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	err = png.Encode(f, out)
	closeErr := f.Close()
	if err != nil {
		t.Fatal(err)
	}
	if closeErr != nil {
		t.Fatal(closeErr)
	}
}

func seedMatrixProofCover(a *app, artworkURL string, style int) {
	cover := &artwork{bmp: folderStackSyntheticBitmap(style)}
	for px := 1; px <= 640; px++ {
		a.art.art[regularCoverRequest(artworkURL, px)] = cover
	}
}

func matrixProofShelves(a *app, rtl bool) []spotify.HomeSection {
	title := "After hours"
	names := [...]string{"Quiet signals", "Night roads", "Soft voltage", "Late arrivals", "First light"}
	if rtl {
		title = "بعد منتصف الليل"
		names = [...]string{"إشارات هادئة", "طرق ليلية", "ضوء ناعم", "وصول متأخر", "أول ضوء"}
	}
	out := []spotify.HomeSection{{URI: "spotify:section:matrix-fixture", Title: title, Total: len(names)}}
	for i, name := range names {
		url := "fixture:matrix-shelf-" + string(rune('a'+i))
		seedMatrixProofCover(a, url, i%3)
		list := &spotify.Playlist{ID: "spotify:playlist:MatrixShelf" + string(rune('a'+i)), Name: name, CoverURL: url}
		out[0].Items = append(out[0].Items, spotify.HomeItem{List: list})
	}
	return out
}
