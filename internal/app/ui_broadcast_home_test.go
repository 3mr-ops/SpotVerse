package app

import (
	"math"
	"testing"
)

func TestBroadcastGridGeometryNoGuttersOrClippedPicks(t *testing.T) {
	for _, width := range []float32{320, 420, 659, 660, 719, 720, 880, 939, 940, 1000, 1360, 1800} {
		for choices := 0; choices <= shortcutsMax-1; choices++ {
			g := broadcastGeometry(width, choices)
			w := g.heroW
			for _, col := range []float32{g.picksW, g.libraryW} {
				if col > 0 {
					w += col + g.gap
				}
			}
			if math.Abs(float64(w-width)) > .01 || g.heroW <= 0 || g.height < 238 || g.height > 328 {
				t.Fatalf("grid clipped or underfilled its board at %g, %d choices: %+v", width, choices, g)
			}
			if g.libraryW > 0 && g.libraryW < 180 || g.picksW > 0 && g.picksW < 270 {
				t.Fatalf("unreadable narrow column at %g, %d choices: %+v", width, choices, g)
			}
			if choices < 2 && g.picksW > 0 || width < 660 && (g.picksW > 0 || g.libraryW > 0) {
				t.Fatalf("empty or narrow layout should put shelves in the next row: %+v", g)
			}
		}
	}
}
