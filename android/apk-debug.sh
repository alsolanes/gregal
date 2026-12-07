#!/bin/sh
# apk-debug.sh — APK de debug de l'app Android, sense cap keystore.
# La variant debug la signa Gradle amb el debug.keystore que es genera sol
# a ~/.android/debug.keystore: no cal la keystore de release.
# Ús: ./apk-debug.sh [args extra de gradlew]
#   ./apk-debug.sh                          APK debug universal (tots els ABI)
#   ./apk-debug.sh -Pgregal.abi=arm64-v8a   només un ABI (més ràpid, per provar)
#   ./apk-debug.sh -Pgregal.skipBackend     sense compilar el backend Go (només remot)
# Surt a app/build/outputs/apk/debug/ amb el nom Gregal-Android-<versió>[-<abi>].apk
set -eu
cd "$(dirname "$0")"
./gradlew :app:assembleDebug "$@"
