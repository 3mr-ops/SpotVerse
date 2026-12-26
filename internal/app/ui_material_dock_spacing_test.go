package app

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
)

func TestMaterialDesktopDockAdaptiveSpacing(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			rtl := lang == "ar"
			for _, frame := range []themeGeometryFrame{
				{"wide-companion", 1910, 1080},
				{"compact", mainWindowMinWidth, 720},
			} {
				t.Run(frame.name, func(t *testing.T) {
					a, out := materialExpandedFixture(rtl)
					a.settings.Language = lang
					track := a.pl.Current()
					track.Name = themeGeometryTitle
					track.Duration = 7385000 // 123:05, including the third minute digit.
					out.position = 125 * time.Second
					v := materialExpandedTester(a, frame.w, frame.h, rtl, true)
					v.SetScale(1.25)
					v.Frame()
					wide := frame.name == "wide-companion"
					if wide {
						click(t, v, l10n.T("Listening panel"))
						v.Frame()
						if a.materialCompanion.width < 300 {
							t.Fatal("wide dock fixture did not open the actual Listening panel")
						}
					}
					saveTestFrame(t, v, fmt.Sprintf("material-adaptive-dock-%s-%s.png", lang, frame.name))
					target := func(role ui.Role, name string) ui.Rect {
						t.Helper()
						var b ui.Rect
						count := 0
						for _, node := range v.AccessAll() {
							if node.Role == role && node.Name == name && !node.Offscreen &&
								(role == ui.RoleText || node.Focusable) && node.Bounds.Y >= float32(frame.h-playerBarHeight) {
								b, count = node.Bounds, count+1
							}
						}
						if count != 1 || b.W < 14 || b.H < 1 || (role != ui.RoleText && b.H < 14) ||
							b.X < 0 || b.X+b.W > float32(frame.w)+.5 ||
							b.Y < float32(frame.h-playerBarHeight) || b.Y+b.H > float32(frame.h)+.5 {
							t.Fatalf("expected one visible in-footer %q, got %d: %+v", name, count, b)
						}
						return b
					}
					button := func(name string) ui.Rect { return target(ui.RoleButton, l10n.T(name)) }
					info := button("Open Now Playing")
					utility := target(ui.RoleButton, lyricsName(track))
					volume := button("Volume")
					shuffle, prev, play := button("Shuffle"), button("Previous"), button("Play/Pause")
					next, repeat := button("Next"), button("Repeat")
					seek := target(ui.RoleSlider, l10n.T("Playback position"))
					elapsed := target(ui.RoleText, "2:05")
					total := target(ui.RoleText, "123:05")
					xCenter := float32(frame.w) / 2
					outerLeft, outerRight := prev.X-shuffle.X-shuffle.W, repeat.X-next.X-next.W
					coreLeft, coreRight := play.X-prev.X-prev.W, next.X-play.X-play.W
					keyRailGap := seek.Y + seek.H/2 - play.Y - play.H
					t.Logf("Material footer: seek=%+v play=%+v outer=%.2f/%.2f core=%.2f/%.2f center-to-rail=%.2f elapsed=%+v total=%+v",
						seek, play, outerLeft, outerRight, coreLeft, coreRight, keyRailGap, elapsed, total)
					near := func(a, b float32) bool { return a-b > -.55 && a-b < .55 }
					if !near(play.X+play.W/2, xCenter) || !near(seek.X+seek.W/2, xCenter) ||
						!near(outerLeft, outerRight) || !near(coreLeft, coreRight) ||
						coreLeft < 5 || outerLeft < 5 || keyRailGap < 8 {
						t.Errorf("footer center or paired key/effect spacing is wrong: seek=%+v play=%+v", seek, play)
					}
					if (wide && (seek.W < 600 || outerLeft < 16 || coreLeft < 10)) ||
						(!wide && (seek.W < 190 || seek.W > 340 || outerLeft > 10 || coreLeft > 9)) {
						t.Errorf("timeline or transport is not responsive at %d: %.2f-DIP rail", frame.w, seek.W)
					}
					if elapsed.W < 42 || total.W < 42 || elapsed.H > 20 || total.H > 20 ||
						elapsed.X+elapsed.W > seek.X+.5 || total.X < seek.X+seek.W-.5 ||
						(!rtl && (info.X+info.W > elapsed.X || utility.X < total.X+total.W || volume.X < float32(frame.w)-60)) ||
						(rtl && (info.X < total.X+total.W || utility.X+utility.W > elapsed.X || volume.X > 32)) {
						t.Errorf("the long timeline readouts collided with their real wings: title=%+v utility=%+v", info, utility)
					}

					// The longer rail is still the existing seek target. Both
					// locales move left-to-right and only commit upon release.
					initial := out.position
					y := seek.Y + seek.H/2
					v.Press(seek.X+seek.W/4, y)
					v.Move(seek.X+seek.W*.625, y)
					if out.position != initial {
						t.Error("seek committed before release")
					}
					v.Release(seek.X+seek.W*.625, y)
					v.Frame()
					frac := float64(out.position) / float64(a.pl.Duration())
					if frac < .61 || frac > .64 || a.pl.Playing() || out.playCalls != 0 || len(a.art.busy) != 0 {
						t.Errorf("released seek did not stay inert except for time: %.4f, playback=%t, art=%v", frac, a.pl.Playing(), a.art.busy)
					}
					queue := button("Queue")
					v.ClickAt(queue.X+queue.W/2, queue.Y+queue.H/2)
					v.Frame()
					if !a.nowPlaying || a.npPane != paneQueue || a.route.page != pageHome {
						t.Errorf("the original footer Queue action no longer opens the queue")
					}
				})
			}
		})
	}
}
