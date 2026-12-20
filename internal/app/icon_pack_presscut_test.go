package app

import (
	"bytes"
	"testing"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
)

// Compare optical silhouettes at display size. A pointer-only assertion
// passes if two packs parse the same triangle into different objects.
func TestPresscutMonochromeSilhouettes(t *testing.T) {
	marks := [...]*ui.SVG{iconHome, folderIcon, iconSearch, iconQueue, iconLyrics, iconDevice, iconPlay, iconPause}
	const cell, dip = 26, 17
	const width = len(marks) * cell
	packs := [...]string{"", "rounded", "studio-line", "instrument", presscutIconPack}
	for _, dark := range []bool{false, true} {
		name, bg, ink := "light", ui.RGB(255, 255, 255), ui.RGB(0, 0, 0)
		if dark {
			name, bg, ink = "dark", ink, bg
		}
		t.Run(name, func(t *testing.T) {
			panel := ui.NewTesterWith(func(c *ui.Context) {
				ui.Column(c).Size(float32(width), float32(cell*len(packs))).Background(bg).Children(func() {
					for _, p := range packs {
						ui.Row(c.Key(p)).Size(float32(width), cell).Direction(ui.LeftToRight).Children(func() {
							for n, mark := range marks {
								ui.Box(c.Key(n)).Size(cell, cell).Center().Children(func() {
									ui.Icon(c, iconForPack(p, mark)).Size(dip, dip).TextColor(ink)
								})
							}
						})
					}
				})
			}, width, cell*len(packs), ui.TesterOptions{
				Preferences: ui.Preferences{ReduceMotion: true, HighContrast: true},
			})
			image := panel.Image()
			inkAt := func(x, y int) bool {
				r, _, _, _ := image.At(x, y).RGBA()
				return (r > 0x7fff) == dark
			}
			const newRow = len(packs) - 1
			for i, old := range packs[:newRow] {
				different := 0
				for j := range marks {
					union, delta := 0, 0
					for y := range cell {
						for x := range cell {
							oldInk := inkAt(j*cell+x, i*cell+y)
							newInk := inkAt(j*cell+x, newRow*cell+y)
							if oldInk || newInk {
								union++
							}
							if oldInk != newInk {
								delta++
							}
						}
					}
					if union > 0 && delta*100 >= union*19 {
						different++
					}
				}
				if different < 6 {
					t.Fatalf("Presscut is only visibly different from %q on %d/%d controls", old, different, len(marks))
				}
			}
			// Center of the Play cutout exposes the actual current surface.
			if inkAt(6*cell+cell/2, newRow*cell+cell/2) {
				t.Fatal("Play is filled over its punched window")
			}
			saveTestFrame(t, panel, "presscut-grayscale-"+name+".png")
		})
	}
}

func TestPresscutKeepsTransportBoundsAndActions(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			if lang == "ar" && l10n.T("Presscut") == "Presscut" {
				t.Fatal("missing Arabic pack name")
			}
			pack := ""
			labels := [...]string{l10n.T("Previous"), l10n.T("Play"), l10n.T("Next")}
			marks := [...]*ui.SVG{iconPrev, iconPlay, iconNext}
			var calls [len(labels)]int
			panel := ui.NewTesterWith(func(c *ui.Context) {
				theme := *c.Theme()
				theme.IconPack = pack
				c.SetTheme(&theme)
				ui.Row(c).Width(156).Height(44).Gap(5).Direction(ui.LeftToRight).AlignItems(ui.Center).
					Background(ui.Hex("#101010")).Children(func() {
					for i, mark := range marks {
						iconButton(c.Key(i), mark, 17, white, labels[i]).OnClick(func() { calls[i]++ })
					}
				})
			}, 156, 44, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			if lang == "ar" {
				panel.SetDirection(ui.RightToLeft)
			}
			var old [len(labels)]ui.Rect
			for i, label := range labels {
				r, ok := panel.Find(label)
				if !ok || i > 0 && r.X <= old[i-1].X {
					t.Fatalf("missing or reordered %q: %+v", label, r)
				}
				old[i] = r
			}
			before := bytes.Clone(panel.Image().Pix)
			pack = presscutIconPack
			panel.Frame()
			if bytes.Equal(before, panel.Image().Pix) {
				t.Fatal("Presscut did not reach actual control widgets")
			}
			for i, label := range labels {
				r, ok := panel.Find(label)
				if !ok || old[i] != r {
					t.Fatalf("changed label or bounds for %q: %v / %v", label, old[i], r)
				}
				if err := panel.Click(label); err != nil {
					t.Fatal(err)
				}
			}
			if calls != [3]int{1, 1, 1} {
				t.Fatalf("wrong actions: %v", calls)
			}
		})
	}
}

func TestPresscutCanBeSelectedInAppearance(t *testing.T) {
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
			v.SetPreferences(ui.Preferences{ReduceMotion: true})
			v.Frame()
			v.Frame()
			open := func() {
				t.Helper()
				// The row heading also says Icon pack; target its actual
				// interactive popup rather than clicking that static label.
				button, ok := v.AccessByRole(ui.RolePopUpButton, l10n.T("Icon pack"))
				if !ok || button.Bounds.W <= 0 || button.Bounds.H <= 0 {
					t.Fatalf("icon pack control isn't in view: %+v", button)
				}
				v.ClickAt(button.Bounds.X+button.Bounds.W/2, button.Bounds.Y+button.Bounds.H/2)
				v.Frame()
				if opened, ok := v.AccessByRole(ui.RolePopUpButton, l10n.T("Icon pack")); !ok || !opened.Expanded {
					t.Fatal("icon picker didn't open")
				}
			}
			open()
			click(t, v, l10n.T("Presscut"))
			v.Frame()
			if a.settings.IconPack != presscutIconPack || a.settings.AppTheme != "midnight" {
				t.Fatalf("Appearance didn't select Presscut independently: theme=%q, pack=%q", a.settings.AppTheme, a.settings.IconPack)
			}
			if !v.HasText(l10n.T("Presscut")) {
				t.Fatal("selected style didn't stay visible in Appearance")
			}
			saveTestFrame(t, v, "presscut-appearance-"+tc.lang+".png")
			open()
			click(t, v, l10n.T("Standard icons"))
			v.Frame()
			if a.settings.IconPack != "" || a.settings.AppTheme != "midnight" {
				t.Fatal("returning to Standard was not reversible")
			}
		})
	}
}
