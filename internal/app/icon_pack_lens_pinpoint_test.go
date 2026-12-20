package app

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
)

func TestLensAndPinpointMaterialsAtActualSize(t *testing.T) {
	marks := [...]*ui.SVG{iconHome, iconSearch, folderIcon, iconQueue, iconLyrics, iconDevice, iconPlay, iconPause}
	const cell, dip = 27, 17
	const wide = cell * len(marks)
	styles := [...]string{"", "studio-line", presscutIconPack, dotMatrixTheme, lensIconPack, pinpointIconPack}
	const rows = len(styles)
	for _, dark := range []bool{false, true} {
		name, bg, ink := "light", ui.RGB(255, 255, 255), ui.RGB(0, 0, 0)
		if dark {
			name, bg, ink = "dark", ink, bg
		}
		t.Run(name, func(t *testing.T) {
			panel := ui.NewTesterWith(func(c *ui.Context) {
				ui.Column(c).Size(float32(wide), float32(cell*rows+55)).Background(bg).Children(func() {
					for _, style := range styles {
						ui.Row(c.Key(style)).Size(float32(wide), cell).Direction(ui.LeftToRight).Children(func() {
							for n, mark := range marks {
								ui.Box(c.Key(n)).Size(cell, cell).Center().Children(func() {
									ui.Icon(c, iconForPack(style, mark)).Size(dip, dip).TextColor(ink)
								})
							}
						})
					}
					// Matching stills of the actual 40-DIP Song ID glyph show
					// what each icon material gains when it has more room.
					ui.Row(c.Key("accent")).Width(float32(wide)).Height(55).Center().Gap(14).Children(func() {
						ui.Icon(c, iconForPack(lensIconPack, iconListen)).Size(40, 40).TextColor(ink)
						ui.Icon(c, iconForPack(pinpointIconPack, iconListen)).Size(40, 40).TextColor(ink)
					})
				})
			}, wide, cell*rows+55, ui.TesterOptions{
				Preferences: ui.Preferences{ReduceMotion: true, HighContrast: true},
			})
			im := panel.Image()
			signal := func(x, y int) int {
				r, _, _, _ := im.At(x, y).RGBA()
				if dark {
					return int(r)
				}
				return 65535 - int(r)
			}
			for newRow := rows - 2; newRow < rows; newRow++ {
				for other := 0; other < newRow; other++ {
					different := 0
					for j := range marks {
						covered, changed := 0, 0
						for y := range cell {
							for x := range cell {
								a, b := signal(j*cell+x, other*cell+y), signal(j*cell+x, newRow*cell+y)
								if max(a, b) > 6500 {
									covered++
								}
								if max(a, b)-min(a, b) > 6500 {
									changed++
								}
							}
						}
						if covered > 0 && changed*100 >= covered*20 {
							different++
						}
					}
					if different < 6 {
						t.Fatalf("%s looks too close to %q at 17 DIPs (%d/%d marks differ)", styles[newRow], styles[other], different, len(marks))
					}
				}
			}
			saveTestFrame(t, panel, "lens-pinpoint-materials-"+name+".png")
		})
	}
}

func TestLensAndPinpointMaterialSetupIsStatic(t *testing.T) {
	for name, set := range map[string]map[*ui.SVG]*ui.SVG{lensIconPack: lensGlyphs, pinpointIconPack: pinpointGlyphs} {
		if len(set) != 20 {
			t.Fatalf("%s is missing core navigation/player marks: %d", name, len(set))
		}
		for source, alt := range set {
			if alt == nil || alt == source || len(alt.Unsupported()) > 0 {
				t.Fatalf("%s has a missing or unsupported material symbol", name)
			}
		}
		var alt *ui.SVG
		if got := testing.AllocsPerRun(30, func() { alt = iconForPack(name, iconListen) }); got != 0 || alt != set[iconListen] {
			t.Fatalf("%s allocates selecting its material: %f", name, got)
		}
	}
}

func TestLensAndPinpointCanBeChosenInActualShell(t *testing.T) {
	for _, tc := range []struct {
		lang string
		w, h int
	}{{"en", 1340, 900}, {"ar", 1060, 810}} {
		t.Run(tc.lang, func(t *testing.T) {
			testLanguage(t, tc.lang)
			a := newTestApp()
			a.settings = defaultSettings()
			a.settings.AppTheme = "midnight"
			a.route = route{page: pageSettings}
			a.settingsSection = settingsAppearance
			v := ui.NewTester(a.view, tc.w, tc.h)
			if tc.lang == "ar" {
				v.SetDirection(ui.RightToLeft)
			}
			v.SetPreferences(ui.Preferences{ReduceMotion: true, HighContrast: true})
			v.Frame()
			v.Frame()
			home, hasHome := v.Find(l10n.T("Made for you"))
			previous, hasPrev := v.Find(l10n.T("Previous"))
			next, hasNext := v.Find(l10n.T("Next"))
			if !hasHome || !hasPrev || !hasNext || previous.X >= next.X {
				t.Fatal("expected labeled navigation and physical transport controls")
			}
			open := func() {
				t.Helper()
				button, ok := v.AccessByRole(ui.RolePopUpButton, l10n.T("Icon pack"))
				if !ok || button.Bounds.W <= 0 || button.Bounds.H <= 0 {
					t.Fatalf("icon pack control isn't in view: %+v", button)
				}
				v.ClickAt(button.Bounds.X+button.Bounds.W/2, button.Bounds.Y+button.Bounds.H/2)
				v.Frame()
				if expanded, ok := v.AccessByRole(ui.RolePopUpButton, l10n.T("Icon pack")); !ok || !expanded.Expanded {
					t.Fatal("icon picker didn't open")
				}
			}
			for _, pack := range []struct{ id, label string }{{lensIconPack, "Lens"}, {pinpointIconPack, "Pinpoint"}, {"", "Standard icons"}} {
				open()
				click(t, v, l10n.T(pack.label))
				v.Frame()
				if a.settings.IconPack != pack.id || a.settings.AppTheme != "midnight" {
					t.Fatalf("wrong selection or app theme changed: pack=%q theme=%q", a.settings.IconPack, a.settings.AppTheme)
				}
				for label, before := range map[string]ui.Rect{
					l10n.T("Made for you"): home, l10n.T("Previous"): previous, l10n.T("Next"): next,
				} {
					if got, ok := v.Find(label); !ok || got != before {
						t.Fatalf("%s moved or removed %s: %+v versus %+v", pack.label, label, got, before)
					}
				}
				if pack.id != "" {
					saveTestFrame(t, v, pack.id+"-shell-"+tc.lang+".png")
				}
			}
		})
	}
}
