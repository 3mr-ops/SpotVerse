package app

import (
	"bytes"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
)

func TestSharedPlayPauseGlyphMotionRendersAndRespectsReducedMotion(t *testing.T) {
	for _, reduced := range []bool{false, true} {
		playing := false
		v := ui.NewTester(func(c *ui.Context) {
			ui.Column(c).Size(55, 55).Background(ui.Hex("#101010")).Children(func() { playButton(c.Key("test"), playing, 32, ui.Hex("#fa5050")) })
		}, 55, 55)
		v.SetPreferences(ui.Preferences{ReduceMotion: reduced})
		v.Frame()
		pixels := func() []byte { return bytes.Clone(v.Image().Pix) }
		play := pixels()
		playing = true
		v.Frame()
		v.Advance(140 * time.Millisecond)
		mid := pixels()
		v.Advance(170 * time.Millisecond)
		pause := pixels()
		if bytes.Equal(play, pause) {
			t.Fatalf("play and pause state rendered identically (reduced=%v, center=%v)", reduced, v.Image().RGBAAt(24, 24))
		}
		if reduced {
			if !bytes.Equal(mid, pause) {
				t.Fatal("reduced motion did not render final glyph immediately")
			}
		} else if bytes.Equal(mid, play) || bytes.Equal(mid, pause) {
			t.Fatal("no intermediate glyph state was painted")
		}
		if !reduced {
			// At halfway, the opposing slide paints glyph ink above and
			// below either resting endpoint, not just a faint crossfade.
			rows := func(p []byte) (top, bottom int) {
				top, bottom = 55, -1
				for y := 0; y < 55; y++ {
					for x := 0; x < 55; x++ {
						i := (55*y + x) * 4
						if p[i] > 43 && p[i] > p[i+1]+12 {
							top, bottom = min(top, y), max(bottom, y)
						}
					}
				}
				return top, bottom
			}
			playTop, playBottom := rows(play)
			pauseTop, pauseBottom := rows(pause)
			midTop, midBottom := rows(mid)
			if midTop >= min(playTop, pauseTop) || midBottom <= max(playBottom, pauseBottom) {
				t.Fatalf("midpoint did not slide in both directions: play %d..%d, pause %d..%d, midpoint %d..%d", playTop, playBottom, pauseTop, pauseBottom, midTop, midBottom)
			}
		}
		playing = false
		v.Frame()
		if !reduced {
			v.Advance(90 * time.Millisecond)
			reversing := pixels()
			if bytes.Equal(reversing, play) || bytes.Equal(reversing, pause) {
				t.Fatal("reverse skipped the in-flight motion")
			}
			playing = true
			v.Frame()
			if now := pixels(); bytes.Equal(now, play) || bytes.Equal(now, pause) {
				t.Fatal("rapid direction change jumped to a resting endpoint")
			}
			playing = false
			v.Frame()
		}
		v.Advance(310 * time.Millisecond)
		if !bytes.Equal(play, pixels()) {
			t.Fatal("reverse transition did not restore original glyph")
		}
	}
}

func TestPlayPausePillKeepsAdjacentLayoutWhenLabelChanges(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			playing := false
			pressed := 0
			v := ui.NewTester(func(c *ui.Context) {
				ui.Row(c).Gap(12).Children(func() {
					if playPausePill(c.Key("play"), playing, ui.Hex("#21bf66"), white).Clicked() {
						pressed++
						playing = !playing
					}
					ui.Button(c.Key("next"), "Sibling")
				})
			}, 280, 55)
			if lang == "ar" {
				v.SetDirection(ui.RightToLeft)
			}
			v.Frame()
			pillBefore, ok := v.Find(l10n.T("Play"))
			if !ok {
				t.Fatal("missing Play label")
			}
			siblingBefore, ok := v.Find("Sibling")
			if !ok {
				t.Fatal("missing sibling")
			}
			click(t, v, l10n.T("Play"))
			v.Frame()
			if pressed != 1 || !playing {
				t.Fatal("click was not applied exactly once and immediately")
			}
			pillAfter, ok := v.Find(l10n.T("Pause"))
			if !ok || pillBefore.H != pillAfter.H {
				t.Fatal("Pause label missing or changed line height")
			}
			siblingAfter, ok := v.Find("Sibling")
			if !ok || siblingBefore != siblingAfter {
				t.Fatalf("sibling moved: %+v -> %+v", siblingBefore, siblingAfter)
			}
			v.Advance(300 * time.Millisecond)
			if pressed != 1 {
				t.Fatal("animation sent a repeat click")
			}
		})
	}
}
