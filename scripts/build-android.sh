#!/usr/bin/env bash
# Builds the Android app as an update to the Flutter app it replaces: the
# package is the Flutter app's, com.oboo.bowel, not mygo.json's identifier
# (the desktop's), and with ANDROID_KEYSTORE set it is signed with the key
# the Flutter app's releases are signed with. Android installs an update
# only from the same package and the same key; the data, the VPN's consent,
# the always-on VPN and the Quick Settings tile then stay.
#
#   ANDROID_KEYSTORE=release.keystore ANDROID_KEY_ALIAS=… \
#   MYGO_ANDROID_KEYSTORE_PASSWORD=… MYGO_ANDROID_KEY_PASSWORD=… \
#   scripts/build-android.sh
#
# Without ANDROID_KEYSTORE the build is signed with the debug key. MyGo takes
# one identifier for every platform, so mygo.json is rewritten for the build
# and put back after it.
set -euo pipefail
cd "$(dirname "$0")/.."

cp mygo.json mygo.json.desktop
trap 'mv -f mygo.json.desktop mygo.json' EXIT
jq --arg ks "${ANDROID_KEYSTORE:-}" --arg alias "${ANDROID_KEY_ALIAS:-}" '
  .identifier = "com.oboo.bowel"
  | if $ks != "" then .android.keystore = $ks | .android.keyAlias = $alias else . end
' mygo.json.desktop >mygo.json
go tool mygo build -platform android/arm64 "$@"
