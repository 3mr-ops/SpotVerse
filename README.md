<p align="center">
  <img src="docs/vynero-readme/banner.svg" width="900" alt="Vynero. A desktop player built around your music.">
</p>

<h1 align="center">Vynero</h1>

<p align="center">An independent Spotify desktop player with expressive lyrics, album-art visualizers, and a Windows taskbar player.</p>

<p align="center">
  <strong><a href="https://github.com/3mr-ops/Vynero/releases/download/v1.3.6/Vynero-1.3.6-windows-x64.zip">Download Windows x64</a></strong>
  · <a href="https://3mr-ops.github.io/Vynero/">Product tour</a>
  · <a href="https://3mr-ops.github.io/Vynero/ar.html" lang="ar">العربية</a>
  · <a href="https://github.com/3mr-ops/Vynero/releases/tag/v1.3.6">Release notes</a>
</p>

## Find your way around

| Space | What you can do |
| --- | --- |
| **Home & library** | Rearrange Home sections and widgets, pin playlist folders, switch between list and grid views, and use search suggestions. |
| **Lyrics & artwork** | Switch between Lyrics, Stage, and List. Try Focused lyrics, translation, desktop lyrics, or artwork modes such as turntable, cassette, CD, and Spectrum Cover. |
| **Appearance & players** | Change themes, icons, and colors. Use the compact mini player or choose from 20 Windows taskbar appearances. |
| **Playback & queue** | Search and reorder the queue, undo changes, set a sleep timer, use shortcuts, and review optional local listening stats. |
| **Lyric Quote Studio** | Select lines, style the text and artwork, and copy or save the quote as a PNG. The app supports English and Arabic RTL. |

### What’s new in Vynero 1.3.6

- **Secure in-app updates.** Managed Windows portable installs check stable releases and offer **Update and restart** with a pinned release signature, SHA-256 verification, and rollback. Unsafe or modified folders fall back to a verified ZIP download. This is the first trusted baseline; install 1.3.6 manually once, then update future signed releases in the app.
- **Cover Carousel / CD Case.** Keep up to three or two confirmed previous covers respectively, with safe provider navigation that never replaces the queue.
- **Lyrics and theme polish.** Matching incoming/outgoing dissolve animation while retaining glow and sung-word scale; consistent themed sidebar/search corners, inset Frosted Glass scrollbar, and no stray Nothing lyrics header divider. English and Arabic RTL, zoom, and native update fixtures passed.

[See both visualizers in the actual app renderer](https://3mr-ops.github.io/Vynero/#new-visualizers).

### Introduced in Vynero 1.3.5

Version 1.3.5 introduced the CD Case and Cover Carousel visualizers, smoother lyrics and artwork transitions, and more efficient Windows rendering.

- **Artwork transitions.** Open albums and playlists from supported visible covers in Home, Library, Search, artist releases, and folders; artwork flows into the collection header while details load. Dock artwork also flows into Now Playing across supported visualizers and both interface directions. Normal navigation remains available when the cover, safe transition geometry, or motion preference prevents this effect.
- **Now-playing indicator.** Four theme-colored bars mark the active track in album and playlist rows. They remain visible but still when paused or Reduce Motion is enabled.
- **CD case.** Open a digital jewel case with stable geometry, prismatic disc reflections, the actual playlist/album booklet and heading context switch, ordered previous/upcoming case artwork, and a queue or synchronized lyrics panel. Track skips crossfade artwork, and disc rotation eases down and accelerates at track boundaries.
- **Cover Carousel.** Navigate actual playback order by dragging, swiping, or selecting the neighboring covers, with blurred and faded artwork edges, provider queue-preserving back navigation, and interactive title/artist links. Its centered Lyrics view combines word-timed glow, staggered dissolve, and blurred artwork behind the text.
- **Local Smart Shuffle.** Vynero-managed queues can add up to five related suggestions from already-loaded collections and artist metadata. Spotify-owned Connect queues cannot enable Spotify’s native Smart Shuffle through a documented API; Vynero explains that limitation rather than silently doing nothing, and does not take over a provider-owned queue.
- **Visual and rendering refinements.** Continuous curved glass/Chrome rims, reused artwork and case elements, bounded spinning-disc redraws, paced carousel movement, and exact clip-mask rendering improvements. Stable visualizer switching, retained animated lyric glyphs, weighted artwork memory and a Windows Direct3D driver-thread request reduce unnecessary work without removing animations or guaranteeing a particular physical-display frame rate.

### 1.3.5 performance results

On the shared renderer candidate, all 16 synthetic visualizer resource runs and 16 timing runs were valid on a Ryzen 5 3600, RTX 2070 SUPER, 1920×1080 at 180 Hz.

| Metric | Measurement |
| --- | ---: |
| Steady process CPU | 0.99–4.68% |
| Sampled private working set | 49.6–95.7 MiB |
| Peak total working set | 178.3 MiB |
| CD Case / Cover Carousel CPU | 1.43% / 1.49% |
| Active frame-log completions | 94.6–123.6/s |

These are short synthetic process-only measurements, not guaranteed instantaneous CPU or physical-display FPS. Some individual intervals exceed the 90 Hz frame budget; the official build has the same renderer, with separate profile and packaging changes. These were measured for 1.3.5, not a fresh 1.3.6 benchmark. Full historical validation is in the [1.3.5 release notes](https://github.com/3mr-ops/Vynero/releases/tag/v1.3.5).

### A closer look

<p>
  <a href="https://3mr-ops.github.io/Vynero/#features"><img src="docs/vynero-readme/queue.png" width="530" alt="Now Playing List with artwork and the upcoming queue"></a>
  <a href="https://3mr-ops.github.io/Vynero/#features"><img src="docs/vynero-readme/quote-studio.png" width="264" alt="Lyric Quote Studio with type choices and a PNG preview"></a>
</p>

*Vynero renderer output (previous preview captures) using sample tracks, artwork, and text.*

[Compare all 20 taskbar appearances](https://3mr-ops.github.io/Vynero/#player-showcase) · [Explore themes and visualizers](https://3mr-ops.github.io/Vynero/#themes)

## Run the Windows release

1. Download the [Windows x64 ZIP](https://github.com/3mr-ops/Vynero/releases/download/v1.3.6/Vynero-1.3.6-windows-x64.zip) and extract it to a new folder.
2. Close the regular app and run `Vynero.exe`. Windows WebView2 is required. The release uses the normal profile. Existing Windows Preview users may run `Vynero.exe --reuse-preview-profile` to reuse their current isolated settings and sign-in state without copying data.
3. Sign in to Spotify to use account features. Lyrics, translation, and timing depend on the track and provider. Optional offline translation requires a separate model and runtime download and additional disk space.

The official Windows portable executable is not Authenticode-signed. The ZIP is independently authenticated for Vynero in-app updates with its pinned Ed25519 public key. The [release notes](https://github.com/3mr-ops/Vynero/releases/tag/v1.3.6) document the test coverage and remaining limits. A macOS package is unavailable for this release. Real-display 90 FPS and sample-accurate gapless playback were not independently verified.

## Source, setup, and credits

- [Exact released source](https://github.com/3mr-ops/Vynero/tree/1cbbdccdf5bb3ea60d85cd63120b1534b10efb9c) · [Matching source ZIP](https://github.com/3mr-ops/Vynero/archive/refs/tags/v1.3.6.zip) · [SHA-256 in release notes](https://github.com/3mr-ops/Vynero/releases/tag/v1.3.6)
- [Development setup](https://github.com/3mr-ops/Vynero/blob/1cbbdccdf5bb3ea60d85cd63120b1534b10efb9c/DEVELOPMENT.en.md) · [Source provenance and profile compatibility](https://github.com/3mr-ops/Vynero/blob/1cbbdccdf5bb3ea60d85cd63120b1534b10efb9c/SOURCE-PROVENANCE.md) · [Previous SpotVerse setup](https://github.com/3mr-ops/Vynero/blob/fa7dfb7e0e15c052cabe4b9693f1764448355e02/README.md)
- Vynero continues the work of [MySpotify](https://github.com/margbug01/MySpotify) and its contributors. SpotVerse credits include Discord `0amr`. Spotify is unaffiliated with Vynero.
- [AGPL-3.0 license](https://github.com/3mr-ops/Vynero/blob/1cbbdccdf5bb3ea60d85cd63120b1534b10efb9c/LICENSE) · [Third-party notices](https://github.com/3mr-ops/Vynero/tree/1cbbdccdf5bb3ea60d85cd63120b1534b10efb9c/licenses)
