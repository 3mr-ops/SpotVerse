package raster

import (
	"github.com/egoist/mygo/internal/scene"
	"testing"
)

func TestMappedCenterVectorsAreExactlyTheSame(t *testing.T) {
	maps := []scene.Affine{
		scene.Affine{}, scene.Scaling(1.3, .7), scene.Rotation(13),
		scene.Projective(.96, .04, .03, 1.08, 4, 8, -.00015, .00012),
		scene.Projective(1, -.04, .02, .98, -10, 12, .003, -.002),
	}
	for i, m := range maps {
		inv, ok := m.Inverse()
		if !ok {
			t.Fatalf("map %d singular", i)
		}
		for _, x := range []float32{-500, -1.5, 0.5, 12.5, 90.5, 700.5, 4096.5} {
			for _, y := range []float32{-23.5, .5, 20.5, 100.5, 1500.5} {
				lx, ly := inv.Point(x, y)
				for _, d := range [][2]float32{{.5, .5}, {.5, -.5}, {1, 0}, {0, 1}} {
					a, b := vectorFromMappedCenter(inv, x, y, lx, ly, d[0], d[1])
					c, e := inv.VectorAt(x, y, d[0], d[1])
					if a != c || b != e {
						t.Fatalf("map %d at (%v,%v) delta %v: (%v,%v) want (%v,%v)", i, x, y, d, a, b, c, e)
					}
				}
			}
		}
	}
}

// Exact rounded-shape coverage on dense samples. Include projections
// whose denominator changes across the shape, translations, flips,
// continuous asymmetric corners and rejected horizon-adjacent maps.
func TestProjectiveInteriorMatchesGeneralCoverage(t *testing.T) {
	r := scene.Rect{X: 18, Y: 12, W: 130, H: 94}
	maps := []scene.Affine{
		scene.Projective(.97, .03, -.01, 1.03, 4, 8, -.00015, .00014),
		scene.Projective(1.05, -.03, .05, .95, 6, -4, .0012, -.0004),
		scene.Projective(-1, .03, .02, .92, 154, 3, .0009, .0002),
		scene.Projective(1, .02, .015, 1, 3, 2, -.006, -.006),
		scene.Translation(1300, -1100).Mul(scene.Projective(.92, .01, .03, 1.02, 6, -2, .0002, .0003)),
	}
	for i, m := range maps {
		inv, ok := m.Inverse()
		if !ok {
			t.Fatalf("map %d singular", i)
		}
		for _, radii := range [][4]float32{{}, {6, 9, 13, 16}, {20, 20, 20, 20}} {
			for _, continuous := range []bool{false, true} {
				shape := newShape(r, scene.Corners(r, radii, continuous))
				c := newTransformedCover(&shape, m, inv)
				fast := 0
				// Sample in the frame via the local rectangle's projected
				// pixels; the actual general path maps these centers back.
				for y := -3; y <= int(r.H)+3; y += 2 {
					for x := -3; x <= int(r.W)+3; x += 2 {
						wx, wy := m.Point(r.X+float32(x)+.5, r.Y+float32(y)+.5)
						lx, ly := inv.Point(wx, wy)
						if c.covers(lx, ly) && c.projective && projectiveInteriorPixel(m, inv, wx, wy, lx, ly) {
							fast++
						}
						a, b := c.at(wx, wy, lx, ly), transformedCoverage(&shape, m, inv, wx, wy)
						if a != b {
							t.Fatalf("map %d at (%v,%v) radii %v continuous %v coverage %v want %v", i, wx, wy, radii, continuous, a, b)
						}
					}
				}
				if i < 2 && fast == 0 {
					t.Fatal("mild projection did not exercise the shortcut")
				}
				if i == 3 && fast != 0 {
					t.Fatal("near-horizon projection should fall back")
				}
			}
		}
	}
}
