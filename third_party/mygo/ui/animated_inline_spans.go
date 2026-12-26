package ui

import (
	"github.com/egoist/mygo/internal/scene"
	"slices"
)

// InlineSpanFrame changes only the paint of one direct text child of a
// RichText. Scale is around the child's original inline box center, exactly
// as Element.Scale. A zero Scale means one. No layout or bidi geometry moves.
type InlineSpanFrame struct {
	Color  Color
	Shadow TextShadow
	Scale  float32
}

// AnimatedInlineSpans installs a paint-only frame for a paragraph of direct
// plain Text children (one span per child). The callback fills paint styles
// in logical order and may request the next paint with AnimationFrameRate or
// After. The normal paragraph owns layout, wrapping, hit testing and access.
// This is not for selectable, decorated, clipped, or nested rich text.
func (e Element) AnimatedInlineSpans(frame func(*Painter, []InlineSpanFrame)) Element {
	n := e.node()
	if n == nil || n.kind != kindText || frame == nil {
		return e
	}
	var frames []InlineSpanFrame
	var spans []Span
	var transforms []scene.Affine
	n.animatedSpans = true
	n.paintFn = func(p *Painter, _ Rect) {
		ts := n.resolvedText()
		x, y := n.x+n.contentX(), n.y+n.contentY()
		saved := p.inline
		p.inline = n
		defer func() { p.inline = saved }()
		var plain spanPaint
		original := n.paintSpans(&plain)
		// If a caller accidentally supplied anything outside the supported
		// structure, draw normally, never suppress its text.
		count := len(n.spans)
		i := 0
		for ch := n.first; ch != nil; ch = ch.next {
			if ch.hidden || ch.first != nil || ch.kind != kindText || ch.transform.set() || i >= count || n.spans[i].Text != ch.text {
				p.textLayout(n.tl, x, y, ts.color, ts, original)
				return
			}
			i++
		}
		if count == 0 || i != count || n.flags&flagSelectable != 0 || n.maxLines > 0 || n.contentSet {
			p.textLayout(n.tl, x, y, ts.color, ts, original)
			return
		}
		frames = slices.Grow(frames[:0], count)[:count]
		spans = slices.Grow(spans[:0], count)[:count]
		transforms = slices.Grow(transforms[:0], count)[:count]
		copy(spans, n.spans)
		clear(frames)
		clear(transforms)
		frame(p, frames)
		scaled := false
		i = 0
		for ch := n.first; ch != nil; ch = ch.next {
			f := frames[i]
			spans[i].Color, spans[i].Shadow = f.Color, f.Shadow
			spans[i].colorSet, spans[i].shadowSet = true, true
			if f.Scale > 0 && f.Scale != 1 {
				cx, cy := ch.x+ch.w*.5, ch.y+ch.h*.5
				transforms[i] = scene.Translation(cx, cy).Mul(scene.Scaling(f.Scale, f.Scale)).Mul(scene.Translation(-cx, -cy))
				scaled = true
			}
			i++
		}
		sp := spanPaint{spans: spans, styles: n.st.spanCache().styles}
		if scaled {
			sp.transforms = transforms
		}
		p.textLayout(n.tl, x, y, ts.color, ts, &sp)
	}
	return e
}
