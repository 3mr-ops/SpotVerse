package app

import (
	"bytes"
	"image"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"vinyl/internal/l10n"
	"vinyl/internal/spotify"
)

func TestPixelDeckRecordMotionLifecycle(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			a := newTestApp()
			a.nowPlaying = true
			tr := spotify.Track{ID: "spinning-deck-fixture", Name: "Test Record", Duration: 180000}
			a.pl.Cue([]spotify.Track{tr})
			out := &momentFixtureOutput{playing: true}
			a.pl.AttachFixtureOutput(out)
			art := folderStackSyntheticBitmap(1)
			builds := 0
			const plate = 272 // 2 physical pixels per authored dot at 100%.
			v := ui.NewTesterWith(func(c *ui.Context) {
				builds++
				c.Root().Background(ui.Hex("#121820"))
				a.pixelDeckPlatter(c, plate, art, white, ui.Hex("#999999"))
			}, plate, plate, ui.TesterOptions{Dark: true, Now: time.Unix(700, 0)})
			if lang == "ar" {
				v.SetDirection(ui.RightToLeft)
			}
			v.Frame()
			v.Advance(100 * time.Millisecond)
			label, ok := v.Find(l10n.T("Album cover"))
			if !ok || label.W < 50 || label.H < 50 {
				t.Fatalf("the real deck lost its cover label: %v", label)
			}
			arm := v.Image().RGBAAt(229, 42)
			var last []byte
			moving := 0
			playingBuilds := builds
			for i := range 12 {
				out.at += 20 * time.Millisecond
				v.Advance(20 * time.Millisecond)
				frame := v.Image()
				if frame.RGBAAt(229, 42) != arm {
					t.Fatal("the hardware pivot rotated with the record")
				}
				body := frame.SubImage(image.Rect(20, 32, 215, 242)).(*image.RGBA)
				sample := make([]byte, 0, body.Rect.Dx()*body.Rect.Dy()*4)
				for y := body.Rect.Min.Y; y < body.Rect.Max.Y; y++ {
					start := body.PixOffset(body.Rect.Min.X, y)
					sample = append(sample, body.Pix[start:start+body.Rect.Dx()*4]...)
				}
				if last != nil && !bytes.Equal(last, sample) {
					moving++
				}
				if i == 0 || i == 11 {
					name := "start"
					if i == 11 {
						name = "turn"
					}
					saveTestFrame(t, v, "pixel-record-"+lang+"-"+name+".png")
				}
				last = sample
			}
			if moving < 9 || builds != playingBuilds {
				t.Errorf("motion changed %d/11 frame samples and built %d extra views; want smooth paint-only motion", moving, builds-playingBuilds)
			}
			if !a.pl.PauseLocalAtSleepDeadline(a.pl.LocalPlaybackEpoch()) {
				t.Fatal("synthetic playback did not pause")
			}
			v.Frame()
			paused := bytes.Clone(v.Image().Pix)
			idleBuilds := builds
			v.Advance(400 * time.Millisecond)
			if builds != idleBuilds || v.FramePending() || !bytes.Equal(paused, v.Image().Pix) {
				t.Error("paused record requested frames or changed pixels")
			}
			a.pl.Seek(900 * time.Millisecond)
			v.Frame()
			if a.pl.Playing() || bytes.Equal(paused, v.Image().Pix) {
				t.Error("a paused seek did not reposition the vinyl in place")
			}
			out.playing = true
			a.pl.AttachFixtureOutput(out)
			v.SetPreferences(ui.Preferences{ReduceMotion: true})
			v.Frame()
			reduced, reducedBuilds := bytes.Clone(v.Image().Pix), builds
			out.at += 200 * time.Millisecond
			v.Advance(400 * time.Millisecond)
			if builds != reducedBuilds || v.FramePending() || !bytes.Equal(reduced, v.Image().Pix) || !a.pl.Playing() {
				t.Error("Reduce Motion either kept spinning or changed playback")
			}
			t.Logf("%d/11 moving samples, %d extra view builds, paused and Reduce Motion idle", moving, 0)
		})
	}
}

func TestCoverFaceRasterDoesNotRebuildOnInteractiveTransform(t *testing.T) {
	const side = 160
	var retained coverFaceRaster
	var art *ui.Bitmap
	tint := ui.Hex("#6e7c89")
	rotation := float32(0)
	draws := 0
	v := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Size(side, side).RotateY(rotation).Perspective(900).Draw(func(p *ui.Painter, r ui.Rect) {
			face := retained.bitmap(p, r, art, tint, func(cp *ui.Painter, box ui.Rect) {
				draws++
				cp.Fill(box, tint, 0)
			})
			p.ImageRegion(face, ui.Rect{}, r, ui.ImageOptions{})
		})
	}, side+20, side+20)
	v.Frame()
	original := retained.canvas
	for _, angle := range []float32{5, -4, 7, 0} {
		rotation = angle
		v.Frame()
	}
	if draws != 1 || retained.canvas != original {
		t.Fatalf("hover-induced projection rebuilt a %d px static face: %d renders", side, draws)
	}
	art = folderStackSyntheticBitmap(2)
	v.Frame()
	tint = ui.Hex("#8c6373")
	v.Frame()
	v.SetScale(1.25)
	v.Frame()
	if draws != 4 || retained.canvas == original {
		t.Fatal("art, tint and real DPI must each invalidate the cached face")
	}
}
