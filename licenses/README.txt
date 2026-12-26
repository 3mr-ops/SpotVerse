MySpotify 里编进程序的第三方代码按各自的许可证分发，原文都在这个文件夹里。
MySpotify 自己的许可证（AGPL-3.0）是上一层的 LICENSE。

Go 标准库                         go1.27.3     go-LICENSE、go-PATENTS
github.com/coder/websocket        v1.8.15      github.com_coder_websocket-LICENSE.txt
github.com/ebitengine/purego      v0.11.1      github.com_ebitengine_purego-LICENSE
github.com/egoist/mygo            v0.11.1      github.com_egoist_mygo-LICENSE
  其中 internal/shader、internal/shaderir 来自 Ebitengine 的 Kage 编译器
                                               github.com_egoist_mygo_internal_shader-LICENSE（Apache-2.0）
github.com/go-text/typesetting    v0.3.5       github.com_go-text_typesetting-LICENSE
golang.org/x/image                v0.46.0      golang.org_x_image-LICENSE、-PATENTS
golang.org/x/net                  v0.59.0      golang.org_x_net-LICENSE、-PATENTS（只在 Windows 版里）
golang.org/x/sys                  v0.49.0      golang.org_x_sys-LICENSE、-PATENTS（只在 Windows 版里）
golang.org/x/text                 v0.43.0      golang.org_x_text-LICENSE、-PATENTS
hls.js                            internal/player/web/hls.min.js   hls.js-LICENSE（Apache-2.0）
OpenCC 繁简字表                   internal/lyrics/TSCharacters.txt OpenCC-LICENSE（Apache-2.0）
OpenCC 简繁词表                   internal/lyrics/STPhrases.txt    OpenCC-LICENSE（Apache-2.0）
OpenCC 简繁字表                   internal/lyrics/STCharacters.txt OpenCC-LICENSE（Apache-2.0）
OpenCC 台湾异体字表               internal/lyrics/TWVariants.txt   OpenCC-LICENSE（Apache-2.0）

go.mod 里的模块有变动时，这里要跟着改。

Quote Studio typefaces (SIL Open Font License 1.1)
------------------------------------------------
These fonts are embedded and rendered locally; no OS installation or
runtime download is needed. The static release binaries below are unmodified.
The stock Inter and IBM Plex Sans Arabic fonts reused by the Clean studio
pair are covered by Inter-OFL.txt and IBMPlexSansArabic-OFL.txt respectively.

Adobe — Source Serif 4 Display Regular, 4.005R; SourceSerif4-OFL.txt
  https://github.com/adobe-fonts/source-serif/blob/4.005R/TTF/SourceSerif4Display-Regular.ttf
  SHA-256 a1788d674713c99e61d4541c85e5cfbc3145c4e746b0185c674a0b15f7313295

Noto Project Authors — Noto Naskh Arabic Regular, 2.021; NotoNaskhArabic-OFL.txt
  https://github.com/notofonts/arabic/releases/tag/NotoNaskhArabic-v2.021
  Archive entry NotoNaskhArabic/hinted/ttf/NotoNaskhArabic-Regular.ttf
  SHA-256 6f0a92031367b2f5a2078fe9d24f3433122b61a0bad57c423aad8f3c39aa2e6e

IBM — IBM Plex Mono Medium, package 1.1.0; IBMPlexMono-OFL.txt
  https://github.com/IBM/plex/releases/tag/@ibm%2Fplex-mono@1.1.0
  Package path packages/plex-mono/fonts/complete/ttf/IBMPlexMono-Medium.ttf
  SHA-256 0bede3debdea8488bbb927f8f0650d915073209734a67fe8cd5a3320b572511c

Noto Project Authors — Noto Kufi Arabic Medium, 2.109; NotoKufiArabic-OFL.txt
  https://github.com/notofonts/arabic/releases/tag/NotoKufiArabic-v2.109
  Archive entry NotoKufiArabic/hinted/ttf/NotoKufiArabic-Medium.ttf
  SHA-256 3e538f8ba3e167f3ae3ca1541b1cc7532b03baea57a5983ec8e962f8f00154cb

Carbon display typeface (SIL Open Font License 1.1)
-------------------------------------------------
The Doto Project Authors — Doto, unmodified variable TrueType; Doto-OFL.txt
  Used for Carbon display headings and numeric readouts. Latin, Latin Extended.
  Source: https://github.com/oliverlalan/Doto/tree/1c587f2eed62cb257055540ac2a15f356070414f
  Path: fonts/variable/Doto[ROND,wght].ttf (bundled as internal/app/fonts/Doto.ttf)
  SHA-256 6f4fe7d37853b91df3698daa84cde2dbe1c9695d88c986e6510134910337d426

Carbon body typeface (SIL Open Font License 1.1)
----------------------------------------------
The Geist Project Authors — Geist Sans, unmodified variable TrueType; Geist-OFL.txt
  Used for Carbon interface text. Latin/Latin Extended and Cyrillic; the app
  and platform provide fallback for Arabic, CJK and other uncovered scripts.
  Source: https://github.com/vercel/geist-font/releases/tag/v1.10.0
  Archive entry geist-font/Geist/variable/Geist[wght].ttf (bundled as internal/app/fonts/GeistSans.ttf)
  Embedded typeface version 1.900; variable wght 100–900.
  SHA-256 7f57c0a648bad24a125960ce59b4e646c9ee9ebcdaf4b36f4eeca32eb54d847a
