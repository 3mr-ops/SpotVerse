package app

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/egoist/mygo/netproxy"
)

const officialReleaseAPI = "https://api.github.com/repos/3mr-ops/Vynero/releases/latest"
const officialWindowsBase = "https://github.com/3mr-ops/Vynero/releases/download/"
const maxPortableUpdate = 256 << 20

var (
	stableVersionPattern = regexp.MustCompile(`^v?([0-9]+)\.([0-9]+)\.([0-9]+)$`)
	// The package notes use this exact dedicated Windows ZIP checksum line;
	// do not accept executable/source digests or arbitrary hashes in prose.
	portableNoteDigest   = regexp.MustCompile(`(?im)^\s*\*\*Windows ZIP SHA-256:\*\*\s*` + "`?" + `([a-f0-9]{64})` + "`?" + `\s*$`)
	hexDigest            = regexp.MustCompile(`^[a-fA-F0-9]{64}$`)
	errPortableIntegrity = errors.New("portable update checksum or size mismatch")
)

type portableUpdateAsset struct {
	name, url, sha256 string
	signature         string
	size              int64
	download          func(context.Context, string, func(int64, int64)) error
}

type officialGitHubRelease struct {
	Tag        string `json:"tag_name"`
	Body       string `json:"body"`
	Draft      bool   `json:"draft"`
	Prerelease bool   `json:"prerelease"`
	Assets     []struct {
		Name   string `json:"name"`
		State  string `json:"state"`
		URL    string `json:"browser_download_url"`
		Digest string `json:"digest"`
		Size   int64  `json:"size"`
	} `json:"assets"`
}

func stableVersion(s string) ([3]int, bool) {
	var v [3]int
	m := stableVersionPattern.FindStringSubmatch(s)
	if m == nil {
		return v, false
	}
	for i := range v {
		n, err := strconv.Atoi(m[i+1])
		if err != nil || strconv.Itoa(n) != m[i+1] {
			return v, false
		}
		v[i] = n
	}
	return v, true
}

func newerStableVersion(candidate, current string) bool {
	a, ok := stableVersion(candidate)
	b, valid := stableVersion(current)
	if !ok || !valid {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return a[i] > b[i]
		}
	}
	return false
}

// Only the official GitHub repo may choose the version and ZIP; redirects
// are restricted to GitHub's HTTPS release-asset hosts. No account data,
// cookies, Spotify headers or tokens are used by this separate client.
func officialUpdateClient() *http.Client {
	return &http.Client{Transport: netproxy.Transport(), CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) > 4 || len(via) == 0 || via[0].URL.String() == officialReleaseAPI || !officialAssetRedirect(req.URL) {
			return errors.New("unexpected update redirect")
		}
		return nil
	}}
}
func officialAssetRedirect(u *url.URL) bool {
	if u.Scheme != "https" || u.User != nil || u.Port() != "" {
		return false
	}
	switch u.Hostname() {
	case "release-assets.githubusercontent.com", "objects.githubusercontent.com", "github-releases.githubusercontent.com":
		return true
	}
	return false
}

func officialUpdateGet(ctx context.Context, client *http.Client, target string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Vynero-Update")
	if target == officialReleaseAPI {
		req.Header.Set("Accept", "application/vnd.github+json")
	}
	response, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	if response.StatusCode != http.StatusOK {
		response.Body.Close()
		return nil, fmt.Errorf("GitHub update HTTP %d", response.StatusCode)
	}
	return response, nil
}

func checkPortableUpdate(ctx context.Context, client *http.Client, current string) (*release, error) {
	res, err := officialUpdateGet(ctx, client, officialReleaseAPI)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	const maxMetadata = 2 << 20
	raw, err := io.ReadAll(io.LimitReader(res.Body, maxMetadata+1))
	if err != nil {
		return nil, err
	}
	if len(raw) > maxMetadata {
		return nil, errors.New("update metadata exceeds limit")
	}
	var metadata officialGitHubRelease
	if err := json.Unmarshal(raw, &metadata); err != nil {
		return nil, err
	}
	if metadata.Draft || metadata.Prerelease || !strings.HasPrefix(metadata.Tag, "v") || !newerStableVersion(metadata.Tag, current) {
		return nil, nil
	}
	version := strings.TrimPrefix(metadata.Tag, "v")
	name := "Vynero-" + version + "-windows-x64.zip"
	target := officialWindowsBase + metadata.Tag + "/" + name
	var selected *portableUpdateAsset
	notes := portableNoteDigest.FindAllStringSubmatch(metadata.Body, -1)
	if len(notes) > 1 {
		return nil, errors.New("ambiguous Windows checksum")
	}
	for _, asset := range metadata.Assets {
		if asset.Name != name {
			continue
		}
		if selected != nil || asset.State != "uploaded" || asset.URL != target || asset.Size <= 0 || asset.Size > maxPortableUpdate {
			return nil, errors.New("invalid or duplicate official update asset")
		}
		digest := ""
		if asset.Digest != "" {
			if !strings.HasPrefix(asset.Digest, "sha256:") {
				return nil, errors.New("unsupported official update digest")
			}
			digest = strings.TrimPrefix(asset.Digest, "sha256:")
			if !hexDigest.MatchString(digest) {
				return nil, errors.New("invalid official update digest")
			}
		}
		if len(notes) == 1 {
			if digest != "" && !strings.EqualFold(digest, notes[0][1]) {
				return nil, errPortableIntegrity
			}
			digest = notes[0][1]
		}
		if digest == "" {
			return nil, errors.New("official update has no Windows checksum")
		}
		selected = &portableUpdateAsset{name: name, url: target, sha256: strings.ToLower(digest), size: asset.Size}
	}
	if selected == nil {
		return nil, errors.New("404: stable release has no Windows update package")
	}
	signatures := portableNoteSignature.FindAllStringSubmatch(metadata.Body, -1)
	if len(signatures) > 1 {
		return nil, errors.New("ambiguous Windows update signature")
	}
	if len(signatures) == 1 {
		selected.signature = signatures[0][1]
	}
	// This groundwork is deliberately fail-closed when a future official
	// build pins a key. The current unkeyed release keeps its manual,
	// checksum-verified download workflow.
	if portableUpdatePublicKey != "" {
		if err := verifyPortableSignature(portableUpdatePublicKey, version, *selected); err != nil {
			return nil, err
		}
	}
	selected.download = func(ctx context.Context, dest string, progress func(int64, int64)) error {
		return downloadPortableUpdate(ctx, client, *selected, dest, progress)
	}
	return &release{Version: version, Notes: metadata.Body, portable: selected}, nil
}

// A user-selected ZIP destination is never overwritten. Download to a
// sibling temporary file and verify the full byte count and SHA-256 before
// placing a copy at the requested path. Neither extraction nor execution
// occurs; the portable ZIP's complete notices remain with it.
func downloadPortableUpdate(ctx context.Context, client *http.Client, asset portableUpdateAsset, dest string, progress func(int64, int64)) error {
	if !strings.EqualFold(filepath.Ext(dest), ".zip") || !filepath.IsAbs(dest) || asset.size <= 0 || asset.size > maxPortableUpdate || !hexDigest.MatchString(asset.sha256) {
		return errors.New("invalid update destination or metadata")
	}
	if _, err := os.Lstat(dest); !errors.Is(err, os.ErrNotExist) {
		if err == nil {
			return os.ErrExist
		}
		return err
	}
	res, err := officialUpdateGet(ctx, client, asset.url)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.ContentLength >= 0 && res.ContentLength != asset.size {
		return errPortableIntegrity
	}
	tmp, err := os.CreateTemp(filepath.Dir(dest), ".vynero-update-*.part")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	defer tmp.Close()
	hash := sha256.New()
	w := io.MultiWriter(tmp, hash)
	buffer := make([]byte, 64<<10)
	var done int64
	if progress != nil {
		progress(0, asset.size)
	}
	for {
		n, e := io.LimitReader(res.Body, asset.size+1-done).Read(buffer)
		if n > 0 {
			done += int64(n)
			if done > asset.size {
				return errPortableIntegrity
			}
			if _, err = w.Write(buffer[:n]); err != nil {
				return err
			}
			if progress != nil {
				progress(done, asset.size)
			}
		}
		if e == io.EOF {
			break
		}
		if e != nil {
			return e
		}
		if err = ctx.Err(); err != nil {
			return err
		}
	}
	if done != asset.size || !strings.EqualFold(hex.EncodeToString(hash.Sum(nil)), asset.sha256) {
		return errPortableIntegrity
	}
	if err = ctx.Err(); err != nil {
		return err
	}
	if _, err = tmp.Seek(0, io.SeekStart); err != nil {
		return err
	}
	out, err := os.OpenFile(dest, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	finalHash := sha256.New()
	n, err := io.Copy(io.MultiWriter(out, finalHash), tmp)
	if err == nil {
		err = out.Sync()
	}
	closeErr := out.Close()
	if err == nil && (n != asset.size || !strings.EqualFold(hex.EncodeToString(finalHash.Sum(nil)), asset.sha256)) {
		err = errPortableIntegrity
	}
	if err == nil {
		err = closeErr
	}
	if err != nil {
		_ = os.Remove(dest)
	}
	return err
}
