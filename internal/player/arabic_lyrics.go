package player

import (
	"regexp"
	"strings"
)

const (
	capeArabic   = "بس أنا ما بلبس رداء الأبطال"
	savingArabic = "وما رح أنقذ الشرموطات"
)

var capeAdlibs = regexp.MustCompile(`\([^()]*\)|\[[^\[\]]*\]`)

func capesTranslation(text string) string {
	text = capeAdlibs.ReplaceAllString(text, " ")
	text = strings.NewReplacer("’", "'", "ʼ", "'", "—", " ", "–", " ", "/", " ", ".", " ").Replace(text)
	text = strings.Join(strings.Fields(text), " ")
	if capesLyric.MatchString(text) {
		return capeArabic + "، " + savingArabic
	}
	return ""
}

var (
	capesLyric         = regexp.MustCompile(`(?i)^\s*(?:but\s+)?i\s+don'?t\s+wear\s+capes[,;\s]+i\s+ain'?t\s+savin(?:g|')?\s+hoes[.!…]*\s*$`)
	moneyRacks         = regexp.MustCompile(`(?i)\b(?:racks\s+(?:on racks|in (?:my|the)|of (?:cash|money))|(?:count(?:ing|ed)?|stack(?:ing|ed)?|got|made|spent|blow(?:ing)?)\s+(?:(?:these|them|my|some|\d+)\s+)?racks)\b`)
	bodySlang          = regexp.MustCompile(`(?i)\b(?:her|your|my|his|that)\s+(?:booty|ass)\s+(?:on|against|in|up|down)\b`)
	coupeSlang         = regexp.MustCompile(`(?i)\b(?:in|inside)\s+(?:the|a|my|her|his)\s+coup[eé]\b`)
	rawAdlib           = regexp.MustCompile(`(?i)\(\s*(what the fuck|fuck you|holy shit|oh shit)[?!.,\s]*\)\s*$`)
	firstPersonApology = regexp.MustCompile(`(?i)\b(?:i['’]m|i am)\s+(?:(?:so|very|really|truly)\s+)?sorry\b`)
	genderedApology    = regexp.MustCompile(`أنا\s+(?:آسفة|آسف)(?:\s+(?:جد[ًاا]+|للغاية))?|^\s*(?:آسفة|آسف)(?:\s+(?:جد[ًاا]+|للغاية))?`)
	doubleDLyric       = regexp.MustCompile(`(?i)^\s*(?:yeah[,\s]+)?double[- ]d\s+thott?ie\s+tryna\s+titty\s+fuck\s+me\s*(?:\(([^()]*)\))?[.!]?\s*$`)
	spanishBikiniTen   = regexp.MustCompile(`(?i)^\s*(?:bikini|biquini)\s+colorido[,،]?\s+me\s+siento\s+un\s+(?:ten|diez)[.!…]?\s*$`)
	germanEarLyric     = regexp.MustCompile(`(?i)^\s*ohren\s+explodieren\s+langsam,?\s+weil\s+diese\s+(bitch[-– ]niggas)\s+mir\s+viel\s+zu\s+viel\s+reden[.!…]?\s*$`)
	standaloneAdlib    = regexp.MustCompile(`(?i)^\s*[([]?\s*(?:yeah+|yep|o+h+|ah+|ooh+|uh+|hmm+|mmm+)(?:[\s,.-]+(?:yeah+|yep|o+h+|ah+|ooh+|uh+|hmm+|mmm+))*[\s,.!?…]*[)\]]?[\s.!?…]*$`)
)

// colloquialArabic repairs known literal readings and keeps explicit ad-libs
// when the general-purpose model drops them from a lyric.
func colloquialArabic(original, translated string) string {
	if correction := capesTranslation(original); correction != "" {
		return correction
	}
	if moneyRacks.MatchString(original) {
		translated = strings.NewReplacer("الرفوف", "رزم المصاري", "رفوف", "رزم مصاري").Replace(translated)
	}
	if spanishBikiniTen.MatchString(original) {
		return "أنا ببيكيني ملوّن، وبحسّ حالي عشرة من عشرة"
	}
	if match := germanEarLyric.FindStringSubmatch(original); match != nil {
		return "داني رح تنفجر شوي شوي، لأن هالـ⁦" + match[1] + "⁩ عم يحكوا معي زيادة عن اللزوم"
	}
	if m := doubleDLyric.FindStringSubmatch(original); m != nil {
		line := "هاي الشرموطة صدرها دبل دي وبدها تنيكني بين نهودها"
		if strings.HasPrefix(strings.ToLower(strings.TrimSpace(original)), "yeah") {
			line = "إيه، " + line
		}
		switch strings.ToLower(m[1]) {
		case "yeah-yeah, hey":
			return line + " (إيه إيه، هاي)"
		case "walkin' with nothin' but ice on me":
			return line + " (ماشي وما عليّ غير الألماس)"
		case "":
			return line
		}
	}
	raw := strings.ToLower(strings.ReplaceAll(original, "’", "'"))
	if strings.Contains(raw, "fakin' shit") && strings.Contains(raw, "that boy a phony") &&
		strings.Contains(raw, "snitchin' and lyin'") && strings.Contains(raw, "you really police") {
		return "عم يتصنّع ويهبد، إيه هالولد مزيّف (ليش عم توشي وتكذب؟ إنت شرطة عن جد؟)"
	}
	if strings.Contains(raw, "may be rich") && strings.Contains(raw, "i'm still so damn lonely") {
		return "يمكن معي مصاري، بس لسه لحالي لدرجة تقهر"
	}
	if strings.Contains(raw, "she fuck with my homie") && strings.Contains(raw, "she got industry tax") &&
		strings.Contains(raw, "i won't pay a fee") {
		return "بتنيك مع صاحبي (عليها ضريبة الشغل بالمجال، وأنا ما رح أدفع ولا ليرة)"
	}
	if phrase := firstPersonApology.FindString(strings.ReplaceAll(original, "’", "'")); phrase != "" {
		apology := "أعتذر"
		for _, word := range []string{" so ", " very ", " really ", " truly "} {
			if strings.Contains(strings.ToLower(phrase), word) {
				apology = "أعتذر بشدّة"
				break
			}
		}
		translated = genderedApology.ReplaceAllString(translated, apology)
	}
	if bodySlang.MatchString(original) {
		translated = strings.NewReplacer(
			"غنائمها", "طيزها", "غنيمتها", "طيزها",
			"مؤخرتها", "طيزها", "مؤخرتك", "طيزك", "مؤخرتي", "طيزي", "مؤخرته", "طيزه",
		).Replace(translated)
	}
	if coupeSlang.MatchString(original) {
		translated = strings.ReplaceAll(translated, "الكوخ", "سيارة الكوبيه")
	}
	if match := rawAdlib.FindStringSubmatch(original); len(match) > 0 {
		adlib := map[string]string{
			"what the fuck": "شو هالخرا؟",
			"fuck you":      "تبّاً إلك",
			"holy shit":     "يا خرا!",
			"oh shit":       "يا خرا!",
		}[strings.ToLower(match[1])]
		if i := strings.LastIndex(translated, "("); i >= 0 && strings.HasSuffix(translated, ")") {
			translated = strings.TrimSpace(translated[:i])
		}
		translated = strings.TrimSpace(translated + " (" + adlib + ")")
	}
	return translated
}

var trailingVocalAdlib = regexp.MustCompile(`(?s)^(.*?)[[:space:]]*(\([^()]*\)|\[[^\[\]]*\])([.!?…[:space:]]*)$`)

// Send the lyric and the nonlexical backing vocal through separate paths.
func splitArabicVocalAdlib(text string) (body, adlib string) {
	match := trailingVocalAdlib.FindStringSubmatch(text)
	if match == nil || strings.TrimSpace(match[1]) == "" || !standaloneAdlib.MatchString(match[2]) {
		return text, ""
	}
	parts := strings.FieldsFunc(strings.ToLower(match[2]), func(r rune) bool {
		return r < 'a' || r > 'z'
	})
	for i, part := range parts {
		switch {
		case strings.HasPrefix(part, "ye"):
			parts[i] = "إيه"
		case strings.HasPrefix(part, "hm"), strings.HasPrefix(part, "mm"):
			parts[i] = "همم"
		default:
			parts[i] = "آه"
		}
	}
	return strings.TrimSpace(match[1]) + strings.TrimSpace(match[3]), " (" + strings.Join(parts, "، ") + ")"
}

var arabicSlangInput = regexp.MustCompile(`(?i)\bmosh[ -]?pit\b|\bice on (?:me|my (?:wrist|neck))\b`)

func arabicLyricInput(text string) string {
	return arabicSlangInput.ReplaceAllStringFunc(text, func(phrase string) string {
		switch strings.ToLower(phrase) {
		case "ice on my wrist":
			return "diamonds on my wrist"
		case "ice on my neck":
			return "diamonds around my neck"
		case "ice on me":
			return "diamonds I am wearing"
		default:
			return "crowd dancing wildly near the stage"
		}
	})
}
