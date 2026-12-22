package app

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// Pinned provenance:
// https://github.com/astral-sh/python-build-standalone/releases/expanded_assets/20261211
// https://pypi.org/project/ctranslate2/4.8.3/
// https://pypi.org/project/numpy/2.2.6/
// https://pypi.org/project/sentencepiece/0.2.1/
// https://pypi.org/project/PyYAML/6.0.2/
// Python, packages, and models are installed only after the user explicitly
// selects Download M2M100. All bytes are verified before extraction/use.
type m2mDownloadAsset struct {
	name, url, sha256 string
	maxBytes          int64
}

const m2mMiB = 1 << 20

func m2mWheel(name, blake, hash string) m2mDownloadAsset {
	return m2mDownloadAsset{name, "https://files.pythonhosted.org/packages/" + blake[:2] + "/" + blake[2:4] + "/" + blake[4:] + "/" + name, hash, 64 * m2mMiB}
}

func macM2MAssets(arch string) (python m2mDownloadAsset, wheels, models []m2mDownloadAsset, err error) {
	var target, pyHash string
	switch arch {
	case "arm64":
		target, pyHash = "aarch64", "d23c2f686408b109ed02e3ad3aa23cbd7dcc2da2cc98b52a7992f1b368a74d97"
		wheels = []m2mDownloadAsset{
			m2mWheel("ctranslate2-4.8.3-cp312-cp312-macosx_11_0_arm64.whl", "94b2a0908acaef272524e084b022775e0e5c5877e6216057246fb30b9957341f", "116b7d90fbd704e990ba21f87b484dbdd3b1d9836fb7e642f4939237322bac83"),
			m2mWheel("numpy-2.2.6-cp312-cp312-macosx_11_0_arm64.whl", "66ee560deadcdde6c2f90200450d5938f63a34b37e27ebff162810f716f6a230", "de749064336d37e340f640b05f24e9e3dd678c57318c7289d222a8a2f543e90c"),
			m2mWheel("sentencepiece-0.2.1-cp312-cp312-macosx_11_0_arm64.whl", "198442eb3ce4796777a1b5d3699dfd4dca85113e68b637f194a6c8d786f16a04", "d9381351182ff9888cc80e41c632e7e274b106f450de33d67a9e8f6043da6f76"),
			m2mWheel("PyYAML-6.0.2-cp312-cp312-macosx_11_0_arm64.whl", "a80c38374f5bb272c051e2a69281d71cba6fdb983413e6758b84482905e29a5d", "ce826d6ef20b1bc864f0a68340c8b3287705cae2f8b4b1d932177dcc76721725"),
		}
	case "amd64":
		target, pyHash = "x86_64", "d642d077d284f2cb95c9ddef23f186257f3383ea6a8d249c54cb4129f6f0a88e"
		wheels = []m2mDownloadAsset{
			m2mWheel("ctranslate2-4.8.3-cp312-cp312-macosx_11_0_x86_64.whl", "4de0f82cd7926e74f812b1cb88b3616baa8cbdca3a8231ece516f773b61a373b", "2bcbc6d49aca405dbb94f06437e8060107e52db9df0235c49a7aa9d99a3996e4"),
			m2mWheel("numpy-2.2.6-cp312-cp312-macosx_10_13_x86_64.whl", "825dc00588b6cf18e1da539b45d3598d3557084990dcc4331960c15ee776ee41", "41c5a21f4a04fa86436124d388f6ed60a9343a6f767fced1a8a71c3fbca038ff"),
			m2mWheel("sentencepiece-0.2.1-cp312-cp312-macosx_10_13_x86_64.whl", "887eff23008899a58678e98c6ff592bf4d368eee5a71af96d0df6b38a039dd4f", "56dd39a3c4d6493db3cdca7e8cc68c6b633f0d4195495cbadfcf5af8a22d05a6"),
			m2mWheel("PyYAML-6.0.2-cp312-cp312-macosx_10_9_x86_64.whl", "860cc581167fc46d6d6d7ddcfb8c843a4de25bdd27e4466938109ca68492292c", "c70c95198c015b85feafc136515252a261a84561b7b1d51e3384e0655ddf25ab"),
		}
	default:
		return python, nil, nil, errors.New("unsupported macOS architecture")
	}
	name := "cpython-3.12.16+20261211-" + target + "-apple-darwin-install_only.tar.gz"
	python = m2mDownloadAsset{name, "https://github.com/astral-sh/python-build-standalone/releases/download/20261211/" + strings.Replace(name, "+", "%2B", 1), pyHash, 96 * m2mMiB}
	wheels = append(wheels,
		m2mWheel("py3langid-0.3.0-py3-none-any.whl", "9d1c8212ea872d236af0aea37043fb6feeaa9a43449183782b19d342f8ddd343", "38f022eec31cf9a2bf6f142acb2a9b350fd7d0d5ae7762b1392c6d3567401fd3"),
		m2mWheel("setuptools-80.9.0-py3-none-any.whl", "a3dc17031897dae0efacfea57dfd3a82fdd2a2aeb58e0ff71b77b87e44edc772", "062d34222ad13e0cc312a4c02d73f059e86a4acbfbdea8f8f76b28c99f306922"),
	)
	// Match the exact CPU-only model and license shipped by the Windows
	// installer, without introducing a second translation implementation.
	base := "https://huggingface.co/mydubber-org/m2m100-418M-ct2-int8/resolve/71ff251591f41fa743595db5577a144460d77296/"
	models = []m2mDownloadAsset{
		{"config.json", base + "config.json", "72901fbd8abd89fb5cf4a388f26fc681f5c4c58a1e1a88b30b879f107270e7ee", 2 * m2mMiB},
		{"model.bin", base + "model.bin", "590e9c7e229e84de8affe7b15487660a286d3d76e44a4ca10e33099b198d9a76", 600 * m2mMiB},
		{"sentencepiece.bpe.model", base + "sentencepiece.bpe.model", "d8f7c76ed2a5e0822be39f0a4f95a55eb19c78f4593ce609e2edbc2aea4d380a", 16 * m2mMiB},
		{"shared_vocabulary.json", base + "shared_vocabulary.json", "18916ac68f9ac8fbd5250ca603dcb3861aac8672924d93a8dadc82eb3147f941", 16 * m2mMiB},
		{"LICENSE", base + "LICENSE", "52412d7bc7ce4157ea628bbaacb8829e0a9cb3c58f57f99176126bc8cf2bfc85", 2 * m2mMiB},
	}
	return python, wheels, models, nil
}

// fetchM2MAsset writes only to the caller's fresh private staging directory.
// A partial or mismatched asset is never exposed under its final filename.
func fetchM2MAsset(ctx context.Context, client *http.Client, dir string, asset m2mDownloadAsset) (string, error) {
	expected, err := hex.DecodeString(asset.sha256)
	if err != nil || len(expected) != sha256.Size || asset.maxBytes <= 0 || asset.name == "" ||
		asset.name == "." || asset.name == ".." || strings.ContainsAny(asset.name, "/\\") {
		return "", errors.New("invalid translation asset manifest")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, asset.url, nil)
	if err != nil {
		return "", err
	}
	response, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return "", fmt.Errorf("download %s: HTTP %d", asset.name, response.StatusCode)
	}
	if response.ContentLength > asset.maxBytes {
		return "", fmt.Errorf("download %s exceeded size bound", asset.name)
	}
	output, err := os.CreateTemp(dir, ".download-")
	if err != nil {
		return "", err
	}
	temp := output.Name()
	defer func() { output.Close(); os.Remove(temp) }()
	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(output, h), io.LimitReader(response.Body, asset.maxBytes+1))
	if err != nil {
		return "", err
	}
	if n == 0 || n > asset.maxBytes || !strings.EqualFold(hex.EncodeToString(h.Sum(nil)), asset.sha256) {
		return "", fmt.Errorf("download %s checksum or size did not match", asset.name)
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if err := output.Sync(); err != nil {
		return "", err
	}
	if err := output.Close(); err != nil {
		return "", err
	}
	path := filepath.Join(dir, asset.name)
	if err := os.Rename(temp, path); err != nil {
		return "", err
	}
	return path, nil
}

func macM2MMarker(arch string) string { return "M2M100-418M-INT8-darwin-" + arch + "\n" }

func macM2MRuntimeReady(dir, arch string) bool {
	if dir == "" || !filepath.IsAbs(dir) {
		return false
	}
	marker, err := os.ReadFile(filepath.Join(dir, "ready-v1"))
	if err != nil || string(marker) != macM2MMarker(arch) {
		return false
	}
	for _, name := range []string{"python/bin/python3.12", "serve.py", "model/model.bin", "model/config.json", "model/sentencepiece.bpe.model", "model/shared_vocabulary.json", "model/LICENSE"} {
		stat, err := os.Stat(filepath.Join(dir, filepath.FromSlash(name)))
		if err != nil || !stat.Mode().IsRegular() || stat.Size() == 0 {
			return false
		}
	}
	return true
}
