package app

import (
	"archive/zip"
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// A future official baseline may pin the public verification key through
// -ldflags "-X vinyl/internal/app.portableUpdatePublicKey=BASE64". It is
// deliberately empty in source. Neither this setting nor the signer may
// derive a trust key from the release being checked.
var portableUpdatePublicKey string

var portableNoteSignature = regexp.MustCompile(`(?im)^\s*\*\*Windows ZIP Ed25519 signature:\*\*\s*` + "`?" + `([A-Za-z0-9+/]{86}==)` + "`?" + `\s*$`)

const portableSignatureDomain = "Vynero portable update signature v1"
const maxUnpackedPortableUpdate = 512 << 20

// This canonical UTF-8 message has LF endings, including its final LF.
// Version, architecture, repository, archive size and digest are bound:
// a valid signature for an older package cannot authorize a newer tag.
func portableSignatureMessage(version string, asset portableUpdateAsset) ([]byte, error) {
	v, ok := stableVersion(version)
	if !ok || version != fmt.Sprintf("%d.%d.%d", v[0], v[1], v[2]) || asset.name != "Vynero-"+version+"-windows-x64.zip" ||
		asset.url != officialWindowsBase+"v"+version+"/"+asset.name || asset.size <= 0 || asset.size > maxPortableUpdate ||
		!hexDigest.MatchString(asset.sha256) {
		return nil, errors.New("invalid signed portable update identity")
	}
	return []byte(fmt.Sprintf("%s\nrepository=3mr-ops/Vynero\nplatform=windows-x64\nversion=%s\nfile=%s\nsize=%d\nsha256=%s\n",
		portableSignatureDomain, version, asset.name, asset.size, strings.ToLower(asset.sha256))), nil
}

func verifyPortableSignature(publicKey, version string, asset portableUpdateAsset) error {
	message, err := portableSignatureMessage(version, asset)
	if err != nil {
		return err
	}
	key, err := base64.StdEncoding.Strict().DecodeString(publicKey)
	if err != nil || len(key) != ed25519.PublicKeySize {
		return errors.New("no pinned portable update verification key")
	}
	signature, err := base64.StdEncoding.Strict().DecodeString(asset.signature)
	if err != nil || len(signature) != ed25519.SignatureSize || !ed25519.Verify(ed25519.PublicKey(key), message, signature) {
		return errors.New("portable update signature verification failed")
	}
	return nil
}

// stageSignedPortableZip verifies the already downloaded complete package
// again, then extracts only the official portable package's managed files
// into an isolated, newly created staging directory. No executable is run,
// no app files are replaced, no user data is read or copied. A future
// native Windows install step can hand this directory to MyGo's existing
// rollback-capable swap only after the user explicitly confirms restart.
func stageSignedPortableZip(ctx context.Context, archive, workRoot, publicKey, version string, asset portableUpdateAsset) (string, error) {
	if err := verifyPortableSignature(publicKey, version, asset); err != nil {
		return "", err
	}
	f, err := os.Open(archive)
	if err != nil {
		return "", err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() || info.Size() != asset.size {
		return "", errPortableIntegrity
	}
	// Copy into an app-owned private staging directory before verifying
	// and extracting. Never return to the original, user-selected path
	// after hashing, where it could have been replaced in the meantime.
	dir, err := os.MkdirTemp(workRoot, ".vynero-signed-update-")
	if err != nil {
		return "", err
	}
	success := false
	defer func() {
		if !success {
			_ = os.RemoveAll(dir)
		}
	}()
	private, err := os.CreateTemp(dir, ".verified-package-")
	if err != nil {
		return "", err
	}
	defer func() { _ = private.Close(); _ = os.Remove(private.Name()) }()
	h := sha256.New()
	done, err := io.Copy(io.MultiWriter(private, h), io.LimitReader(f, asset.size+1))
	if err != nil {
		return "", err
	}
	if done != asset.size || !strings.EqualFold(hex.EncodeToString(h.Sum(nil)), asset.sha256) {
		return "", errPortableIntegrity
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	z, err := zip.NewReader(private, asset.size)
	if err != nil {
		return "", err
	}
	if len(z.File) > 1024 {
		return "", errors.New("too many portable update members")
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return "", err
	}
	defer root.Close()
	seen := map[string]bool{}
	required := map[string]bool{"Vynero.exe": false, "LICENSE": false, "SOURCE-PROVENANCE.md": false, "RELEASE.txt": false}
	licenses := 0
	var written uint64
	for _, entry := range z.File {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		name := strings.TrimSuffix(entry.Name, "/")
		if !validPortableMember(name) {
			return "", fmt.Errorf("unsafe portable update member: %q", entry.Name)
		}
		folded := strings.ToLower(name)
		if seen[folded] {
			return "", errors.New("duplicate portable update member")
		}
		seen[folded] = true
		mode := entry.Mode()
		if mode.IsDir() {
			if name != "licenses" && !strings.HasPrefix(name, "licenses/") {
				return "", errors.New("unexpected portable update directory")
			}
			if err := root.MkdirAll(filepath.FromSlash(name), 0700); err != nil {
				return "", err
			}
			continue
		}
		if !mode.IsRegular() {
			return "", errors.New("non-regular portable update file")
		}
		if _, ok := required[name]; ok {
			required[name] = true
		} else if name == ".vynero-package.json" {
			// Required by the actual install gate, optional for staging
			// a prior signed package without an ownership inventory.
		} else if strings.HasPrefix(name, "licenses/") {
			licenses++
		} else {
			return "", fmt.Errorf("unexpected portable update file: %q", name)
		}
		if entry.UncompressedSize64 > maxUnpackedPortableUpdate-written {
			return "", errors.New("portable update exceeds unpacked limit")
		}
		target := filepath.FromSlash(name)
		if err := root.MkdirAll(filepath.Dir(target), 0700); err != nil {
			return "", err
		}
		out, err := root.OpenFile(target, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if err != nil {
			return "", err
		}
		in, err := entry.Open()
		if err != nil {
			out.Close()
			return "", err
		}
		n, copyErr := io.Copy(out, io.LimitReader(in, int64(entry.UncompressedSize64)+1))
		inErr := in.Close()
		outErr := out.Close()
		if copyErr != nil {
			return "", copyErr
		}
		if inErr != nil {
			return "", inErr
		}
		if outErr != nil {
			return "", outErr
		}
		if n < 0 || uint64(n) != entry.UncompressedSize64 {
			return "", errPortableIntegrity
		}
		written += uint64(n)
	}
	for name, found := range required {
		if !found {
			return "", fmt.Errorf("missing portable update file: %s", name)
		}
	}
	if licenses == 0 {
		return "", errors.New("missing portable update licenses")
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	success = true
	return dir, nil
}

// This package's managed filenames are ASCII. Windows also rejects or
// aliases reserved device names, trailing spaces/dots, ADS and backslashes.
// Reject these (including non-ASCII aliases) before touching the archive.
func validPortableMember(name string) bool {
	if !fs.ValidPath(name) || name == "." || strings.ContainsAny(name, "\\:\x00\r\n<>|\"?*") {
		return false
	}
	for _, part := range strings.Split(name, "/") {
		if part == "" || strings.HasSuffix(part, ".") || strings.HasSuffix(part, " ") || strings.ContainsFunc(part, func(r rune) bool { return r < 32 || r > 126 }) {
			return false
		}
		base := strings.ToUpper(strings.SplitN(part, ".", 2)[0])
		switch base {
		case "CON", "PRN", "AUX", "NUL", "COM1", "COM2", "COM3", "COM4", "COM5", "COM6", "COM7", "COM8", "COM9", "LPT1", "LPT2", "LPT3", "LPT4", "LPT5", "LPT6", "LPT7", "LPT8", "LPT9":
			return false
		}
	}
	return true
}
