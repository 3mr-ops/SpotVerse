package app

import (
	"fmt"
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/spotify"
)

func TestFrostedSidebarScrollbarGeometry(t *testing.T) {
	p := liquidGlassTheme.colors()
	for _, padding := range []float32{8, 14} {
		for _, hc := range []bool{false, true} {
			s, inset := frostedSidebarScrollbar(p, padding, hc)
			gap := padding - 6 + inset + (s.TrackWidth-s.ThumbWidth)/2 - frostedSidebarInsetX
			if gap < 8 || s.TrackWidth != 12 || s.Radius != s.ThumbWidth/2 {
				t.Fatalf("rim clearance %.1f or scrollbar geometry %+v (padding=%v, HC=%v)", gap, s, padding, hc)
			}
			if hc && s.Thumb != p.text || !hc && (s.Thumb != p.accent.Alpha(.36) || s.Hover != p.accent.Alpha(.54)) {
				t.Fatal("wrong contrast/color policy")
			}
		}
	}
}

func TestFrostedSidebarScrollbarRenderedDragENARZoom(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			rtl := lang == "ar"
			a := sidebarTestFixture(lang)
			a.settings.AppTheme = liquidGlassThemeID
			a.settings.GlassIntensity = .75
			for i := range 40 {
				a.mine = append(a.mine, spotify.Playlist{ID: fmt.Sprintf("spotify:playlist:proof-%d", i), Name: fmt.Sprintf("Proof playlist %d", i)})
			}
			width, height := 880, 690
			z := float32(1)
			if rtl {
				width, height = 1120, 780
				z = 1.25
				a.settings.Zoom = 1.25
			}
			tt := ui.NewTester(a.view, width, height)
			if rtl {
				tt.SetDirection(ui.RightToLeft)
			}
			tt.SetPreferences(ui.Preferences{ReduceMotion: true})
			tt.Frame()
			tt.Frame()
			nav := a.collectionSidebarViewport
			if nav.W <= 0 || nav.H <= 0 || a.navScroll.MaxY < 100 {
				t.Fatalf("no overflow in actual sidebar: bounds=%+v scroll=%+v", nav, a.navScroll)
			}
			style, inset := frostedSidebarScrollbar(a.pal, 14, false)
			x := nav.X + nav.W - inset - style.TrackWidth/2
			if rtl {
				x = nav.X + inset + style.TrackWidth/2
			}
			// At offset zero the first thumb starts 2 DIPs inside the inset
			// track. Match the toolkit's proportional length exactly.
			thumbLength := min(max((nav.H-12)*nav.H/(nav.H+a.navScroll.MaxY), 24), nav.H-12)
			y := nav.Y + 6 + thumbLength/2
			if rtl && (x >= float32(width)/(2*z)) == false || !rtl && (x >= a.sidebarSize()) {
				t.Fatalf("thumb not inside logical sidebar: %.1f", x)
			}
			px, py := int(x*z), int(y*z)
			prior := tt.Image().RGBAAt(px, py)
			tt.Move(x*z, y*z)
			tt.Frame()
			after := tt.Image().RGBAAt(px, py)
			if int(after.G)-int(prior.G) < 15 || int(after.B)-int(prior.B) < 15 {
				t.Fatalf("thumb did not paint at inset location %d,%d: %v -> %v", px, py, prior, after)
			}
			saveTestFrame(t, tt, "sidebar-scrollbar-"+lang+".png")
			tt.Press(x*z, y*z)
			tt.Move(x*z, (y+64)*z)
			tt.Release(x*z, (y+64)*z)
			tt.Frame()
			if a.navScroll.Y < 20 {
				t.Fatalf("inset thumb is no longer draggable: offset %.1f", a.navScroll.Y)
			}
			before := a.navScroll.Y
			tt.Scroll((nav.X+nav.W/2)*z, (nav.Y+80)*z, 0, 50)
			tt.Frame()
			if a.navScroll.Y <= before || math.IsNaN(float64(a.navScroll.Y)) {
				t.Fatalf("wheel did not scroll after drag: %.1f -> %.1f", before, a.navScroll.Y)
			}
		})
	}
}
