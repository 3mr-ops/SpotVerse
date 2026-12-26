<p align="center">
  <img src="docs/vynero-readme/banner.svg" width="900" alt="Vynero. A desktop player built around your music.">
</p>

<h1 align="center">Vynero</h1>

<p align="center">An independent Spotify desktop player with expressive lyrics, album-art visualizers, and a Windows taskbar player.</p>

<p align="center">
  <strong><a href="https://github.com/3mr-ops/Vynero/releases/download/v1.3.10/Vynero-1.3.10-windows-x64.zip">Download Windows x64</a></strong>
  · <a href="https://3mr-ops.github.io/Vynero/">Product tour</a>
  · <a href="https://3mr-ops.github.io/Vynero/ar.html" lang="ar">العربية</a>
  · <a href="https://github.com/3mr-ops/Vynero/releases/tag/v1.3.10">Release notes</a>
</p>

## Find your way around

| Space | What you can do |
| --- | --- |
| **Home & library** | Rearrange Home sections and widgets, pin playlist folders, switch between list and grid views, and use search suggestions. |
| **Lyrics & artwork** | Switch between Lyrics, Stage, and List. Try Focused lyrics, translation, desktop lyrics, or artwork modes such as turntable, cassette, CD, and Spectrum Cover. |
| **Appearance & players** | Change themes, icons, and colors. Use the compact mini player or choose from 20 Windows taskbar appearances. |
| **Playback & queue** | Search and reorder the queue, undo changes, set a sleep timer, use shortcuts, and review optional local listening stats. |
| **Lyric Quote Studio** | Select lines, style the text and artwork, and copy or save the quote as a PNG. The app supports English and Arabic RTL. |

### What’s new in Vynero 1.3.10

- **CD Case in motion.** The whole case, booklet, and disc now animate into and out of the real bottom player, just like the other Now Playing visualizers. Reverse the transition mid-flight without a jump or a duplicate floating cover.
- **A smoother handoff.** The actual dock thumbnail remains the destination, including when a music-video preference is enabled on an audio track. Reduced Motion still skips the transition, and English and Arabic layouts stay mirrored.

### Introduced in Vynero 1.3.9

- **About & Updates.** A dedicated Settings tab for the installed version, credits, and update controls. Update notifications and Settings searches open it directly.
- **Review what’s changing.** The new release's changelog appears above the Update and restart action. A changed release or revised notes detected during a fresh update check must be reviewed again before installation.
- **Responsive access.** The new page and navigation support English and Arabic, with compact layouts and keyboard-accessible controls.

### Introduced in Vynero 1.3.8

- **Artist pages, reimagined.** Immersive photography that blends into the page, a featured or latest release, top songs and discography. Square artist photos fill the banner naturally without stretching.
- **Your personal artwork.** Customize album and artist titles and images locally, and position the artist photo and transparent PNG title directly in the layout editor. Your changes stay in Vynero; the provider’s artwork and metadata remain unchanged. Album and playlist menus offer more library and queue actions.
- **Smoother physical-media visualizers.** CD Case crossfades previous and next case artwork; Cover Carousel glides in both directions with improved hover, swipe and playlist handoff, preserving the real playback context.

Already on Vynero 1.3.6 or later? Use **Update and restart** in the app.

### Introduced in Vynero 1.3.7

- **Interactive in-app tour.** Nine guided steps, previews of every selectable theme and all 14 visualizers, Classic and Focused lyrics, synchronized word highlighting and separate desktop/taskbar lyric styles. Previewing a style never changes the listener’s settings or playback.
- **Explore the app.** Links open the actual Appearance, Lyrics and Now Playing screens; back, skip and replay are available. English and Arabic, compact layout, keyboard access and reduced motion were tested.
- **A cleaner product site.** Automatically fading visualizer showcase, hover pause, centered screenshot zoom and arrow-key navigation. [See the new lookbook](https://3mr-ops.github.io/Vynero/).

### Introduced in Vynero 1.3.6

- **Secure in-app updates.** Managed Windows portable installs check stable releases and offer **Update and restart** with a pinned release signature, SHA-256 verification, and rollback. Unsafe or modified folders fall back to a verified ZIP download. Version 1.3.6 was the first trusted baseline. Existing 1.3.6 or later users can use Update and restart; earlier releases require a manual install once.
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

These are short synthetic process-only measurements, not guaranteed instantaneous CPU or physical-display FPS. Some individual intervals exceed the 90 Hz frame budget. These historical figures were measured for 1.3.5, not 1.3.10. Full historical validation is in the [1.3.5 release notes](https://github.com/3mr-ops/Vynero/releases/tag/v1.3.5).

### A closer look

<p>
  <a href="https://3mr-ops.github.io/Vynero/#features"><img src="https://3mr-ops.github.io/Vynero/vynero/editorial/queue-mcr-505-en.webp" width="530" alt="Now Playing List with artwork and the upcoming queue"></a>
  <a href="https://3mr-ops.github.io/Vynero/#features"><img src="https://3mr-ops.github.io/Vynero/vynero/editorial/quote-505-compact-en.webp" width="264" alt="Lyric Quote Studio with type choices and a PNG preview"></a>
</p>

*Actual Vynero 1.3.6 renderer output using a demo queue with genuine Arctic Monkeys and My Chemical Romance album artwork. [Artwork credits](https://3mr-ops.github.io/Vynero/vynero/editorial/feature-captures-provenance.json).*

[Compare all 20 taskbar appearances](https://3mr-ops.github.io/Vynero/#player-showcase) · [Explore themes and visualizers](https://3mr-ops.github.io/Vynero/#themes)

## Run the Windows release

1. Download the [Windows x64 ZIP](https://github.com/3mr-ops/Vynero/releases/download/v1.3.10/Vynero-1.3.10-windows-x64.zip) and extract it to a new folder.
2. Close the regular app and run `Vynero.exe`. Windows WebView2 is required. The release uses the normal profile. Existing Windows Preview users may run `Vynero.exe --reuse-preview-profile` to reuse their current isolated settings and sign-in state without copying data.
3. Sign in to Spotify to use account features. Lyrics, translation, and timing depend on the track and provider. Optional offline translation requires a separate model and runtime download and additional disk space.

The official Windows portable executable is not Authenticode-signed. The ZIP is independently authenticated for Vynero in-app updates with its pinned Ed25519 public key. The [release notes](https://github.com/3mr-ops/Vynero/releases/tag/v1.3.10) document the test coverage and remaining limits. A macOS package is unavailable for this release. Real-display 90 FPS and sample-accurate gapless playback were not independently verified.

## Source, setup, and credits

- [Exact released source](https://github.com/3mr-ops/Vynero/tree/v1.3.10) · [Matching source ZIP](https://github.com/3mr-ops/Vynero/archive/refs/tags/v1.3.10.zip) · [SHA-256 in release notes](https://github.com/3mr-ops/Vynero/releases/tag/v1.3.10)
- [Development setup](https://github.com/3mr-ops/Vynero/blob/v1.3.10/DEVELOPMENT.en.md) · [Source provenance and profile compatibility](https://github.com/3mr-ops/Vynero/blob/v1.3.10/SOURCE-PROVENANCE.md) · [Previous SpotVerse setup](https://github.com/3mr-ops/Vynero/blob/fa7dfb7e0e15c052cabe4b9693f1764448355e02/README.md)
- Vynero continues the work of [MySpotify](https://github.com/margbug01/MySpotify) and its contributors. SpotVerse credits include Discord `0amr`. Spotify is unaffiliated with Vynero.
- [AGPL-3.0 license](https://github.com/3mr-ops/Vynero/blob/v1.3.10/LICENSE) · [Third-party notices](https://github.com/3mr-ops/Vynero/tree/v1.3.10/licenses)
