package spotify

import (
	"strings"
	"testing"
)

func TestAppendSizedCoverKeyMatchesExistingCacheKeys(t *testing.T) {
	urls := []string{
		"",
		"https://i.scdn.co/image/ab67706c0000da84112233445566778899001122",
		"https://mosaic.scdn.co/640/ab67616d00001e02112233445566778899001122",
		"https://i.scdn.co/image/ab6761610000e5eb112233445566778899001122",
		"https://i.scdn.co/image/ab67616d0000b273112233445566778899001122",
		"https://image.spotifycdn.com/image/ab67616d0000b273112233445566778899001122",
		"https://example.invalid/x#literal-fragment",
		"https://example.invalid/" + strings.Repeat("x", 400),
	}
	const prefix = "key:"
	for i, url := range urls {
		var scratch [256]byte
		buf := append(scratch[:0], prefix...)
		for _, size := range []int{48, 64, 96, 128, 160, 192, 240, 256, 320, 400, 480, 600, 640, 641} {
			buf = AppendSizedCoverKey(buf[:len(prefix)], url, size)
			if want := prefix + Sized(url, size); string(buf) != want {
				t.Fatalf("format %d at %d: append produced %q, want %q", i, size, buf, want)
			}
		}
	}
}
