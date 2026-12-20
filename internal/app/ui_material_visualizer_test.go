package app

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
)

// Material is reachable in the normal gallery and uses the real controls
// without changing the app theme or replacing narrower Vertical Player.
func TestStandaloneMaterialVisualizer(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			rtl := lang == "ar"
			a := portraitTestApp(rtl)
			theme := "studio-paper"
			if rtl {
				theme = "midnight"
			}
			a.settings.AppTheme = theme
			a.settings.LyricsLanguage = "off"
			a.settings.Fog = false
			a.settings.Smoke = false
			tt := ui.NewTester(a.view, 1110, 730)
			if rtl {
				tt.SetDirection(ui.RightToLeft)
				tt.SetTitleBar(ui.TitleBar{Left: 138})
			} else {
				tt.SetTitleBar(ui.TitleBar{Right: 138})
			}
			tt.SetPreferences(ui.Preferences{ReduceMotion: true})
			tt.Move(490, 200)
			tt.Frame()
			tt.Advance(time.Second)
			tt.Frame()
			click(t, tt, l10n.T("Visualizer"))
			click(t, tt, l10n.T("Material 3"))
			tt.Advance(time.Second)
			tt.Frame()
			if a.settings.AppTheme != theme || a.lyricsVisualizerMode() != materialDeckMode || !a.materialPlayerActive(1110, 730) || a.verticalPlayer.pending {
				t.Fatal("gallery selection changed the app theme or did not select Material's player")
			}
			if !albumVisualizerModeAllowed(materialDeckMode) {
				t.Fatal("standalone Material cannot be chosen per album")
			}
			tt.SetSize(790, 570)
			tt.Frame()
			tt.Advance(time.Second)
			tt.Frame()
			play, playOK := tt.Find(l10n.T("Play/Pause"))
			volume, volumeOK := tt.Find(l10n.T("Volume"))
			if !playOK || !volumeOK || play.H < 48 || play.X < 0 || play.X+play.W > 791 || volume.Y+volume.H > 571 || volume.Y < play.Y+play.H {
				t.Fatalf("unreachable compact Material controls: %+v %+v", play, volume)
			}
			saveTestFrame(t, tt, "material-gallery-compact-"+lang+".png")
			tt.ClickAt(volume.X+volume.W*.74, volume.Y+volume.H*.5)
			if a.volume < .62 || a.volume > .86 {
				t.Fatalf("volume did not update: %.2f", a.volume)
			}
			tt.SetSize(540, 720)
			tt.Frame()
			if !a.portraitShowing || a.settings.LyricsVisualizer != materialDeckMode {
				t.Fatal("compact Vertical Player displaced the saved Material choice")
			}
			tt.SetSize(1110, 730)
			tt.Frame()
			tt.Advance(time.Second)
			tt.Frame()
			click(t, tt, l10n.T("Stage"))
			if a.npPane != paneStage || a.materialPlayerActive(1110, 730) {
				t.Fatal("Material displaced the separately selected Stage")
			}
		})
	}
}
