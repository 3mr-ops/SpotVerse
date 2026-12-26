package app

import (
	"bytes"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/l10n"
)

func TestSettingsPreviewMotionTimeline(t *testing.T) {
	var m settingsPreviewMotion
	now := time.Unix(99, 123000000)
	if f := m.frame(now, false, false); f.redraw || f.weight != 0 {
		t.Fatalf("idle frame = %+v", f)
	}
	if f := m.frame(now, true, false); !f.redraw || f.sweep() != 0 || f.elapsed != 0 {
		t.Fatalf("activation jumped: %+v", f)
	}
	mid := now.Add(1250 * time.Millisecond)
	moving := m.frame(mid, true, false)
	release := m.frame(mid, false, false)
	if moving != release || moving.sweep() <= .1 {
		t.Fatalf("release jumped: moving=%+v release=%+v", moving, release)
	}
	again := mid.Add(settingsPreviewSettle / 2)
	settling := m.frame(again, false, false)
	resumed := m.frame(again, true, false)
	if settling != resumed || !resumed.redraw || resumed.sweep() >= moving.sweep() {
		t.Fatalf("re-entry discontinuity: settling=%+v resumed=%+v", settling, resumed)
	}
	if f := m.frame(again.Add(75*time.Millisecond), true, true); f.redraw || f.weight != 0 || !m.started.IsZero() {
		t.Fatalf("reduced motion was not immediate: %+v", f)
	}
	m.clickedUntil = now.Add(5 * time.Second)
	m.frame(now, false, false)
	end := m.frame(m.clickedUntil, false, false)
	if !end.redraw || end.weight != 1 {
		t.Fatalf("click expiry did not settle: %+v", end)
	}
	if f := m.frame(now.Add(5*time.Second+settingsPreviewSettle), false, false); f.redraw || f.weight != 0 || !m.started.IsZero() {
		t.Fatalf("expired preview timer stayed active: %+v", f)
	}
}

func TestSettingsPreviewMotionRenderedAR(t *testing.T) {
	testLanguage(t, "ar")
	for _, effect := range []string{"trail", "fog"} {
		t.Run(effect, func(t *testing.T) {
			a := newTestApp()
			a.settings = defaultSettings()
			a.settings.Language = "ar"
			label := l10n.T("Preview progress bar trail")
			if effect == "fog" {
				label = l10n.T("Preview fog background")
			}
			v := ui.NewTester(func(c *ui.Context) {
				ui.Row(c).Padding(12).Children(func() { a.settingsEffectPreview(c, effect) })
			}, 300, 100)
			v.SetDirection(ui.RightToLeft)
			v.Frame()
			r, ok := v.Find(label)
			if !ok || r.W < 140 || r.X < 140 {
				t.Fatalf("RTL sample not visible at the right edge: %v", r)
			}
			frame := func() []byte {
				v.Frame()
				img := v.Image()
				var pixels []byte
				for y := int(r.Y) + 2; y < int(r.Y+r.H)-2; y++ {
					start := img.PixOffset(int(r.X)+2, y)
					pixels = append(pixels, img.Pix[start:start+4*(int(r.W)-4)]...)
				}
				return pixels
			}
			initial := frame()
			v.Move(r.X+r.W/2, r.Y+r.H/2)
			start := frame()
			if !bytes.Equal(initial, start) {
				t.Fatal("hover must start at the resting frame")
			}
			v.Advance(350 * time.Millisecond)
			if bytes.Equal(initial, frame()) {
				t.Fatal("hover failed to move the sample")
			}
			v.Move(3, 3)
			frame()
			v.Advance(settingsPreviewSettle)
			if !bytes.Equal(initial, frame()) {
				t.Fatal("sample failed to return exactly to rest")
			}
			v.SetPreferences(ui.Preferences{ReduceMotion: true})
			still := frame()
			v.Move(r.X+r.W/2, r.Y+r.H/2)
			frame()
			v.Advance(350 * time.Millisecond)
			if !bytes.Equal(still, frame()) {
				t.Fatal("sample moved under Reduce Motion")
			}
		})
	}
}
