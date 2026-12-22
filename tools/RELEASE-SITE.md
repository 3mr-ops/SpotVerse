# SpotVerse release site (GitHub Pages)

This is the bilingual EN/AR release site. The generated static pages in `docs/` load with no JavaScript, dependency install, analytics, remote fonts, or runtime calls to GitHub/Spotify. The upstream public site uses the same GitHub Pages deployment model, but this design and its illustrations are original.

## Build and test

From the repository root, with Node.js 22+:

```sh
node tools/build-release-site.mjs
node tools/build-release-site.mjs --check
node tools/build-release-site.mjs --release-ready --check
```

The first command regenerates both locales, legacy URL redirects, sitemap and LLM-readable summaries. The second checks freshness, local links/fragment IDs, locale/RTL declarations, control characters, and the draft download gate. The third is a **mandatory release gate** and fails until all approved artifact and screenshot fields are complete. Do not publish a draft.

Optional browser acceptance check (no external network content, isolated browser profile, no account/sign-in data):

```sh
node tools/test-release-site.mjs <separate-QA-output-directory>
```

On Windows Microsoft Edge is the default test browser. On other platforms set `SPOTVERSE_QA_BROWSER` to an already installed compatible Chromium executable. Tests render EN/AR with exact 1440, 390 and 320 px viewport widths, check document and main-content fit, language switch links, FAQ interaction, and image validity, and write screenshot/JSON evidence. They do not measure app playback, real hardware rendering or platform compatibility.

## Release integration

`docs/spotverse/release-manifest.json` is deliberately empty for the draft. Populate it only with independently tested artifacts and approved captures. Do not insert guesses, third-party access tokens, personal identifiers, unofficial download URLs or fabricated test evidence. Keep the software license and upstream credits intact.

The release object must include:

- `tag`: matching published-or-approved release tag; `commit`: exact 40-character source SHA used for the candidate.
- `validatedAt`: ISO date or UTC timestamp.
- `sourceUrl`: matching tag in `https://github.com/3mr-ops/SpotVerse/tree/`.
- `approved: true`: root release owner has verified readiness.

Each download object requires:

- `platform`: `windows` or `macos`; `arch`: `x64` or `arm64`. Windows x64 and macOS ARM64 are required for the release-ready gate. Only include x64 macOS when Intel has been actually tested.
- `name`, `url`: immutable matching-tag asset URL under the SpotVerse GitHub release.
- `sha256`: measured 64-digit hexadecimal SHA-256; `sizeBytes`: measured bytes.
- `tested: true`, `packaged: true`, `testEvidence`: concrete real platform/package verification reference, not a claim based solely on cross-compilation.
- `notesEn`, `notesAr`: accurate localized restrictions and installation requirements.
- `signing`: `signed`, `notarized`, `unsigned`, or `verified`; describe actual trust/signing status in notes. Do not tell visitors to bypass system warnings.

Each screenshot is keyed by slot ID and requires:

- `file`: path under `docs/spotverse/release/` relative to `docs/`, PNG/WebP/JPG only (max 4 MiB), `width` and `height`.
- `altEn`, `altAr`, `captionEn`, `captionAr`, `credits`, `capturedAt`, `sourceCommit`, `platform`.
- `verified: true`, `noPersonalData: true`, `rightsCleared: true`. Review the actual pixels for account names/IDs, private playlists, device names, session details, explicit content and rights to display music imagery. Do not publish actual lyrics text or copyrighted artwork without the necessary authorization.
- For a real charted track capture, include `music: { trackCredit, chartSource, chartDate, cleanVerified: true }` and verify the actual music metadata and chart date independently. At least one of the hero, lyrics, or Stage slots must show verified non-explicit charted music for the requested release.

Required capture slots: `hero` (Home/Nothing), `lyrics-frost`, `arabic-rtl`, `stage`, `themes` (theme picker), `tour` (guided onboarding). No placeholders count. Additional platform shots can be added after updating the bilingual content and validating them.

When the build is actually ready, regenerate static pages, run both validation modes and the browser acceptance test, check actual direct URLs and hashes against the release artifacts, then publish using the existing repo deployment workflow. The website generator never publishes or downloads anything itself.
