package app

import (
	"github.com/egoist/mygo/ui"
	"testing"
	"time"
)

func TestStatsCardDisplaysInlineCountAndMinutes(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			a := newTestApp()
			a.settings = defaultSettings()
			opened := 0
			item := statsRankItem{id: "fixture", title: "Demo song", count: 3, heard: 7*time.Minute + 10*time.Second, open: func() { opened++ }}
			v := ui.NewTester(func(c *ui.Context) {
				a.pal = paletteFor(c.Theme())
				ui.Column(c).Width(170).Padding(10).Children(func() {
					a.statsRankCard(c.Key("ranked"), item)
				})
			}, 360, 420)
			if lang == "ar" {
				v.SetDirection(ui.RightToLeft)
			}
			v.Frame()
			if got := statsRankMeta(item); !v.HasText(got) || v.HasText(statsListened(item.heard)) {
				t.Fatalf("missing compact count and time: %q", got)
			}
			for _, label := range []string{"Listening details", "تفاصيل الاستماع"} {
				if _, ok := v.AccessByRole(ui.RoleButton, label); ok {
					t.Fatal("unwanted details button", label)
				}
			}
			if err := v.Click("Demo song"); err != nil {
				t.Fatal(err)
			}
			if opened != 1 {
				t.Fatalf("primary card action count: %d", opened)
			}
		})
	}
}
