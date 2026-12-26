//go:build !windows && !darwin

package app

import "github.com/egoist/mygo/ui"

func (a *app) syncTaskbarWidget()                       {}
func (a *app) taskbarSettingsPage(*ui.Context, palette) {}
