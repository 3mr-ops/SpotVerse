package app

import (
	"bytes"
	"image/png"
	"testing"
)

// The SpotVerse tray icon needs a visible mark and transparent corners.
func TestTrayIconHasVisibleColorAndTransparency(t *testing.T) {
	img, err := png.Decode(bytes.NewReader(trayIcon))
	if err != nil {
		t.Fatal(err)
	}
	b := img.Bounds()
	if b.Dx() < 16 || b.Dx() != b.Dy() {
		t.Errorf("tray icon dimensions are %dx%d", b.Dx(), b.Dy())
	}
	shown, colored := 0, 0
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			r, g, bl, a := img.At(x, y).RGBA()
			if a > 0 {
				shown++
			}
			if a > 0 && (r != g || g != bl) {
				colored++
			}
		}
	}
	if shown < b.Dx()*b.Dy()/3 || colored == 0 {
		t.Errorf("tray icon is missing its colored mark")
	}
	if _, _, _, a := img.At(b.Min.X, b.Min.Y).RGBA(); a != 0 {
		t.Error("tray icon corner is opaque")
	}
}
