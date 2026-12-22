#!/bin/bash
# Non-mutating native packaging gate. This does not install, launch, sign,
# notarize, change Gatekeeper settings, or access any account.
set -euo pipefail

fail(){ printf 'FAIL: %s\n' "$*" >&2; exit 1; }
[[ "$(uname -s)" == Darwin ]] || fail "run on an actual Mac"
[[ $# == 2 ]] || fail "usage: $0 '/path/to/SpotVerse.app' 'expected release version'"
bundle="$1"
version="${2#v}"
[[ "$bundle" == *.app && -d "$bundle" ]] || fail "not an app bundle"
plist="$bundle/Contents/Info.plist"
[[ -f "$plist" ]] || fail "missing Info.plist"
read_plist(){ /usr/libexec/PlistBuddy -c "Print :$1" "$plist"; }

# The bundle minimum and both actual Mach-O deployment targets must agree.
# Do not lower the Go linker's deployment target to fit older plist defaults.
normalize_macos_version(){
  /usr/bin/awk -v v="$1" 'BEGIN {
    n=split(v,a,/[.]/)
    if (n<2 || n>3) exit 1
    for (i=1;i<=n;i++) if (a[i] !~ /^[0-9]+$/) exit 1
    if (n==2) a[3]=0
    if (a[1]+0>65535 || a[2]+0>255 || a[3]+0>255) exit 1
    printf "%d.%d.%d\n",a[1],a[2],a[3]
  }'
}

macho_build_minimum(){
  /usr/bin/awk '
    $1=="Load" && $2=="command" { build=0 }
    $1=="cmd" {
      build=($2=="LC_BUILD_VERSION")
      if (build) count++
    }
    build && $1=="platform" { platforms++; platform=tolower($2) }
    build && $1=="minos" { minimums++; minimum=$2 }
    END {
      if (count!=1 || platforms!=1 || minimums!=1 ||
          (platform!="macos" && platform!="1")) exit 1
      print minimum
    }'
}

slice_matches_plist(){
  local plist_minimum slice_minimum
  plist_minimum="$(normalize_macos_version "$1")" || return 1
  slice_minimum="$(normalize_macos_version "$2")" || return 1
  # The current Go toolchain's macOS floor is 13, even if a stale
  # plist and incorrectly lowered Mach-O happen to agree at 12.
  [ "${plist_minimum%%.*}" -ge 13 ] && [ "$plist_minimum" = "$slice_minimum" ]
}


id="$(read_plist CFBundleIdentifier)"
[[ "$id" == dev.margbug.vinyl.spotverse ]] || fail "not the intended release identity: $id"
short="$(read_plist CFBundleShortVersionString)"
[[ "$short" == "$version" ]] || fail "bundle version $short != expected version $version"
build="$(read_plist CFBundleVersion)" || fail "missing CFBundleVersion"
[[ "$build" == "$version" ]] || fail "bundle build version $build != expected version $version"
plist_minimum="$(read_plist LSMinimumSystemVersion)" || fail "missing LSMinimumSystemVersion"
plist_minimum="$(normalize_macos_version "$plist_minimum")" || fail "invalid LSMinimumSystemVersion"
[[ "${plist_minimum%%.*}" -ge 13 ]] || fail "current toolchain requires macOS 13 or later"
binary="$(read_plist CFBundleExecutable)"
[[ "$binary" != */* && -n "$binary" && "$binary" != . && "$binary" != .. ]] || fail "invalid bundle executable"
executable="$bundle/Contents/MacOS/$binary"
[[ -f "$executable" && -x "$executable" ]] || fail "bundle executable missing or missing execute permission"
architectures="$(/usr/bin/lipo -archs "$executable")"
[[ " $architectures " == *" arm64 "* && " $architectures " == *" x86_64 "* ]] || fail "universal build slices missing: $architectures"
[[ -x /usr/bin/otool ]] || fail "otool unavailable; Apple's native build tools are required for this check"
for arch in arm64 x86_64; do
  slice_minimum="$(/usr/bin/otool -arch "$arch" -l "$executable" | macho_build_minimum)" ||
    fail "$arch missing or ambiguous macOS LC_BUILD_VERSION minimum"
  slice_minimum="$(normalize_macos_version "$slice_minimum")" || fail "$arch malformed deployment target"
  slice_matches_plist "$plist_minimum" "$slice_minimum" ||
    fail "$arch deployment target $slice_minimum differs from plist minimum $plist_minimum"
done
localizations="$(read_plist CFBundleLocalizations)"
printf '%s\n' "$localizations" | /usr/bin/grep -Eq '^[[:space:]]*ar[[:space:]]*$' || fail "Arabic localization not declared"
/usr/bin/codesign --verify --deep --strict --verbose=2 "$bundle" || fail "code signature invalid"
signature="$(/usr/bin/codesign -dv --verbose=4 "$bundle" 2>&1)"
printf '%s\n' "$signature" | /usr/bin/grep -q '^Authority=Developer ID Application:' || fail "not a Developer ID distribution signature"
/usr/sbin/spctl --assess --type execute --verbose=4 "$bundle" || fail "Gatekeeper did not accept the application"
/usr/bin/xcrun stapler validate "$bundle" || fail "no valid stapled notarization ticket"
printf 'PASS: signed/notarized universal %s (%s), minimum macOS %s on both slices, Arabic declaration present.\n' "$version" "$architectures" "$plist_minimum"
printf 'NOT TESTED: app launch, Spotify sign-in/playback, runtime translation, native user interface, or frame pacing.\n'
