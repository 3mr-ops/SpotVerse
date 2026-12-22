package ui

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/internal/platform"
)

func TestPacedSemanticBuildRefreshes(t *testing.T) {
	for _, hz := range []int{60, 90, 120, 180, 240} {
		t.Run(fmt.Sprint(hz), func(t *testing.T) {
			active := false
			tt := newRepaintTester(func(c *context) {
				coreBox(c).Size(100, 20).Label("layout")
				if active {
					c.PacedAnimationFrame(90)
				}
			})
			tt.h.hz, active = float32(hz), true
			step := time.Second / time.Duration(hz)
			tt.rt.changed()
			tt.frame(0)
			every := 1
			if hz == 180 || hz == 240 {
				every = 2
			}
			built := 0
			for i := 1; i <= 24; i++ {
				got, more := tt.frame(step)
				if got {
					built++
				}
				if got != (i%every == 0) || !more {
					t.Fatalf("refresh %d at %dHz: built=%v more=%v, expected every %d", i, hz, got, more, every)
				}
			}
			t.Logf("%d of 24 simulated %dHz refreshes built the view", built, hz)
			active = false
			tt.rt.changed()
			if got, more := tt.frame(step); !got || more || !tt.rt.semanticDue.IsZero() || !tt.h.repaintAt.IsZero() {
				t.Fatalf("idle view: built=%v more=%v due=%v timer=%v", got, more, tt.rt.semanticDue, tt.h.repaintAt)
			}
		})
	}
}

func TestPacedSemanticBuildIndependentPaint(t *testing.T) {
	for _, full := range []bool{false, true} {
		t.Run(fmt.Sprint("full-paint-", full), func(t *testing.T) {
			active, draws := false, 0
			tt := newRepaintTester(func(c *context) {
				coreBox(c).Size(60, 20).Draw(func(p *Painter, r Rect) {
					draws++
					if full {
						p.AnimationFrame()
					} else {
						// A timer is not permission to repaint on skipped refreshes.
						p.After(100 * time.Millisecond)
					}
				})
				if active {
					c.PacedAnimationFrame(90)
				}
			})
			tt.h.hz, active = 180, true
			tt.rt.changed()
			tt.frame(0)
			start, builds := draws, tt.builds
			for i := 1; i <= 24; i++ {
				got, more := tt.frame(time.Second / 180)
				if got != (i%2 == 0) || !more {
					t.Fatalf("refresh %d: built=%v more=%v", i, got, more)
				}
			}
			want := 12
			if full {
				want = 24
			}
			if draws-start != want || tt.builds-builds != 12 {
				t.Fatalf("mixed cadence: builds %d/12, draws %d/%d", tt.builds-builds, draws-start, want)
			}
		})
	}
}

func TestPacedSemanticBuildUrgentHiddenAndReduced(t *testing.T) {
	active := false
	tt := newRepaintTester(func(c *context) {
		row := coreBox(c).Size(100, 20).Label("target")
		if row.Hovered() {
			row.Width(130)
		}
		if active && !c.Preferences().ReduceMotion {
			c.PacedAnimationFrame(90)
		}
	})
	tt.h.hz, active = 180, true
	step := time.Second / 180
	tt.rt.changed()
	tt.frame(0)
	if rt, ok := tt.Find("target"); !ok || rt.W != 100 {
		t.Fatalf("initial geometry=%+v", rt)
	}
	tt.rt.event(platform.SurfaceEvent{Kind: platform.PointerMove, X: 50, Y: 10})
	if built, _ := tt.frame(step); !built {
		t.Fatal("pointer input on a skipped refresh did not build immediately")
	}
	if rt, ok := tt.Find("target"); !ok || rt.W != 130 {
		t.Fatalf("urgent updated geometry=%+v", rt)
	}
	if built, more := tt.frame(step); built || !more {
		t.Fatal("semantic pace did not resume after urgent input")
	}

	tt.h.hidden = true
	tt.rt.event(platform.SurfaceEvent{Kind: platform.SurfaceHidden})
	if !tt.rt.held {
		t.Fatal("hidden surface did not retain restore request")
	}
	if built, more := tt.frame(step); built || more {
		t.Fatalf("hidden paced view built=%v asked=%v", built, more)
	}
	tt.h.hidden = false
	tt.rt.event(platform.SurfaceEvent{Kind: platform.SurfaceShown})
	if !tt.h.requested.Load() {
		t.Fatal("shown surface did not request a real build")
	}
	if built, _ := tt.frame(0); !built {
		t.Fatal("restore did not immediately rebuild")
	}

	tt.h.prefs.ReduceMotion = true
	tt.rt.themeChanged()
	if built, more := tt.frame(step); !built || more || !tt.rt.semanticDue.IsZero() || !tt.h.repaintAt.IsZero() {
		t.Fatalf("reduced motion: built=%v more=%v due=%v timer=%v", built, more, tt.rt.semanticDue, tt.h.repaintAt)
	}
}

func TestPacedSemanticBuildAtOnceTimer(t *testing.T) {
	active := false
	var builtAt time.Time
	tt := newRepaintTester(func(c *context) {
		builtAt = c.Now()
		if active {
			c.PacedAnimationFrame(90)
		}
	})
	tt.h.hz, tt.h.atOnce, active = 180, true, true
	tt.rt.changed()
	tt.frame(0)
	began := tt.clock
	interval := time.Second / 90
	due := began.Add(interval)
	if tt.h.requested.Load() || !tt.h.repaintAt.Equal(due) || !tt.rt.semanticDue.Equal(due) || !tt.h.afterAt.IsZero() {
		t.Fatalf("at-once initial timer: due=%v timer=%v requested=%v after=%v", tt.rt.semanticDue.Sub(began), tt.h.repaintAt.Sub(began), tt.h.requested.Load(), tt.h.afterAt)
	}
	if built, more := tt.frame(time.Millisecond); built || more || !tt.h.repaintAt.Equal(due) {
		t.Fatal("unexpected at-once callback spun or rebuilt before due")
	}
	tt.clock = due.Add(-time.Millisecond)
	tt.rt.repaintNow()
	if tt.h.requested.Load() || !tt.h.repaintAt.Equal(due) {
		t.Fatal("early timer changed a semantic deadline")
	}
	late := due.Add(time.Millisecond)
	tt.clock = late
	tt.rt.repaintNow()
	if !tt.h.requested.Load() {
		t.Fatal("due timer did not request its semantic build")
	}
	if built, more := tt.frame(0); !built || more || !builtAt.Equal(late) || !tt.h.repaintAt.Equal(due.Add(interval)) {
		t.Fatalf("late timer built=%v more=%v actual animation time=%v next=%v", built, more, builtAt.Sub(late), tt.h.repaintAt.Sub(due))
	}
	tt.rt.repaintNow()
	if tt.h.requested.Load() {
		t.Fatal("stale previous timer requested a second semantic build")
	}
	tt.rt.changed()
	if built, more := tt.frame(2 * time.Millisecond); !built || more || !tt.h.repaintAt.Equal(tt.clock.Add(interval)) {
		t.Fatal("urgent event did not build/re-anchor the deadline")
	}
	active = false
	tt.rt.changed()
	if built, more := tt.frame(time.Millisecond); !built || more || !tt.h.repaintAt.IsZero() {
		t.Fatal("idle at-once animation retained a timer")
	}
}

func TestPacedSemanticBuildAtOnceIndependentTimers(t *testing.T) {
	active := false
	after := false
	draws := 0
	tt := newRepaintTester(func(c *context) {
		coreBox(c).Size(80, 20).Draw(func(p *Painter, r Rect) {
			draws++
			if active {
				p.After(5 * time.Millisecond)
			}
		})
		if active {
			c.PacedAnimationFrame(90)
		}
		if after {
			c.After(3 * time.Millisecond)
		}
	})
	tt.h.hz, tt.h.atOnce, active, after = 180, true, true, true
	tt.rt.changed()
	tt.frame(0)
	base := tt.clock
	if !tt.h.afterAt.Equal(base.Add(3*time.Millisecond)) || !tt.h.repaintAt.Equal(base.Add(5*time.Millisecond)) {
		t.Fatalf("independent timers were replaced: after=%v paint=%v", tt.h.afterAt.Sub(base), tt.h.repaintAt.Sub(base))
	}
	// The separate Context.After timer is urgent. The next semantic
	// deadline is recalculated from the actual new build, not kept stale.
	after = false
	tt.rt.changed()
	if built, _ := tt.frame(3 * time.Millisecond); !built {
		t.Fatal("Context.After invalidation did not build")
	}
	base = tt.clock
	start := draws
	due := base.Add(time.Second / 90)
	if !tt.rt.semanticDue.Equal(due) || !tt.h.repaintAt.Equal(base.Add(5*time.Millisecond)) || !tt.h.afterAt.IsZero() {
		t.Fatal("independent timers not preserved after urgent build")
	}
	for i := 1; i <= 2; i++ {
		tt.clock = base.Add(time.Duration(i) * 5 * time.Millisecond)
		tt.rt.repaintNow()
		if built, _ := tt.frame(0); built || draws != start+i || !tt.rt.semanticDue.Equal(due) {
			t.Fatalf("paint timer %d rebuilt layout or changed semantic deadline", i)
		}
	}
	if !tt.h.repaintAt.Equal(due) {
		t.Fatal("semantic opportunity should now be the earliest timer")
	}
	tt.clock = due
	tt.rt.repaintNow()
	if built, _ := tt.frame(0); !built || !tt.rt.semanticDue.Equal(due.Add(time.Second/90)) {
		t.Fatal("semantic deadline lost after independent timed paints")
	}
}

func TestPacedSemanticPublicTester(t *testing.T) {
	active, builds := false, 0
	v := NewTesterWith(func(c *Context) {
		builds++
		Box(c).Size(60, 20)
		if active {
			c.PacedAnimationFrame(90)
		}
	}, 80, 40, TesterOptions{RefreshHz: 180, Now: time.Unix(1000, 0)})
	active = true
	v.Frame()
	start := builds
	v.Advance(24 * (time.Second / 180))
	if builds-start != 12 {
		t.Fatalf("public API at 180Hz built %d/24, want 12", builds-start)
	}
	active = false
	v.Frame()
	start = builds
	v.Advance(time.Second)
	if builds != start || v.FramePending() {
		t.Fatal("public API did not stop at rest")
	}
}

func TestPacedSemanticBuildPriorityAndPaintRateRestored(t *testing.T) {
	paced, full := false, false
	tt := newRepaintTester(func(c *context) {
		coreBox(c).Size(60, 20).Draw(func(p *Painter, r Rect) { p.AnimationFrameRate(60) })
		if paced {
			c.PacedAnimationFrame(90)
		}
		if full {
			c.AnimationFrame()
		}
	})
	tt.h.hz, paced, full = 180, true, true
	tt.rt.changed()
	tt.frame(0)
	for i := 0; i < 12; i++ {
		if built, more := tt.frame(time.Second / 180); !built || !more || !tt.rt.semanticDue.IsZero() {
			t.Fatalf("full-display view animation lost priority at refresh %d", i)
		}
	}
	full = false
	tt.rt.changed()
	tt.frame(0)
	if tt.h.frameRate != 0 {
		t.Fatalf("host rate lowered below semantic opportunities: %v", tt.h.frameRate)
	}
	for i := 1; i <= 12; i++ {
		if built, _ := tt.frame(time.Second / 180); built != (i%2 == 0) {
			t.Fatalf("paced semantic cadence after full build animation: refresh %d built=%v", i, built)
		}
	}
	paced = false
	tt.rt.changed()
	tt.frame(0)
	if tt.h.frameRate != 60 || !tt.rt.semanticDue.IsZero() {
		t.Fatalf("independent painter rate not restored after semantic idle: %v, due=%v", tt.h.frameRate, tt.rt.semanticDue)
	}
}
