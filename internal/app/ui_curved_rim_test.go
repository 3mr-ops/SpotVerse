package app

import (
	"fmt"
	"image"
	"testing"

	"github.com/egoist/mygo/ui"
)

// Render actual native painter operations at the same fractional scale as a
// zoomed Windows dock. The legacy strip is retained only as a regression
// fixture, never used in the product.
func TestCurvedRimMatchesRoundedSilhouette(t *testing.T) {
	type paint func(*ui.Painter, ui.Rect)
	for _, scale := range []float32{1, 1.25, 1.5, 2} {
		for _, rtl := range []bool{false, true} {
			t.Run(fmt.Sprintf("%g-rtl=%v", scale, rtl), func(t *testing.T) {
				const radius = float32(31)
				render := func(draw paint, name string) *image.RGBA {
					tt := ui.NewTester(func(c *ui.Context) {
						ui.Box(c).Fill().Background(ui.Hex("#000000")).Children(func() {
							ui.Box(c.Key("floating-rim")).Absolute().Left(10.3).Top(10.6).Width(340).Height(70).DrawOver(draw)
						})
					}, 362, 92)
					tt.SetScale(scale)
					if rtl {
						tt.SetDirection(ui.RightToLeft)
					}
					tt.Frame()
					if name != "" {
						saveTestFrame(t, tt, fmt.Sprintf("rim-%s-%g-%v.png", name, scale, rtl))
					}
					return tt.Image()
				}
				// Full silhouette and exact native stroke support masks.
				silhouette := render(func(p *ui.Painter, r ui.Rect) { p.Fill(r, white, radius) }, "")
				mask := render(func(p *ui.Painter, r ui.Rect) {
					p.Stroke(insetLiquidRect(r, 1.15), white, radius-1.15, 1.45)
				}, "")
				old := render(func(p *ui.Painter, r ui.Rect) {
					d := max(6, radius*.68)
					w := min(r.W*.64, r.W-2*d)
					p.FillGradient(ui.Rect{X: r.X + d, Y: r.Y + 1.15, W: w, H: 1.45},
						ui.LinearGradient{Angle: 90, From: white.Alpha(.81), To: white.Alpha(.02)}, .7)
				}, "before")
				fixed := render(func(p *ui.Painter, r ui.Rect) { liquidEdgeLight(p, r, radius, white, .81) }, "after")
				fixedOutside, oldOutside, oldOffRim, painted, cap, oldCap := 0, 0, 0, 0, 0, 0
				for y := range fixed.Bounds().Dy() {
					for x := range fixed.Bounds().Dx() {
						v, sv, mv := fixed.RGBAAt(x, y).R, silhouette.RGBAAt(x, y).R, mask.RGBAAt(x, y).R
						if old.RGBAAt(x, y).R > 25 {
							if sv == 0 {
								oldOutside++
							}
							if mv == 0 {
								oldOffRim++
							}
							if float32(x)/scale < 30 && float32(y)/scale > 17 && float32(y)/scale < 37 {
								oldCap++
							}
						}
						if v > 0 && mv == 0 {
							fixedOutside++
						}
						if v > 25 {
							painted++
							// The curved cap below the top straight edge must
							// itself contain visible reflected light.
							if float32(x)/scale < 30 && float32(y)/scale > 17 && float32(y)/scale < 37 {
								cap++
							}
						}
					}
				}
				t.Logf("legacy outside silhouette=%d, outside native rim=%d, curved cap=%d; fixed outside native rim=%d, reflected=%d, curved cap=%d", oldOutside, oldOffRim, oldCap, fixedOutside, painted, cap)
				// The old strip can remain inside the outer silhouette while
				// still missing its concentric contour completely in the cap.
				if oldCap != 0 || fixedOutside != 0 || painted < 50 || cap < 4 {
					t.Fatalf("rim no longer follows the rounded silhouette")
				}
			})
		}
	}
}

// chromeTrim keeps its base outline in high contrast and renders the
// reflection on the same concentric curve when enabled; neither affects the
// interior or paints the cut-off corner.
func TestCurvedChromeTrim(t *testing.T) {
	for _, scale := range []float32{1, 1.25, 1.5, 2} {
		t.Run(fmt.Sprint(scale), func(t *testing.T) {
			render := func(flat bool) *image.RGBA {
				tt := ui.NewTester(func(c *ui.Context) {
					ui.Box(c).Fill().Background(ui.Hex("#000000")).Children(func() {
						b := ui.Box(c.Key("chrome-panel")).Absolute().Left(10.3).Top(10.6).Width(260).Height(56)
						chromeTrim(b, 23, flat)
					})
				}, 282, 78)
				tt.SetScale(scale)
				tt.Frame()
				saveTestFrame(t, tt, fmt.Sprintf("chrome-rim-%g-flat=%v.png", scale, flat))
				return tt.Image()
			}
			normal, flat := render(false), render(true)
			normalCap, flatCap := 0, 0
			for y := range normal.Bounds().Dy() {
				for x := range normal.Bounds().Dx() {
					if float32(x)/scale < 31 && float32(y)/scale > 17 && float32(y)/scale < 33 {
						if normal.RGBAAt(x, y).R > 40 {
							normalCap++
						}
						if flat.RGBAAt(x, y).R > 40 {
							flatCap++
						}
					}
				}
			}
			if normalCap < 4 || flatCap < 4 || normal.RGBAAt(int(140*scale), int(36*scale)).R != 0 || normal.RGBAAt(int(11*scale), int(11*scale)).R != 0 {
				t.Fatalf("chrome reflection is not a continuous inside rim (%d/%d)", normalCap, flatCap)
			}
		})
	}
}
