package app

import "testing"

// The two edge magnets follow the selected work area on any side of the main monitor.
func TestDeskSnapLeftRightOnSurroundingMonitors(t *testing.T) {
	areas := []struct {
		label string
		work  deskSnapRect
		dpi   uint32
	}{
		{"left", deskSnapRect{-1920, 70, 0, 1080}, 96},
		{"right", deskSnapRect{1920, -60, 4480, 1330}, 144},
		{"above", deskSnapRect{-300, -1440, 2260, 0}, 192},
		{"below", deskSnapRect{-100, 1080, 1820, 2130}, 120},
	}
	var s deskSnapDrag
	for i, area := range areas {
		w := area.work
		for _, edge := range []struct {
			name  string
			x     int32
			guide deskGuide
		}{{"left", w.left, deskGuideLeft}, {"right", w.right - 420, deskGuideRight}} {
			start := edge.x + int32(9*area.dpi/96)
			top := w.top + 82
			got := s.place(deskSnapRect{start, top, start + 420, top + 180}, w, uintptr(i+1), area.dpi)
			if got.left != edge.x || got.right-got.left != 420 || got.top != top || s.guide != edge.guide {
				t.Errorf("%s monitor, %s edge: %+v guide %d, want left=%d and guide=%d", area.label, edge.name, got, s.guide, edge.x, edge.guide)
			}
			start = edge.x + int32(30*area.dpi/96)
			got = s.place(deskSnapRect{start, top, start + 420, top + 180}, w, uintptr(i+1), area.dpi)
			if got.left != start || s.guide != 0 {
				t.Errorf("%s monitor, %s edge did not release: %+v guide %d", area.label, edge.name, got, s.guide)
			}
		}
	}
}

// A magnet held on one display does not keep a window stuck at a shared seam.
func TestDeskSnapDoesNotCarryEdgeAcrossMonitors(t *testing.T) {
	var s deskSnapDrag
	left := deskSnapRect{-1920, 0, 0, 1040}
	right := deskSnapRect{0, 0, 1920, 1040}
	got := s.place(deskSnapRect{-409, 80, 11, 260}, left, 1, 96)
	if got.right != 0 || s.guide != deskGuideRight {
		t.Fatalf("left display did not snap to seam: %+v guide %d", got, s.guide)
	}
	got = s.place(deskSnapRect{20, 80, 440, 260}, right, 2, 96)
	if got.left != 20 || s.guide != 0 {
		t.Fatalf("source edge carried onto destination: %+v guide %d", got, s.guide)
	}
	got = s.place(deskSnapRect{10, 80, 430, 260}, right, 2, 96)
	if got.left != 0 || s.guide != deskGuideLeft {
		t.Fatalf("destination edge did not acquire independently: %+v guide %d", got, s.guide)
	}
}
