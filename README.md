# Vynero

Vynero is an unofficial desktop Spotify player. It adds lyric translations, desktop lyrics, an optional taskbar or menu-bar player, visualizers and custom themes. Spotify is unaffiliated with this project.

## Windows Preview

Use the portable Windows x64 ZIP from the [GitHub releases](https://github.com/3mr-ops/Vynero/releases). Extract the complete archive to a new folder and open `VyneroPreview.exe`. Windows WebView2 is required. No installer is needed. Quit another running Preview before opening this one; it uses the same isolated Preview profile. See each release manifest for actual checks and remaining limitations.

Existing profiles are retained deliberately for compatibility. The display name is changed, but private storage identifiers remain stable. The separate Preview still uses its existing isolated profile. No sign-in tokens or credentials are copied or migrated by the rebrand.

Optional offline translation is available from Settings > Lyrics. It requires a separately approved model/runtime download. It is not required for initial launch. The portable uninstaller removes selected app files and keeps the shared profile, sign-in state and downloaded model data.

## Features

- Synchronized and desktop lyrics, translation options and lyric quotes.
- Custom themes, album art and multiple visualizers, with Arabic RTL support.
- Local listening statistics, playlist folders, queue controls, and onboarding.
- Cover Carousel with centered timed lyrics and an experimental CD Case with album or playlist context and queue or lyrics panel.
- Cover-to-header transitions and a theme-aware current-track indicator in album and playlist rows.
- Separate Preview and release builds; no physical FPS claim based on simulated tests alone.

See the bilingual [Vynero website](https://3mr-ops.github.io/Vynero/) for the existing gallery and verified release downloads. Previews are experimental; native macOS/Linux and any unsigned installer are not qualified by the current Windows preview. The final Vynero logo is based on the approved B original vector; see resources/brand.

## Source and credits

See [source provenance and compatibility notes](SOURCE-PROVENANCE.md). The upstream project and contributors remain credited; all existing copyright and license notices are preserved. Vynero is released under the [AGPL-3.0 license](LICENSE); third-party notices are in [licenses](licenses). Offer exact corresponding source with any distributed binary.
