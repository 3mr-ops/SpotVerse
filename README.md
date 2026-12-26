<p align="center">
  <img src="docs/vynero-readme/banner.svg" width="900" alt="Vynero. A desktop player built around your music.">
</p>

<h1 align="center">Vynero</h1>

<p align="center">An independent Spotify desktop player with expressive lyrics, album-art visualizers, and a Windows taskbar player.</p>

<p align="center">
  <strong><a href="https://github.com/3mr-ops/Vynero/releases/download/v1.3.0-preview/Vynero-1.3.0-windows-x64-PREVIEW-candidate.zip">Download Windows x64 Preview</a></strong>
  · <a href="https://3mr-ops.github.io/Vynero/">Product tour</a>
  · <a href="https://3mr-ops.github.io/Vynero/ar.html" lang="ar">العربية</a>
  · <a href="https://github.com/3mr-ops/Vynero/releases/tag/v1.3.0-preview">Release notes</a>
</p>

## Find your way around

| Space | What you can do |
| --- | --- |
| **Home & library** | Rearrange Home sections and widgets, pin playlist folders, switch between list and grid views, and use search suggestions. |
| **Lyrics & artwork** | Switch between Lyrics, Stage, and List. Try Focused lyrics, translation, desktop lyrics, or artwork modes such as turntable, cassette, CD, and Spectrum Cover. |
| **Appearance & players** | Change themes, icons, and colors. Use the compact mini player or choose from 20 Windows taskbar appearances. |
| **Playback & queue** | Search and reorder the queue, undo changes, set a sleep timer, use shortcuts, and review optional local listening stats. |
| **Lyric Quote Studio** | Select lines, style the text and artwork, and copy or save the quote as a PNG. The app supports English and Arabic RTL. |

### What’s coming in the next Windows preview

The next preview is a candidate under verification. Its release and exact corresponding source links will be updated after the package is verified.

- **Artwork transitions.** Open albums and playlists from supported visible covers in Home, Library, Search, artist releases, and folders; artwork flows into the collection header while details load. Dock artwork also flows into Now Playing across supported visualizers and both interface directions. Normal navigation remains available when the cover, safe transition geometry, or motion preference prevents this effect.
- **Now-playing indicator.** Four theme-colored bars mark the active track in album and playlist rows. They remain visible but still when paused or Reduce Motion is enabled.
- **CD case.** Open a digital jewel case with stable geometry, prismatic disc reflections, the actual playlist/album booklet and heading context switch, ordered previous/upcoming case artwork, and a queue or synchronized lyrics panel. Track skips crossfade artwork, and disc rotation eases down and accelerates at track boundaries.
- **Cover Carousel.** Navigate actual playback order by dragging, swiping, or selecting the neighboring covers, with blurred and faded artwork edges, provider queue-preserving back navigation, and interactive title/artist links. Its centered Lyrics view combines word-timed glow, staggered dissolve, and blurred artwork behind the text.
- **Local Smart Shuffle.** Vynero-managed queues can add up to five related suggestions from already-loaded collections and artist metadata. Spotify-owned Connect queues cannot enable Spotify’s native Smart Shuffle through a documented API; Vynero explains that limitation rather than silently doing nothing, and does not take over a provider-owned queue.
- **Visual and rendering refinements.** Continuous curved glass/Chrome rims, reused artwork and case elements, bounded spinning-disc redraws, paced carousel movement, and exact clip-mask rendering improvements. Stable visualizer switching, retained animated lyric glyphs, weighted artwork memory and a Windows Direct3D driver-thread request reduce unnecessary work without removing animations or guaranteeing a particular physical-display frame rate.

### A closer look

<p>
  <a href="https://3mr-ops.github.io/Vynero/#features"><img src="docs/vynero-readme/queue.png" width="530" alt="Now Playing List with artwork and the upcoming queue"></a>
  <a href="https://3mr-ops.github.io/Vynero/#features"><img src="docs/vynero-readme/quote-studio.png" width="264" alt="Lyric Quote Studio with type choices and a PNG preview"></a>
</p>

*Vynero Preview renderer output using sample tracks, artwork, and text.*

[Compare all 20 taskbar appearances](https://3mr-ops.github.io/Vynero/#player-showcase) · [Explore themes and visualizers](https://3mr-ops.github.io/Vynero/#themes)

## Run the Windows preview

1. Download the [19.6 MiB Windows x64 ZIP](https://github.com/3mr-ops/Vynero/releases/download/v1.3.0-preview/Vynero-1.3.0-windows-x64-PREVIEW-candidate.zip) and extract it to a new folder.
2. Close the regular app and run `VyneroPreview.exe`. Windows WebView2 is required. The preview uses a separate profile.
3. Sign in to Spotify to use account features. Lyrics, translation, and timing depend on the track and provider. Optional offline translation requires a separate model and runtime download and additional disk space.

The Windows preview is unsigned. The [release notes](https://github.com/3mr-ops/Vynero/releases/tag/v1.3.0-preview) document the test coverage and remaining limits. A macOS package is unavailable for this release. Real-display 90 FPS and sample-accurate gapless playback were not independently verified.

## Source, setup, and credits

- [Exact released source](https://github.com/3mr-ops/Vynero/tree/70c627df8db1d4f0642d17618c3f776b0fbab79e) · [Matching source ZIP](https://github.com/3mr-ops/Vynero/releases/download/v1.3.0-preview/Vynero-1.3.0-exact-source.zip) · [SHA-256 checksums](https://github.com/3mr-ops/Vynero/releases/download/v1.3.0-preview/SHA256SUMS.txt)
- [Development setup](https://github.com/3mr-ops/Vynero/blob/70c627df8db1d4f0642d17618c3f776b0fbab79e/DEVELOPMENT.en.md) · [Source provenance and profile compatibility](https://github.com/3mr-ops/Vynero/blob/70c627df8db1d4f0642d17618c3f776b0fbab79e/SOURCE-PROVENANCE.md) · [Previous SpotVerse setup](https://github.com/3mr-ops/Vynero/blob/fa7dfb7e0e15c052cabe4b9693f1764448355e02/README.md)
- Vynero continues the work of [MySpotify](https://github.com/margbug01/MySpotify) and its contributors. SpotVerse credits include Discord `0amr`. Spotify is unaffiliated with Vynero.
- [AGPL-3.0 license](https://github.com/3mr-ops/Vynero/blob/70c627df8db1d4f0642d17618c3f776b0fbab79e/LICENSE) · [Third-party notices](https://github.com/3mr-ops/Vynero/tree/70c627df8db1d4f0642d17618c3f776b0fbab79e/licenses)
