package app

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"image"
	"image/color"
	"image/png"
	"os"
	"testing"
)

func TestVyneroBrandAssetGeometry(t *testing.T) {
	root := "../../resources/"
	master, err := os.ReadFile(root + "brand/vynero-mark.svg")
	if err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256(master)
	if hex.EncodeToString(digest[:]) != "dbf7b5d5d6ab3ba10dce36b4f47f4bbcda53fcecd75d27f4050750c0e1172cdf" {
		t.Fatal("approved vector master changed")
	}
	for _, name := range []string{"icon.svg", "vynero.svg"} {
		raw, err := os.ReadFile(root + name)
		if err != nil || !bytes.Equal(raw, master) {
			t.Fatalf("%s is not exact master: %v", name, err)
		}
	}
	readPNG := func(raw []byte, n int) image.Image {
		t.Helper()
		im, err := png.Decode(bytes.NewReader(raw))
		if err != nil || im.Bounds() != image.Rect(0, 0, n, n) {
			t.Fatalf("invalid %dpx brand PNG: %v", n, err)
		}
		return im
	}
	pix := func(im image.Image, x, y int) color.NRGBA { return color.NRGBAModel.Convert(im.At(x, y)).(color.NRGBA) }
	colored := func(im image.Image, n int) {
		t.Helper()
		if pix(im, 0, 0).A != 0 {
			t.Fatal("should have transparent exterior")
		}
		if got := pix(im, n/2, n/10); got != (color.NRGBA{0x79, 0x05, 0x1f, 255}) {
			t.Fatalf("burgundy field: %v", got)
		}
		if got := pix(im, n/2, 246*n/512); got != (color.NRGBA{0xff, 0xf7, 0xe9, 255}) {
			t.Fatalf("cream spindle: %v", got)
		}
	}
	colored(readPNG(brandPNG, 128), 128)
	trayColor := readPNG(trayIcon, 32)
	if pix(trayColor, 0, 0).A != 0 || pix(trayColor, 16, 2) != (color.NRGBA{0x79, 0x05, 0x1f, 255}) {
		t.Fatal("colored tray loses burgundy field or transparency")
	}
	// At 16pt / 32px, the antialiased cream spindle blends at the pixel edge.
	if c := pix(trayColor, 16, 15); c.R < 230 || c.G < 200 || c.B < 190 || c.A != 255 {
		t.Fatalf("colored tray spindle washed out: %v", c)
	}
	for _, os := range []string{"windows", "linux", "darwin"} {
		raw, template := brandTrayArtwork(os)
		if os == "darwin" {
			if !template || !bytes.Equal(raw, trayTemplateIcon) {
				t.Fatal("macOS tray needs its native contrast template")
			}
		} else if template || !bytes.Equal(raw, trayIcon) {
			t.Fatalf("%s tray needs the color mark", os)
		}
	}
	if brandBitmap() == nil || brandBitmap() != brandBitmap() {
		t.Fatal("brand cache failed")
	}
	tray := readPNG(trayTemplateIcon, 32)
	if pix(tray, 0, 0).A != 0 || pix(tray, 16, 15).A != 0 || pix(tray, 16, 2) != (color.NRGBA{0, 0, 0, 255}) {
		t.Fatal("invalid tray template alpha silhouette")
	}
	ico, err := os.ReadFile(root + "icon.ico")
	if err != nil {
		t.Fatal(err)
	}
	sizes := []int{16, 20, 24, 32, 48, 64, 128, 256}
	if len(ico) < 6+16*len(sizes) || binary.LittleEndian.Uint16(ico[2:4]) != 1 || int(binary.LittleEndian.Uint16(ico[4:6])) != len(sizes) {
		t.Fatal("invalid ICO header")
	}
	for i, n := range sizes {
		start := 6 + 16*i
		entry := ico[start : start+16]
		if int(entry[0]) != n%256 || int(entry[1]) != n%256 || binary.LittleEndian.Uint16(entry[6:8]) != 32 {
			t.Fatalf("invalid ICO frame %d", n)
		}
		length, offset := int(binary.LittleEndian.Uint32(entry[8:12])), int(binary.LittleEndian.Uint32(entry[12:16]))
		if offset < 6+16*len(sizes) || length <= 0 || offset+length > len(ico) {
			t.Fatalf("truncated ICO frame %d", n)
		}
		im := readPNG(ico[offset:offset+length], n)
		if pix(im, 0, 0).A != 0 || pix(im, n/2, n/2).A != 255 {
			t.Fatalf("ICO %d alpha geometry", n)
		}
	}
}
