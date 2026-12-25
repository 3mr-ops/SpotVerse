package ui

import (
	"image"
	"image/color"
	"testing"
)

func TestBitmapFrostedUsesSmoothCachedAspectCorrectPixels(t *testing.T) {
	makeCover := func(left, right uint8) *image.RGBA {
		im := image.NewRGBA(image.Rect(0, 0, 240, 160))
		for y := range 160 {
			for x := range 240 {
				v := left
				if x >= 120 {
					v = right
				}
				im.SetRGBA(x, y, color.RGBA{v, v / 2, 0, 255})
			}
		}
		return im
	}
	b := NewBitmap(makeCover(0, 240))
	frost := b.Frosted()
	if frost != b.Frosted() || frost == b || frost.w != 96 || frost.h != 64 || frost.pixelated {
		t.Fatalf("blur was not cached, smooth and aspect-correct: %d×%d", frost.w, frost.h)
	}
	sample := func(x int) uint8 { return frost.img.Pix[(frost.w*32+x)*4] }
	vals := map[uint8]bool{}
	for x := 36; x < 60; x++ {
		v := sample(x)
		if x > 36 && v < sample(x-1) {
			t.Fatal("blur edge is not monotonic")
		}
		if v > 0 && v < 240 {
			vals[v] = true
		}
	}
	i := (frost.w*32 + 75) * 4
	if len(vals) < 10 || sample(24) != 0 || frost.img.Pix[i] != 240 ||
		frost.img.Pix[i+1] != 120 || frost.img.Pix[i+2] != 0 || frost.img.Pix[i+3] != 255 {
		t.Fatalf("not enough smooth falloff or cover color changed (%d intermediate values)", len(vals))
	}
	b.Update(makeCover(220, 0))
	if next := b.Frosted(); next == frost || next.img.Pix[0] != 220 {
		t.Fatal("a replaced cover retained its old frosted pixels")
	}
}

func TestFrostedEdgeImmutableVariants(t *testing.T) {
	im := image.NewRGBA(image.Rect(0, 0, 96, 96))
	for y := 0; y < 96; y++ {
		for x := 0; x < 96; x++ {
			im.SetRGBA(x, y, color.RGBA{R: 120, G: 40, B: 200, A: 255})
		}
	}
	b := NewBitmap(im)
	left, right := b.FrostedEdge(true), b.FrostedEdge(false)
	if left == b || right == b || left == right || left != b.FrostedEdge(true) || right != b.FrostedEdge(false) {
		t.Fatal("edge variants not distinct, cached")
	}
	for x := 0; x < 96; x++ {
		p, q := left.img.Pix[x*4:x*4+4], right.img.Pix[(95-x)*4:(95-x)*4+4]
		for k := range 4 {
			if p[k] != q[k] {
				t.Fatal("physical left/right ramps not mirrored")
			}
		}
		for k := range 3 {
			if p[k] > p[3] {
				t.Fatal("non-premultiplied pixel")
			}
		}
	}
	if left.img.Pix[3] != 0 || left.img.Pix[95*4+3] != 255 || left.img.Version() != 1 || right.img.Version() != 1 {
		t.Fatal("wrong fade or unstable version")
	}
	b.Update(im)
	if b.FrostedEdge(true) == left || b.FrostedEdge(false) == right {
		t.Fatal("stale edge cache after image update")
	}
}
