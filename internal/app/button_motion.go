package app

import (
	"time"

	"github.com/egoist/mygo/ui"
)

// Button feedback is a short paint-only response, not a delayed action.
// Do not transform the control itself: its hit area, focus and layout
// stay put even when the pointer is against an edge. Opacity is the only
// animated property here, so Reduce Motion never sees geometry move.
func buttonPressMotion(button ui.Element) ui.Element {
	fade := float32(0)
	duration := 145 * time.Millisecond
	if button.Pressed() {
		fade = 0.10
		duration = 85 * time.Millisecond
	}
	return button.AnimatePose(ui.Pose{Fade: fade}, ui.Animation{Duration: duration, Ease: ui.EaseOut})
}

func motionButton(c *ui.Context, label string) ui.Element {
	return buttonPressMotion(ui.Button(c, label))
}

func motionPrimaryButton(c *ui.Context, label string) ui.Element {
	return buttonPressMotion(ui.PrimaryButton(c, label))
}
