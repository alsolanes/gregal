#!/bin/sh
# build.sh — binaris de la CLI/backend per a totes les plataformes + checksums.
# Ús: ./build.sh [versió]   (defecte: tag git)
# Surt a dist/gregal-<os>-<arch>[.exe] i dist/SHA256SUMS, amb els mateixos noms
# que els fitxers de la release de GitHub: és el que fa servir la CI
# (.github/workflows/release.yml) i el que pots córrer en local.
set -eu
cd "$(dirname "$0")"

VER=${1:-$(git describe --tags --always --dirty 2>/dev/null || echo v0.0.0-dev)}
if command -v go >/dev/null 2>&1; then
	GO=go
else
	GO=$HOME/sdk/go/bin/go
fi

rm -rf dist
mkdir -p dist
build() {
	ext=""
	[ "$1" = "windows" ] && ext=".exe"
	# -trimpath i -buildvcs=false eviten que la ruta local o la metadata
	# accidental del checkout facin variar el binari d'una mateixa font.
	out="dist/gregal-$1-$2$ext"
	CGO_ENABLED=0 GOOS=$1 GOARCH=$2 "$GO" build -trimpath -buildvcs=false -ldflags "-X main.version=$VER" -o "$out" .
	echo "built $out ($VER)"
}

# Les sis compilacions són independents: en paral·lel el build baixa d'uns
# cinc minuts a molt menys en un runner de quatre nuclis. Cada `build` escriu
# el seu propi fitxer a dist/, així que no comparteixen res.
build linux amd64 & p1=$!
build linux arm64 & p2=$!
build windows amd64 & p3=$!
build windows arm64 & p4=$!
build darwin amd64 & p5=$!
build darwin arm64 & p6=$!
status=0
for p in "$p1" "$p2" "$p3" "$p4" "$p5" "$p6"; do
	wait "$p" || status=1
done
if [ "$status" -ne 0 ]; then
	echo "error: alguna compilació ha fallat" >&2
	exit 1
fi
(cd dist && sha256sum gregal-* > SHA256SUMS)
echo "checksums: dist/SHA256SUMS"
if [ -n "${GREGAL_SIGNING_KEY:-}" ]; then
	if ! command -v gpg >/dev/null 2>&1; then
		echo "GREGAL_SIGNING_KEY definit però gpg no és instal·lat" >&2
		exit 1
	fi
	gpg --batch --local-user "$GREGAL_SIGNING_KEY" --armor --detach-sign --output "dist/SHA256SUMS.asc" "dist/SHA256SUMS"
	echo "signatura: dist/SHA256SUMS.asc"
else
	echo "avís: defineix GREGAL_SIGNING_KEY per signar SHA256SUMS"
fi
