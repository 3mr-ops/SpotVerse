package app

import (
	"image"
	"image/color"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
)

// Deep Glass replaces the rendering layer only. The real controls and
// cached art are retained, and pausing does not add a repaint loop.
func TestDeepGlassPlaybackDesk(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			rtl := lang == "ar"
			a := portraitTestApp(rtl)
			a.settings.LyricsTheme = "dark"
			a.settings.LyricsLanguage = "off"
			a.settings.Fog = false
			a.settings.GlassIntensity = 0
			img := image.NewRGBA(image.Rect(0, 0, 64, 64))
			for y := range 64 {
				for x := range 64 {
					img.SetRGBA(x, y, color.RGBA{R: uint8(x*3 + 30), G: uint8(y*2 + 60), B: uint8(170 + x), A: 255})
				}
			}
			original := a.art.original.cover
			atmosphere := ui.NewBitmap(blurImage(img))
			original.backdrop = atmosphere
			a.art.art[regularCoverRequest(a.pl.Current().Album.PicURL, 120)] = original
			const width, height = 1000, 690
			tt := ui.NewTester(a.view, width, height)
			if rtl {
				tt.SetDirection(ui.RightToLeft)
			}
			tt.SetPreferences(ui.Preferences{ReduceMotion: true})
			tt.Frame()
			tt.Advance(time.Second)
			tt.Move(width/2, height-2)
			tt.Advance(time.Second)
			baseline := framesAt(a, tt, 6*time.Second)
			tt.Move(width/2, 20)
			if err := tt.Click(l10n.T("Visualizer")); err != nil {
				t.Fatal(err)
			}
			tt.Advance(time.Second)
			if err := tt.Click(l10n.T("Deep Glass")); err != nil {
				t.Fatal(err)
			}
			tt.Advance(time.Second)
			if a.settings.LyricsVisualizer != deepGlassMode || a.npArt != original || original.backdrop != atmosphere {
				t.Fatal("glass selection didn't reuse the original active art and its preblurred companion")
			}
			if tt.HasText(l10n.T("Deep Glass")) {
				t.Fatal("the visualizer name belongs in its picker, not over the album art")
			}
			title, titleOK := tt.AccessByRole(ui.RoleHeading, a.pl.Current().Name)
			if !titleOK || title.Bounds.W < 40 || title.Bounds.H < 15 {
				t.Fatalf("the track title is not a readable heading: %+v", title)
			}
			play, playOK := tt.AccessByRole(ui.RoleButton, l10n.T("Play/Pause"))
			seek, seekOK := tt.AccessByRole(ui.RoleSlider, l10n.T("Playback position"))
			dx := play.Bounds.X + play.Bounds.W*.5 - seek.Bounds.X - seek.Bounds.W*.5
			if !playOK || !seekOK || absWidget(dx) > 3 {
				t.Fatalf("playback controls are not centered below the real seek track: %+v / %+v", play, seek)
			}
			w, h := atmosphere.Size()
			if w != 48 || h != 48 {
				t.Fatalf("cached source grew to %dx%d", w, h)
			}
			line := "Somewhere the night meets the blue"
			if rtl {
				line = "\u0647\u0646\u0627 \u064a\u0644\u062a\u0642\u064a \u0627\u0644\u0644\u064a\u0644 \u0628\u0627\u0644\u0623\u0632\u0631\u0642"
			}
			words, wok := tt.Find(line)
			cover, cok := tt.Find(l10n.T("Album cover"))
			vol, vok := tt.Find(l10n.T("Volume"))
			if !wok || !cok || !vok || (cover.X < words.X) == rtl || (rtl && words.X+words.W > cover.X) ||
				(!rtl && cover.X+cover.W > words.X) || vol.Y < height-130 {
				t.Fatalf("lyrics, art, or glass footer clipped: lyrics=%+v art=%+v volume=%+v", words, cover, vol)
			}
			tt.Move(width/2, height-2)
			tt.Advance(time.Second)
			glassFrames := framesAt(a, tt, 6*time.Second)
			t.Logf("6s paused: default=%d, glass=%d; shared texture=%dx%d", baseline, glassFrames, w, h)
			if glassFrames > baseline+1 || glassFrames > 3 {
				t.Fatalf("glass added idle work: %d redraws vs %d baseline", glassFrames, baseline)
			}
			saveTestFrame(t, tt, "deep-glass-"+lang+".png")
			before := tt.Image()
			original.backdrop = nil
			tt.Frame()
			withoutBed := tt.Image()
			faceX, faceY := int(cover.X+cover.W*.5), int(cover.Y+cover.H*.5)
			r, g, b, _ := before.At(faceX, faceY).RGBA()
			if max(r, g, b) < 28000 {
				t.Fatal("the opaque matte covered the primary album artwork")
			}
			if withoutBed.At(faceX, faceY) != before.At(faceX, faceY) {
				t.Fatal("glassy pass dulled the center of the album artwork")
			}
			if withoutBed.At(faceX, int(cover.Y)-8) == before.At(faceX, int(cover.Y)-8) {
				t.Fatal("clear lens bevel did not reuse the artwork color")
			}
			// All these spaces are behind controls or outside their text,
			// but at different depths in the same full-window album wash.
			probes := []struct {
				label string
				pt    image.Point
			}{
				{"outside glass", image.Pt(11, height/2)},
				{"art side of pane", image.Pt(75, height/2)},
				{"lyric side of pane", image.Pt(width-75, height/2)},
				{"transport glass", image.Pt(width/2+228, int(play.Bounds.Y+play.Bounds.H/2))},
			}
			for _, probe := range probes {
				if d := deepGlassPixelSpan(before.At(probe.pt.X, probe.pt.Y), withoutBed.At(probe.pt.X, probe.pt.Y)); d < 22 {
					t.Fatalf("%s still hides the shared cover backdrop: difference=%d", probe.label, d)
				}
			}
			// A line here was the old opaque compartment edge. Across it,
			// the cover field should now change only as a smooth gradient.
			stageWidth := float32(width) - 106
			seam := 53 + int(stageWidth*.43)
			if rtl {
				seam = width - seam
			}
			if d := deepGlassPixelSpan(before.At(seam-2, 115), before.At(seam+2, 115)); d > 11 {
				t.Fatalf("the old pane partition is still visible: difference=%d", d)
			}
			original.backdrop = atmosphere
			tt.Frame()
			tt.ClickAt(vol.X+vol.W*.73, vol.Y+vol.H*.5)
			if a.volume < .64 || a.volume > .81 {
				t.Fatalf("volume did not update: %v", a.volume)
			}
			if err := tt.Click(l10n.T("List")); err != nil {
				t.Fatal(err)
			}
			if a.npPane != paneQueue {
				t.Fatal("queue button did not switch panes")
			}
			if err := tt.Click(lyricsName(a.pl.Current())); err != nil {
				t.Fatal(err)
			}
			tt.SetPreferences(ui.Preferences{ReduceMotion: true, HighContrast: true})
			tt.Frame()
			tt.Advance(time.Second)
			if !tt.HasText(line) {
				t.Fatal("high contrast lost the active lyric")
			}
			saveTestFrame(t, tt, "deep-glass-contrast-"+lang+".png")
			for _, access := range []ui.Preferences{{ReduceMotion: true, HighContrast: true}, {ReduceMotion: true, ReduceTransparency: true}} {
				tt.SetPreferences(access)
				tt.Frame()
				opaque := tt.Image()
				original.backdrop = nil
				tt.Frame()
				noCover := tt.Image()
				for _, probe := range probes {
					if opaque.At(probe.pt.X, probe.pt.Y) != noCover.At(probe.pt.X, probe.pt.Y) {
						t.Fatalf("solid accessibility fallback leaked the backdrop at %s", probe.label)
					}
				}
				original.backdrop = atmosphere
				tt.Frame()
			}
			tt.SetSize(540, 720)
			tt.Frame()
			tt.Advance(time.Second)
			if !a.portraitShowing || a.settings.LyricsVisualizer != deepGlassMode {
				t.Fatal("narrow fallback replaced the selected visualizer or lost Vertical Player")
			}
			if vol, ok := tt.Find(l10n.T("Volume")); !ok || vol.X < 0 || vol.X+vol.W > 540 {
				t.Fatalf("narrow volume outside viewport: %+v", vol)
			}
		})
	}
}

func TestDeepGlassReaderContrastAndSolidFallbacks(t *testing.T) {
	for _, tint := range []ui.Color{ui.Hex("#0a0a0a"), ui.Hex("#ffffff"), ui.Hex("#ff2900"), ui.Hex("#12a9ff")} {
		for _, prefs := range []ui.Preferences{{}, {ReduceTransparency: true}, {HighContrast: true}} {
			ink := deepGlassColors(tint, prefs)
			if paletteContrast(ink.ink, ink.reader) < 10 || paletteContrast(ink.secondary, ink.reader) < 6 ||
				paletteContrast(ink.ink, ink.bed.Mix(ink.shine, .13)) < 7 {
				t.Fatalf("illegible cover or reader palette with tint=%v and prefs=%+v", tint, prefs)
			}
			if (prefs.HighContrast || prefs.ReduceTransparency) && (!ink.solid || ink.rim.A != 255 || ink.reader.A != 255) {
				t.Fatal("accessibility policy left transparent optical ink")
			}
		}
	}
}

func deepGlassPixelSpan(a, b color.Color) int {
	ar, ag, ab, _ := a.RGBA()
	br, bg, bb, _ := b.RGBA()
	dr, dg, db := int(ar>>8)-int(br>>8), int(ag>>8)-int(bg>>8), int(ab>>8)-int(bb>>8)
	return max(dr, -dr) + max(dg, -dg) + max(db, -db)
}
