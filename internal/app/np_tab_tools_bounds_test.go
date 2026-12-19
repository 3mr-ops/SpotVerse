package app

import (
	"github.com/egoist/mygo/ui"
	"testing"
	"time"
	"vinyl/internal/l10n"
)

func TestPaneTabToolsRespectCaptionAndCenter(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			rtl := lang == "ar"
			a := portraitTestApp(rtl)
			a.settings.LyricsTheme = "dark"
			a.settings.Fog = false
			v := ui.NewTester(a.view, 760, 800)
			if rtl {
				v.SetDirection(ui.RightToLeft)
				v.SetTitleBar(ui.TitleBar{Left: 138})
			} else {
				v.SetTitleBar(ui.TitleBar{Right: 138})
			}
			v.SetPreferences(ui.Preferences{ReduceMotion: true})
			for _, w := range []int{760, 890, 1100} {
				v.SetSize(w, 800)
				v.Move(float32(w/2), 200)
				v.Frame()
				v.Advance(time.Second)
				tabs, ok := v.Find(l10n.T("Stage"))
				if !ok || tabs.X+tabs.W/2 < float32(w)/2-1 || tabs.X+tabs.W/2 > float32(w)/2+1 {
					t.Fatalf("%s/%d displaced stage: %+v", lang, w, tabs)
				}
				labels := []string{lyricsName(a.pl.Current()), l10n.T("Stage"), l10n.T("List"), l10n.T("Sleep timer"), l10n.T("Lyric Quote Studio"), l10n.T("Close Now Playing"), l10n.T("Full screen")}
				if w >= 820 {
					labels = append(labels, l10n.T("Find in lyrics"))
				}
				var used []ui.Rect
				for _, s := range labels {
					r, found := v.Find(s)
					if !found || r.X < 0 || r.X+r.W > float32(w)+1 || r.Y < 0 {
						t.Fatalf("%d: %s out of reach: %+v", w, s, r)
					}
					if r.Y < 40 && ((!rtl && r.X+r.W > float32(w-138)) || (rtl && r.X < 138)) {
						t.Fatalf("%d: %s under caption: %+v", w, s, r)
					}
					for _, b := range used {
						if r.X < b.X+b.W-.5 && b.X < r.X+r.W-.5 && r.Y < b.Y+b.H-.5 && b.Y < r.Y+r.H-.5 {
							t.Fatalf("%d: %s overlaps another control: %+v %+v", w, s, r, b)
						}
					}
					used = append(used, r)
				}
				if err := v.Click(l10n.T("Sleep timer")); err != nil || !a.sleepTimer.popup {
					t.Fatalf("%d: can't open timer", w)
				}
				v.Key(0, ui.KeyEscape)
				v.Frame()
				if a.sleepTimer.popup {
					t.Fatal("Escape did not dismiss timer")
				}
			}
		})
	}
}
