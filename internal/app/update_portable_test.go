package app

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"vinyl/internal/l10n"
)

type portableTransport func(*http.Request) (*http.Response, error)

func (f portableTransport) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func portableFixture(t *testing.T, data []byte) *officialGitHubRelease {
	t.Helper()
	digest := sha256.Sum256(data)
	var meta officialGitHubRelease
	if err := json.Unmarshal([]byte(`{"tag_name":"v1.3.6","assets":[{"name":"Vynero-1.3.6-windows-x64.zip","state":"uploaded","browser_download_url":"https://github.com/3mr-ops/Vynero/releases/download/v1.3.6/Vynero-1.3.6-windows-x64.zip"}]}`), &meta); err != nil {
		t.Fatal(err)
	}
	meta.Assets[0].Digest = "sha256:" + hex.EncodeToString(digest[:])
	meta.Assets[0].Size = int64(len(data))
	meta.Body = "**Windows ZIP SHA-256:** `" + hex.EncodeToString(digest[:]) + "`"
	return &meta
}
func portableFixtureClient(t *testing.T, meta *officialGitHubRelease, data []byte, requests *[]string) *http.Client {
	t.Helper()
	return &http.Client{Transport: portableTransport(func(req *http.Request) (*http.Response, error) {
		if req.Header.Get("Authorization") != "" || req.Header.Get("Cookie") != "" {
			t.Fatal("unexpected auth")
		}
		*requests = append(*requests, req.URL.String())
		var body []byte
		switch req.URL.String() {
		case officialReleaseAPI:
			body, _ = json.Marshal(meta)
		case officialWindowsBase + "v1.3.6/Vynero-1.3.6-windows-x64.zip":
			body = data
		default:
			t.Fatalf("untrusted request %s", req.URL)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(bytes.NewReader(body)), ContentLength: int64(len(body)), Header: make(http.Header), Request: req}, nil
	})}
}

func TestPortableUpdateStableMetadata(t *testing.T) {
	for _, c := range []struct {
		name   string
		change func(*officialGitHubRelease)
		want   bool
		fail   bool
	}{
		{"stable", func(m *officialGitHubRelease) {}, true, false},
		{"notes fallback", func(m *officialGitHubRelease) { m.Assets[0].Digest = "" }, true, false},
		{"github digest only", func(m *officialGitHubRelease) { m.Body = "notes" }, true, false},
		{"preview", func(m *officialGitHubRelease) { m.Prerelease = true }, false, false},
		{"draft", func(m *officialGitHubRelease) { m.Draft = true }, false, false},
		{"tag suffix", func(m *officialGitHubRelease) { m.Tag = "v1.3.6-preview" }, false, false},
		{"older", func(m *officialGitHubRelease) { m.Tag = "v1.3.4" }, false, false},
		{"same", func(m *officialGitHubRelease) { m.Tag = "v1.3.5" }, false, false},
		{"wrong URL", func(m *officialGitHubRelease) { m.Assets[0].URL = "https://evil.example/update.zip" }, false, true},
		{"missing hash", func(m *officialGitHubRelease) { m.Assets[0].Digest = ""; m.Body = "notes" }, false, true},
		{"mismatched hash", func(m *officialGitHubRelease) { m.Assets[0].Digest = "sha256:" + strings.Repeat("a", 64) }, false, true},
		{"duplicate", func(m *officialGitHubRelease) { m.Assets = append(m.Assets, m.Assets[0]) }, false, true},
		{"not uploaded", func(m *officialGitHubRelease) { m.Assets[0].State = "new" }, false, true},
		{"too large", func(m *officialGitHubRelease) { m.Assets[0].Size = maxPortableUpdate + 1 }, false, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			meta := portableFixture(t, []byte("synthetic package"))
			c.change(meta)
			var requests []string
			found, err := checkPortableUpdate(context.Background(), portableFixtureClient(t, meta, nil, &requests), "1.3.5")
			if (found != nil) != c.want || (err != nil) != c.fail {
				t.Fatalf("found=%v err=%v", found, err)
			}
			if len(requests) != 1 || requests[0] != officialReleaseAPI {
				t.Fatal(requests)
			}
		})
	}
	if !newerStableVersion("v1.10.0", "1.9.9") || newerStableVersion("v1.03.6", "1.3.5") {
		t.Fatal("version comparison")
	}
	for _, raw := range []string{"http://release-assets.githubusercontent.com/a", "https://release-assets.githubusercontent.com.evil.example/a", "https://user@release-assets.githubusercontent.com/a", "https://release-assets.githubusercontent.com:9443/a"} {
		u, _ := url.Parse(raw)
		if officialAssetRedirect(u) {
			t.Fatal(raw)
		}
	}
	u, _ := url.Parse("https://release-assets.githubusercontent.com/path")
	if !officialAssetRedirect(u) {
		t.Fatal("official CDN refused")
	}
}

func TestPortableUpdateDownloadIntegrity(t *testing.T) {
	data := []byte("synthetic inert test package")
	meta := portableFixture(t, data)
	for _, c := range []struct {
		name     string
		body     []byte
		existing bool
		want     error
	}{
		{"verified", data, false, nil},
		{"tampered", bytes.Repeat([]byte{'x'}, len(data)), false, errPortableIntegrity},
		{"truncated", data[:len(data)-1], false, errPortableIntegrity},
		{"no overwrite", data, true, os.ErrExist},
	} {
		t.Run(c.name, func(t *testing.T) {
			var requests []string
			found, err := checkPortableUpdate(context.Background(), portableFixtureClient(t, meta, c.body, &requests), "1.3.5")
			if err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(t.TempDir(), found.portable.name)
			if c.existing {
				if err = os.WriteFile(path, []byte("keep me"), 0600); err != nil {
					t.Fatal(err)
				}
			}
			err = found.portable.download(context.Background(), path, nil)
			if !errors.Is(err, c.want) {
				t.Fatalf("err=%v want=%v", err, c.want)
			}
			b, readErr := os.ReadFile(path)
			switch {
			case c.want == nil:
				if readErr != nil || !bytes.Equal(b, data) {
					t.Fatalf("bad download %q %v", b, readErr)
				}
			case c.existing:
				if string(b) != "keep me" {
					t.Fatal("overwritten")
				}
			default:
				if !errors.Is(readErr, os.ErrNotExist) {
					t.Fatal("invalid ZIP left behind")
				}
			}
			entries, _ := os.ReadDir(filepath.Dir(path))
			for _, e := range entries {
				if strings.HasSuffix(e.Name(), ".part") {
					t.Fatal("partial download left behind")
				}
			}
		})
	}
}

func TestPortableUpdateUserAction(t *testing.T) {
	for _, lang := range []string{"en", "ar"} {
		t.Run(lang, func(t *testing.T) {
			testLanguage(t, lang)
			found := &release{Version: "1.3.6", portable: &portableUpdateAsset{name: "Vynero-1.3.6-windows-x64.zip"}}
			a, relaunched := updateApp(found, nil)
			calls := 0
			path := filepath.Join(t.TempDir(), found.portable.name)
			a.upd.chooseDownload = func(name string) (string, error) {
				calls++
				if name != found.portable.name {
					t.Fatal(name)
				}
				return path, nil
			}
			a.upd.revealDownload = func(got string) error {
				if got != path {
					t.Fatal(got)
				}
				calls++
				return nil
			}
			found.portable.download = func(_ context.Context, got string, progress func(int64, int64)) error {
				if got != path {
					t.Fatal(got)
				}
				calls++
				progress(100, 100)
				return nil
			}
			a.checkUpdate(false)
			if calls != 0 {
				t.Fatal("automatic check downloaded or asked for a path")
			}
			v := ui.NewTester(a.view, 1200, 820)
			if lang == "ar" {
				v.SetDirection(ui.RightToLeft)
			}
			v.Frame()
			// Click update notification opens appropriate settings section.
			if err := v.Click(l10n.T("New version  [2]") + found.Version); err != nil {
				t.Fatal(err)
			}
			v.Frame()
			if a.settingsSection != settingsSystem || a.route.page != pageSettings {
				t.Fatal("badge failed to open update settings")
			}
			// Settings contain explicit action; no automatic installation.
			if err := v.Click(l10n.T("Download update")); err != nil {
				t.Fatal(err)
			}
			v.Frame()
			if calls != 2 || *relaunched != 0 || a.upd.stage != updateReady || a.upd.downloadPath != path {
				t.Fatalf("state=%v calls=%d relaunch=%d", a.upd.stage, calls, *relaunched)
			}
			if err := v.Click(l10n.T("Show downloaded ZIP")); err != nil {
				t.Fatal(err)
			}
			v.Frame()
			if calls != 3 {
				t.Fatal("verified ZIP path not revealed")
			}
			a.checkUpdate(false)
			if a.upd.stage != updateReady || calls != 3 {
				t.Fatal("same release check lost verified ready state")
			}
			a.upd.check = func(context.Context) (*release, error) {
				return &release{Version: "1.3.7", portable: &portableUpdateAsset{}}, nil
			}
			a.checkUpdate(false)
			if a.upd.stage != updateAvailable || a.upd.found.Version != "1.3.7" {
				t.Fatal("downloaded but uninstalled update blocked newer notification")
			}
		})
	}
}
