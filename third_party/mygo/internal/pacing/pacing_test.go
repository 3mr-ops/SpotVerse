package pacing

import (
	"testing"
	"time"
)

// TestSetting checks the values of MYGO_UNCAPPED: those that turn it on,
// those that leave it off, and mistakes, which leave frames paced.
func TestSetting(t *testing.T) {
	for _, tc := range []struct {
		v    string
		want bool
	}{
		{"", false}, {"0", false}, {"false", false}, {"off", false}, {"No", false},
		{"1", true}, {"true", true}, {" on ", true}, {"YES", true},
		{"2", false}, {"uncapped", false},
	} {
		if got := Setting(tc.v); got != tc.want {
			t.Errorf("Setting(%q) = %v, want %v", tc.v, got, tc.want)
		}
	}
}

// TestUncappedIgnoredInBrowsers checks that browsers, whose
// requestAnimationFrame cannot be uncapped, stay paced, and that the
// desktop platforms take the setting.
func TestUncappedIgnoredInBrowsers(t *testing.T) {
	if uncapped("1", "js") {
		t.Error("uncapped in a browser")
	}
	for _, goos := range []string{"darwin", "linux", "windows"} {
		if !uncapped("1", goos) || uncapped("0", goos) || uncapped("", goos) {
			t.Errorf("%s does not take MYGO_UNCAPPED as it is", goos)
		}
	}
}

func TestUnchangedRefreshBounds(t *testing.T) {
	defaultPeriod := time.Second / 60
	for _, hz := range []int{90, 120, 144, 165, 180, 240, 360, 1000} {
		period := time.Second / time.Duration(hz)
		least, most := UnchangedRefreshBounds(period)
		if least != period || most != period*4 || least <= 0 || most < least {
			t.Fatalf("%d Hz: [%v,%v] want [%v,%v]", hz, least, most, period, 4*period)
		}
	}
	for _, period := range []time.Duration{0, -1, time.Nanosecond, 999 * time.Microsecond, time.Second / 60, time.Second / 30, time.Second} {
		least, most := UnchangedRefreshBounds(period)
		if least != defaultPeriod || most != 4*defaultPeriod {
			t.Fatalf("unknown/slow period %v changed fallback [%v,%v]", period, least, most)
		}
	}
	// On a 180 Hz display with a 90 Hz painter, an unchanged scene's
	// minimum wait must leave room for the next two-refresh interval.
	// The former 60 Hz floor exceeded that entire interval before work.
	least, _ := UnchangedRefreshBounds(time.Second / 180)
	if least >= time.Second/90 {
		t.Fatal("unchanged wait still crosses a full 90Hz period")
	}
}
