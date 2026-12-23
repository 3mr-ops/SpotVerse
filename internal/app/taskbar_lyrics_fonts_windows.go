//go:build windows

package app

import "github.com/egoist/mygo/ui"

var taskbarLyricFonts = []struct{ id, label string }{
	{"", "Default"}, {"system", "System"}, {"inter", "Inter"}, {"geist", "Geist Sans"}, {"editorial", "Editorial Serif"}, {"mono", "Plex Mono"}, {"doto", "Nothing Doto"},
}

type taskbarLyricTypeface struct {
	family string
	scale  float32
}

// Font registration is lazy and uses the same embedded OFL fonts already
// shipped with the app, without changing its theme or installing system fonts.
// A single stack per line preserves paragraph shaping across mixed scripts.
func taskbarLyricsTypeface(c *ui.Context, id, content string, short float32) taskbarLyricTypeface {
	spec := taskbarLyricTypeface{scale: 1}
	fallback := appFontJapanese // Latin, Arabic and Japanese/CJK fallbacks regardless of interface language.
	switch id {
	case "system":
		spec.family = appFontSystem + ", " + fallback
	case "inter":
		spec.family = fallback
	case "geist":
		if registerCarbonBody() {
			spec.family = carbonBodyFamily + ", " + fallback
		} else {
			spec.family = fallback
		}
	case "editorial":
		if registerQuoteTypefaces() == nil {
			spec.family = quoteSerifFamily + ", " + quoteNaskhFamily + ", " + fallback
			spec.scale = .96
		} else {
			spec.family = fallback
		}
	case "mono":
		if registerQuoteTypefaces() == nil {
			spec.family = quotePlexMonoFamily + ", " + quoteKufiFamily + ", " + fallback
			spec.scale = .96
		} else {
			spec.family = fallback
		}
	case "doto":
		if !c.Preferences().HighContrast && short >= 28 && carbonDisplaySupported(content) && registerCarbonDisplay() {
			spec.family = carbonDisplayFamily + ", " + fallback
			spec.scale = 1.10
		} else if registerCarbonBody() {
			spec.family = carbonBodyFamily + ", " + fallback
		} else {
			spec.family = fallback
		}
	}
	return spec
}
