package app

import (
	"github.com/egoist/mygo/ui"
	"golang.org/x/text/unicode/bidi"
)

// Strong directions ignore punctuation, neutral marks and digits; they do not
// turn a pure Arabic line containing a year or count into a mixed paragraph.
func lyricStrongDirections(text string) (ltr, rtl bool) {
	for _, r := range text {
		props, _ := bidi.LookupRune(r)
		switch props.Class() {
		case bidi.L:
			ltr = true
		case bidi.R, bidi.AL:
			rtl = true
		}
		if ltr && rtl {
			break
		}
	}
	return
}

func lyricMixedStrongDirections(text string) bool {
	ltr, rtl := lyricStrongDirections(text)
	return ltr && rtl
}

func lyricContainsStrongRTL(text string) bool {
	_, rtl := lyricStrongDirections(text)
	return rtl
}

// A lyrics row places its text at the logical edge of the surrounding
// interface, but the paragraph must shape in the text's own direction.
// Swap start/end when these directions differ; centre is direction neutral.
func deskParagraphAlignment(alignment ui.Align, parent, paragraph ui.Direction) ui.Align {
	if parent != paragraph {
		switch alignment {
		case ui.Start:
			return ui.End
		case ui.End:
			return ui.Start
		}
	}
	return alignment
}
