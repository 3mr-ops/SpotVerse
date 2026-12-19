package app

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"strings"
	"testing"

	"vinyl/internal/spotify"
)

// Browsing at a high display scale must not fetch masters; opening an
// enlarged cover still opts in to the original.
func TestArtworkOriginalOnlyOnExplicitPreview(t *testing.T) {
	const art = "https://i.scdn.co/image/ab67616d0000b2734cacd8997b3641fca4bbff99"
	if got := regularCoverRequest(art, 1800); !strings.Contains(got, "0000b273") || !strings.HasSuffix(got, "#640") {
		t.Fatalf("ordinary artwork requested an oversized image: %s", got)
	}
	if got := spotify.OriginalCover(art, 1800); !strings.Contains(got, "000082c1") || !strings.HasSuffix(got, "#1800") {
		t.Fatalf("explicit preview no longer opts in to the original: %s", got)
	}
}

// Measure the local decode and downscale cost without network variability.
func BenchmarkArtworkViewDecode(b *testing.B) {
	for _, size := range []int{640, 2000} {
		img := image.NewRGBA(image.Rect(0, 0, size, size))
		draw.Draw(img, img.Bounds(), image.NewUniform(color.RGBA{150, 48, 180, 255}), image.Point{}, draw.Src)
		var data bytes.Buffer
		if err := jpeg.Encode(&data, img, nil); err != nil {
			b.Fatal(err)
		}
		b.Run(fmt.Sprint(size), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if _, _, err := decodeArt(data.Bytes(), 600); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

// Sized CDN renditions and original previews need no local resizing.
// Measure decode + bitmap conversion only, with the same deterministic input.
func BenchmarkArtworkNativeRendition(b *testing.B) {
	img := image.NewRGBA(image.Rect(0, 0, 320, 240))
	for y := 0; y < 240; y++ {
		for x := 0; x < 320; x++ {
			img.SetRGBA(x, y, color.RGBA{byte(x*3 + y), byte((x ^ y) * 7), byte(y*5 - x), 255})
		}
	}
	var encoded bytes.Buffer
	if err := jpeg.Encode(&encoded, img, &jpeg.Options{Quality: 90}); err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	for b.Loop() {
		if _, _, err := decodeArt(encoded.Bytes(), 320); err != nil {
			b.Fatal(err)
		}
	}
}
