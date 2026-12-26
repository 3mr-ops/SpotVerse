# Vynero Windows release checks

Run `powershell -NoProfile -File .\scripts\Test-VyneroSmoke.ps1` from a clean Windows checkout with the project's Go toolchain. The smoke script uses a disposable profile, refuses to pass if any named test is missing, and fails when a test fails. It does not open the installed app or sign into Spotify.

Before shipping a candidate, run the smoke suite plus the existing full test workflow. Then launch the actual Windows candidate with a test profile and check:
1. Start a playlist, see its button switch to Pause, pause it, and resume the same playlist.
2. Scroll Home both ways, open the last shelf card, and repeat with Arabic active.
3. Search, clear the box, press Down, and select a recent search. Confirm Listening Stats cards show plays and minutes in both languages.
4. Open lyrics, close all lyrics surfaces, and confirm translation stops. Relaunch the candidate and check the chosen language persists.
5. Note the candidate build and record each check as pass, fail, or not run. Do not treat a network or account blocker as a pass.

The automated tests do not verify live Spotify playback or subjective scrolling smoothness. Keep experimental builds separate from releases.

## Exact portable Windows Preview package

Use a clean final source commit, not a dirty experimental worktree. Build on a
computer with the Go toolchain declared in `go.mod` and the required module
cache available. For example (Bash, from the final source checkout):

```sh
export GOOS=windows GOARCH=amd64 CGO_ENABLED=0
GO=/absolute/path/to/go
OUT=/absolute/path/outside/the/repo
mkdir -p "$OUT"
COMMIT=$(git rev-parse HEAD)
"$GO" build -trimpath '-ldflags=-H windowsgui -s -w -X main.previewBuild=1' \
    -o "$OUT/VyneroPreview.exe" .
"$GO" version -m "$OUT/VyneroPreview.exe"
```

Keep this exact executable for candidate tests and for publishing if it passes.
The Preview build flag preserves the isolated Preview profile. Do not copy user
profiles, credentials, settings, diagnostic builds, or fixtures into a release.
The bundled COFF resource supplies the original eight icon sizes, GUI manifest,
and version fields; `resources/brand/windows-resources.json` must agree with it.
Do not replace the icon when changing the version.

After validation, create reviewed `release-notes.md` and `validation.json` (a
JSON array of concrete result strings) outside the repository. Include failures,
untested behavior and limits, not just passes. The packager must use the exact
validated executable and corresponding commit. It verifies Git build metadata,
Windows x64 GUI and embedded resources, every Git blob of the full source
archive, and the portable archive's license notices and executable:

```sh
python3 tools/package-windows-preview.py --repo "$PWD" --exe "$OUT/VyneroPreview.exe" \
    --go "$GO" --commit "$COMMIT" --notes "$OUT/release-notes.md" \
    --validation-json "$OUT/validation.json" --out "$OUT/release-assets"
```

`release-assets` must not exist beforehand. It contains four files: the portable
Windows x64 ZIP, matching exact source ZIP, release-manifest.json and
SHA256SUMS.txt. The packager does not release, sign, install, or launch anything.
Publish only after confirming the proposed preview tag is unused and points to
the exact source commit. Review the release notes and verify downloaded public
assets against the manifest and hashes; then update the existing bilingual site.
Do not imply macOS/Linux runtime qualification, signed installers, live
same-song taskbar lyric visibility, or physical 90 FPS across contexts from
headless tests alone.

## Official Windows portable release

Build the clean reviewed source with `go build -trimpath '-ldflags=-H windowsgui -s -w' -o "$OUT/Vynero.exe" .` — without the `main.previewBuild=1` flag — and qualify its normal startup separately with an isolated synthetic app-data environment. Package via `tools/package-windows-preview.py --channel stable` using the same actual validation/notes/exact-source checks above. The stable ZIP is `Vynero-<version>-windows-x64.zip`, executable `Vynero.exe`, and tag `v<version>`. It uses the historic normal Vynero storage identity rather than the isolated Preview profile: do not copy credentials or overwrite the user's existing settings during promotion. To retain an existing isolated Windows Preview profile in place, launch `Vynero.exe --reuse-preview-profile` (the release title/version stay official, storage and lock remain the existing Preview identity). Keep the existing prerelease available. This is an unsigned portable build, not a signed installer or signed automatic update. Experimental Preview-only widgets remain gated as in prior releases. Results from the shared renderer fixtures are distinct from full real-app process-tree or physical-display qualification.

To keep the official release download simple, upload only the portable Windows ZIP. The stable tag's GitHub-generated source ZIP and tarball provide the exact corresponding tagged source; verify the archive's file membership and Git blob hashes against the tag. Put the Windows SHA-256 and source link in the release notes and website. Keep the packager's exact-source ZIP, manifest, and checksum files for local integrity verification; separate uploaded copies are not required when the exact tagged source is publicly accessible from the same release page.
