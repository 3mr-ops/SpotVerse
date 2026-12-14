package player

import (
	"strings"
	"unicode"
)

// Put frequent Egyptian constructions into language the Arabic-to-English
// model recognizes. This only changes the input sent to the translator.
var egyptianEnglishInput = strings.NewReplacer(
	"باين علي إني", "من الواضح أنني",
	"باين علي اني", "من الواضح أنني",
	"باين على إني", "من الواضح أنني",
	"باين عليك إنك", "من الواضح أنك",
	"مش منهم", "لست واحدا منهم",
	"مش زيهم", "لست مثلهم",
	"مش بحبهم", "لا أحبهم",
	"مش فاهم", "لا أفهم",
	"ما نمتش", "لم أنم",
	"منمتش", "لم أنم",
	"ما فهمتش", "لم أفهم",
	"مفهمتش", "لم أفهم",
	"ما شوفتش", "لم أر",
	"محدش فاهمني", "لا أحد يفهمني",
	"ما بقاش", "لم يعد",
	"مبقاش", "لم يعد",
	"كنت فاكر إنك", "كنت أظن أنك",
	"شكلي محتاس", "أبدو في حيرة",
	"محتاس", "أنا في حيرة",
	"قوللي", "قل لي",
)

func englishLyricInput(text string) string {
	if !strings.ContainsFunc(text, func(r rune) bool { return unicode.IsLetter(r) && unicode.In(r, unicode.Arabic) }) {
		return text
	}
	text = strings.Map(func(r rune) rune {
		if r == 'ـ' || r >= '\u064b' && r <= '\u065f' || r == '\u0670' {
			return -1
		}
		return r
	}, text)
	text = egyptianEnglishInput.Replace(text)
	// A second clause can start without punctuation in the source lyrics.
	// Give the model the clause boundary so it won't attach it to the verb.
	text = strings.ReplaceAll(text, "لم أنم تحت عيني", "لم أنم؛ تحت عيني")
	return strings.ReplaceAll(text, "تحت عيني أنفاق", "توجد أنفاق تحت عيني")
}
