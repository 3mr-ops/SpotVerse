# Signed, single-asset Windows portable update design

The current official Windows ZIP is built with plain Go, without a MyGo
update feed or a pinned Ed25519 public key. The existing MyGo updater
requires both build-time settings, a platform manifest, and a signed
tar.gz (or delta). Publishing those as separate attachments would violate
the one-uploaded-Windows-ZIP packaging decision. A checksum on the
GitHub release is useful for detecting incomplete or corrupted transfers,
but it is not an independent release signature: GitHub controls both the
asset and its metadata.

## One uploaded asset, separate offline signing

Keep `Vynero-VERSION-windows-x64.zip` as the sole uploaded binary asset.
It must contain the complete existing portable package, including notices.
GitHub supplies its own source archive links automatically.

Use a separately provisioned Ed25519 release key. Keep the **private key**
offline or in an approved signing service with restricted access. Never put
it into the repository, build arguments, release notes, or an app binary.
The official baseline build selects `-tags=vynero_signed_release`, which pins the **public key only** from `resources/brand/windows-update-public-key.txt` in the matching Windows-amd64 release-only source (standard
base64 encoding of exactly 32 raw Ed25519 public-key bytes). The repository contains only the reviewed public verification key; the owner retains the separately encrypted private key. A copy with no
pinned key cannot establish trust from a later network response; it must
remain a checksum-verified manual downloader. Users must install the first
trusted public-key baseline by their existing official installation method.
No key rotation is implicit: a new key requires a separately approved,
authenticated transition or trusted baseline.

After building and validating the final ZIP, sign the following **exact**
UTF-8 message using the offline key. Fields have LF line endings and the
last line ends in LF. Use decimal bytes, lowercase hexadecimal SHA-256,
and the exact stable numeric version and package name; no quotes or
trailing spaces.

```text
Vynero portable update signature v1
repository=3mr-ops/Vynero
platform=windows-x64
version=1.3.6
file=Vynero-1.3.6-windows-x64.zip
size=EXACT_BYTE_COUNT
sha256=LOWERCASE_SHA256
```

Record only the resulting **signature** (standard base64 of the 64-byte
Ed25519 signature) in the GitHub release notes. The notes must contain
exactly one dedicated line per value:

```markdown
**Windows ZIP SHA-256:** `LOWERCASE_SHA256`
**Windows ZIP Ed25519 signature:** `BASE64_SIGNATURE`
```

The signed message binds repository, platform, stable version, filename,
size, and digest, not only archive bytes. A signature for an older version
cannot be relabeled as a newer version. The updater continues to reject
drafts/prereleases, downgrades, unexpected asset origins/names, malformed
metadata, mismatched GitHub-asset vs notes checksums, and oversized
downloads. It must not read any key from the release itself.

The code in `internal/app/update_portable_signed.go` tests this contract
with an intentionally public deterministic **test-only** key. The staged
archive is verified again against the signed identity, then extracted to
an isolated directory using confined filesystem access, regular files,
strict Windows-safe paths, bounded byte/member counts, unique
case-insensitive names, and the known portable package files. Failed
staging cleans up. This code does not execute or replace the application.

## Final native installation gate (implemented, disabled pending native validation)

For a future keyed Windows build, the existing explicit Upgrade action can
ask the user to confirm installation and restart, not simply download.
Before mutating disk:

1. Require an authenticated stable update and verify the exact package
   again. Refuse missing/invalid signature rather than downgrade silently
   to unsigned automatic installation. Show explicit manual download
   instructions when the installed build has no pinned key.
2. Resolve and verify the running normal `Vynero.exe` and its actual
   portable package directory. Require the current `RELEASE.txt` marker,
   installed executable hash/version and known owned paths, no writable
   reparse/symlink escapes, and a same-volume writable staging directory.
   Reject renamed/nonportable copies or unexpected collisions. Do not
   inspect, copy or alter profiles, tokens, caches, user-created files,
   shortcuts unrelated to this package, or other installations.
3. Reuse MyGo's existing Windows rollback-capable `swapFiles` machinery
   through a narrow **signed-package-only** boundary, rather than exposing
   an unchecked generic swap method. It already retries in-use renames,
   backs up the old executable, rolls back failures, and retains entries
   not listed as managed. The stable portable packager now ships a known managed
   per-file SHA-256 inventory at `.vynero-package.json`. The app verifies
   both old and new inventories, refuses modified paths and unexpected
   additions inside the managed license directory, and preserves unrelated
   top-level user files. Preserve the running executable path so existing Start
   shortcuts remain correct.
4. Only after explicit user approval and successful replacement, use
   `mygo.App.Relaunch()`; it keeps original launch arguments, including
   `--reuse-preview-profile`, and the ordinary quit/save sequence. If
   replacement or restart is refused or fails, retain/restore the previous
   package and report the failure. Confirm startup of the new version
   before discarding a recoverable backup; clean only the transaction's
   own recorded files on the next launch, not wildcard user files.
5. Native Windows tests of a running portable executable, file-in-use
   rollback, locked/read-only destination, same-path Start shortcut,
   original and explicitly reused isolated profile, and failure recovery
   are required before enabling this in the public build. Headless tests
   alone are not proof that replacement and restart work on Windows.

The explicit Update and restart action is implemented but gated by the
build-time variable `-X vinyl/internal/app.portableUpdateInstallValidated=1`.
Do not set it until the Windows native replacement/recovery/relaunch
and profile checks above are complete. Without that native qualification,
the published app retains its verified manual ZIP workflow; unmanaged
install folders and failed preflight/swap fall back to manual download.
The signed stage and swap use the running executable's existing path;
the relaunch uses MyGo's ordinary argument-preserving API. A future
qualified baseline must contain both the pinned public key and its
installed package inventory. No real key is provisioned in this change.

## Operator release workflow

After native qualification, compile the official Windows portable build with
`-tags=vynero_signed_release`. The tagged source pins the reviewed public key
and enables the qualified native installer. The packager checks the recorded
build tag, the committed public key and release-only source; it refuses an
unqualified or unkeyed stable executable.
Sign only the final checked package using `tools/Sign-VyneroPortableRelease.ps1`,
with `-Version`, `-Package`, `-ExpectedSha256`, `-ExpectedBytes` and the operator's
external `-SigningDirectory`. The script reads the DPAPI-encrypted credential on
the signing PC, verifies that its public identity matches the repository, and
outputs only the two public release-note lines. The exact native running-dummy
replacement, locked-stage rollback, relaunch marker and argument tests passed
on Windows x64; this is isolated validation rather than a real user's update.
Never copy the encrypted credential into the repository or to a cloud build.
