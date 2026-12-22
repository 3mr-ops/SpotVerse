package ui

import "time"

// pacedSemanticEvery chooses an even divisor without borrowing the painter's
// own pace state. An invalid rate or unknown/slower display follows the
// existing full-display build animation path.
func pacedSemanticEvery(hz, fps float32) int {
	if !(hz >= 1 && fps >= 1) {
		return 1
	}
	return max(1, int(hz/fps+0.05))
}

// beginPacedSemanticBuild consumes the last full build's request. When an
// at-once surface's timer fired slightly late, keep the next nominal
// deadline rather than accumulating that timer's delay. Urgent input or a
// missed whole refresh starts anew. Animation time is still the actual
// Context.Now(), never this scheduling base.
func (rt *engine) beginPacedSemanticBuild() {
	rt.semanticBase = time.Time{}
	if rt.semanticRate != 0 || !rt.semanticDue.IsZero() {
		now := rt.now()
		rt.semanticBase = now
		if rt.host.framesAtOnce() && !rt.buildAsked && !rt.semanticDue.IsZero() {
			if hz := rt.host.refreshRate(); hz > 0 {
				if d := now.Sub(rt.semanticDue); d >= 0 && float32(d.Seconds())*hz < 1 {
					rt.semanticBase = rt.semanticDue
				}
			}
		}
	}
	rt.semanticRate, rt.semanticDue = 0, time.Time{}
}

// schedulePacedSemanticBuild is called after builds and paint-only frames.
// Only a build can change the request or choose a new deadline. A normal
// full-display view animation wins over this request when both move.
func (rt *engine) schedulePacedSemanticBuild() {
	if rt.animating || rt.semanticRate == 0 {
		rt.semanticDue = time.Time{}
		if rt.semanticRate == 0 {
			rt.semanticBase = time.Time{}
		}
		return
	}
	if !rt.semanticDue.IsZero() {
		return
	}
	hz := rt.host.refreshRate()
	every := pacedSemanticEvery(hz, rt.semanticRate)
	if every <= 1 {
		rt.animating = true
		return
	}
	rt.semanticDue = rt.semanticBase.Add(time.Duration(float64(every) * float64(time.Second) / float64(hz)))
}

func (rt *engine) pacedSemanticReady() bool {
	if rt.semanticDue.IsZero() {
		return false
	}
	// Similar to paint pacing, a true refresh callback is allowed half a
	// refresh early for jitter. On at-once surfaces the timer instead uses
	// the exact deadline and must not schedule an early full build.
	due := rt.semanticDue
	if hz := rt.host.refreshRate(); hz > 0 && !rt.host.framesAtOnce() {
		due = due.Add(-time.Duration(float64(time.Second) / (2 * float64(hz))))
	}
	return !rt.now().Before(due)
}

// armPacedRepaintTimer retains the independent paint deadline. At-once
// surfaces share that timer for the next semantic opportunity, not the
// Context.After invalidation timer: a stale timer then cannot force an
// extra full build. On other surfaces normal refresh callbacks select it.
func (rt *engine) armPacedRepaintTimer() {
	at := rt.repaintDue
	if !rt.semanticDue.IsZero() && rt.host.framesAtOnce() && !rt.host.occluded() && (at.IsZero() || rt.semanticDue.Before(at)) {
		at = rt.semanticDue
	}
	rt.host.repaintTimer(at)
}
