#!/usr/bin/env bash
set -euo pipefail

REPO="sanixmon/wcc"
PREFIX="${PREFIX:-$HOME/.local}"
BINDIR="${PREFIX}/bin"
DATADIR="${XDG_DATA_HOME:-$HOME/.local/share}"
APPDIR="${DATADIR}/applications"
ICONDIR="${DATADIR}/icons/hicolor/scalable/apps"

log() { printf 'wcc-install: %s\n' "$*"; }
err() { printf 'wcc-install: error: %s\n' "$*" >&2; exit 1; }

OS="$(uname -s)"
ARCH="$(uname -m)"

if [[ "$OS" != "Linux" ]]; then
  err "wcc only supports Linux (detected: $OS)"
fi

case "$ARCH" in
  x86_64|amd64) TARGET_ARCH="amd64" ;;
  *)
    err "prebuilt binaries are currently available for x86_64/amd64 (detected: $ARCH). Build from source with 'make install'."
    ;;
esac

for cmd in curl tar sha256sum install; do
  command -v "$cmd" >/dev/null 2>&1 || err "required command not found: $cmd"
done

VERSION="${WCC_VERSION:-}"
if [[ -z "$VERSION" ]]; then
  log "fetching latest release tag from GitHub..."
  VERSION="$(curl -fsSL "https://api.github.com/repos/${REPO}/releases/latest" | sed -n 's/.*"tag_name":[[:space:]]*"\([^"]*\)".*/\1/p' | head -n1)"
  [[ -n "$VERSION" ]] || err "could not determine latest release tag"
fi
[[ "$VERSION" == v* ]] || VERSION="v${VERSION}"

ARCHIVE="wcc-${VERSION}-linux-${TARGET_ARCH}.tar.gz"
BASE_URL="https://github.com/${REPO}/releases/download/${VERSION}"

TMPDIR="$(mktemp -d)"
trap 'rm -rf "$TMPDIR"' EXIT

log "downloading ${ARCHIVE}..."
curl -fsSL -o "${TMPDIR}/${ARCHIVE}" "${BASE_URL}/${ARCHIVE}"
curl -fsSL -o "${TMPDIR}/checksums.txt" "${BASE_URL}/checksums.txt"

log "verifying sha256 checksum..."
(cd "$TMPDIR" && grep " ${ARCHIVE}\$" checksums.txt | sha256sum -c -)

log "extracting archive..."
tar -xzf "${TMPDIR}/${ARCHIVE}" -C "$TMPDIR"
STAGE="${TMPDIR}/wcc-${VERSION}-linux-${TARGET_ARCH}"
[[ -x "${STAGE}/wcc" ]] || err "missing binary in archive"

install -Dm755 "${STAGE}/wcc" "${BINDIR}/wcc"
install -Dm644 "${STAGE}/assets/wcc.desktop" "${APPDIR}/wcc.desktop"
install -Dm644 "${STAGE}/assets/wcc.svg" "${ICONDIR}/wcc.svg"

log "installed ${VERSION} to ${BINDIR}/wcc"
case ":${PATH}:" in
  *":${BINDIR}:"*) ;;
  *) log "note: add '${BINDIR}' to your PATH to run 'wcc' from anywhere" ;;
esac
