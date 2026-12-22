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

id="$(read_plist CFBundleIdentifier)"
[[ "$id" == dev.margbug.vinyl.spotverse ]] || fail "not the intended release identity: $id"
short="$(read_plist CFBundleShortVersionString)"
[[ "$short" == "$version" ]] || fail "bundle version $short != expected version $version"
binary="$(read_plist CFBundleExecutable)"
[[ "$binary" != */* && -n "$binary" && "$binary" != . && "$binary" != .. ]] || fail "invalid bundle executable"
executable="$bundle/Contents/MacOS/$binary"
[[ -f "$executable" && -x "$executable" ]] || fail "bundle executable missing or missing execute permission"
architectures="$(/usr/bin/lipo -archs "$executable")"
[[ " $architectures " == *" arm64 "* && " $architectures " == *" x86_64 "* ]] || fail "universal build slices missing: $architectures"
localizations="$(read_plist CFBundleLocalizations)"
printf '%s\n' "$localizations" | /usr/bin/grep -Eq '^[[:space:]]*ar[[:space:]]*$' || fail "Arabic localization not declared"
/usr/bin/codesign --verify --deep --strict --verbose=2 "$bundle" || fail "code signature invalid"
signature="$(/usr/bin/codesign -dv --verbose=4 "$bundle" 2>&1)"
printf '%s\n' "$signature" | /usr/bin/grep -q '^Authority=Developer ID Application:' || fail "not a Developer ID distribution signature"
/usr/sbin/spctl --assess --type execute --verbose=4 "$bundle" || fail "Gatekeeper did not accept the application"
/usr/bin/xcrun stapler validate "$bundle" || fail "no valid stapled notarization ticket"
printf 'PASS: signed/notarized universal %s (%s), Arabic declaration present.\n' "$version" "$architectures"
printf 'NOT TESTED: app launch, Spotify sign-in/playback, runtime translation, native user interface, or frame pacing.\n'
