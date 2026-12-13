//go:build !linux

package qtweb

import (
	"errors"
	"os/exec"

	"vinyl/internal/l10n"
)

func enabled() bool { return false }
func hostCommand() (*exec.Cmd, error) {
	return nil, errors.New(l10n.T("The Qt WebEngine backend is only available on Linux"))
}
