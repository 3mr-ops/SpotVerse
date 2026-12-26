package app

import (
	"image"
	"io"
	"sync"
	"sync/atomic"
	"testing"
)

var registerRenditionProbe sync.Once
var renditionProbeDecodes atomic.Uint32

// Count actual decoder invocations on the same entry point as a fetched cover.
// The unique signature means no other input or concurrently running decoder is affected.
func TestNativeRenditionOnlyDecodesOnce(t *testing.T) {
	const magic = "spotverse/test-native-rendition"
	registerRenditionProbe.Do(func() {
		image.RegisterFormat("spotverse-test-native-rendition", magic, func(io.Reader) (image.Image, error) {
			renditionProbeDecodes.Add(1)
			return image.NewRGBA(image.Rect(0, 0, 11, 7)), nil
		}, func(io.Reader) (image.Config, error) {
			return image.Config{Width: 11, Height: 7}, nil
		})
	})
	for _, want := range []int{0, 11, 320} {
		start := renditionProbeDecodes.Load()
		bmp, src, err := decodeArt([]byte(magic), want)
		if err != nil {
			t.Fatal(err)
		}
		if got := renditionProbeDecodes.Load() - start; got != 1 {
			t.Fatalf("want=%d: decoded %d times", want, got)
		}
		if w, h := bmp.Size(); w != 11 || h != 7 || src.Bounds() != image.Rect(0, 0, 11, 7) {
			t.Fatalf("want=%d: changed native dimensions", want)
		}
	}
}
