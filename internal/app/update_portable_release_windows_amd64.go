//go:build windows && amd64 && vynero_signed_release

package app

// This release-only tag is selected after native Windows replacement,
// rollback and relaunch qualification. The matching public key is committed
// in resources/brand/windows-update-public-key.txt. Never embed a private key.
func init() {
	portableUpdatePublicKey = "A36GwbQ2E6fKoz2JxnhFWK0XdtJAura4zmDfG9noLNk="
	portableUpdateInstallValidated = "1"
}
