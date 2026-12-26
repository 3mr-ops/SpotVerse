package app

import (
	"fmt"
	"strings"

	"vinyl/internal/l10n"
)

// Approximate Windows Now Playing benchmark results (1000x700).
// CPU is a share of the whole CPU; RAM is process working set rounded to 5 MiB.
type effectBenchmark struct{ cpu, ram string }

var (
	effectAllOff   = effectBenchmark{"0.3\u20130.4", "115"}
	effectFog      = effectBenchmark{"0.9\u20134.5", "120"}
	effectGlassMax = effectBenchmark{"0.5\u20130.6", "120"}
	effectTrail    = effectBenchmark{"1.4\u20131.8", "120"}
	effectAllOn    = effectBenchmark{"1.3\u20134.8", "125"}
)

var arabicEffectNumbers = strings.NewReplacer(
	"0", "\u0660", "1", "\u0661", "2", "\u0662", "3", "\u0663", "4", "\u0664", "5", "\u0665",
	"6", "\u0666", "7", "\u0667", "8", "\u0668", "9", "\u0669", ".", "\u066b", "%", "\u066a",
)

const compactEffectEstimate = "%s CPU \u00b7 ~%s MiB RAM"

func (e effectBenchmark) text() string {
	cpu, ram := e.cpu+"%", e.ram
	if l10n.Language() == l10n.LangAR {
		cpu, ram = arabicEffectNumbers.Replace(cpu), arabicEffectNumbers.Replace(ram)
	}
	return fmt.Sprintf(l10n.T(compactEffectEstimate), "\u2066"+cpu+"\u2069", "\u2066"+ram+"\u2069")
}

func effectBenchmarkComparison() string {
	return fmt.Sprintf(l10n.T("%s: %s"), l10n.T("All effects off"), effectAllOff.text()) + "\n" +
		fmt.Sprintf(l10n.T("%s: %s"), l10n.T("All effects on"), effectAllOn.text()) + "\n" +
		l10n.T("Windows test: Fog 50%, Glass 100%")
}
