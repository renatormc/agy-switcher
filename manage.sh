#!/bin/sh
# Development helper for agy-switch.
#   ./manage.sh run [ARGS...]   run from source (go run)
#   ./manage.sh build           build ./agy-switch
#   ./manage.sh install         build and install to $INSTALL_DIR
#   ./manage.sh uninstall       remove the installed binary
#   ./manage.sh test            run the tests
# Environment: INSTALL_DIR (default ~/.local/bin).
set -eu

cd "$(dirname "$0")"

PKG="./cmd/agy-switch"
INSTALL_DIR="${INSTALL_DIR:-$HOME/.local/bin}"

version() {
  v="$(git describe --tags --always --dirty 2>/dev/null || true)"
  echo "${v:-dev}"
}

build() {
  # $1: output path
  go build -ldflags "-s -w -X main.version=$(version)" -o "$1" "$PKG"
}

usage() {
  sed -n '2,8p' "$0" | sed 's/^# \{0,1\}//'
}

cmd="${1:-}"
[ $# -gt 0 ] && shift

case "$cmd" in
  run)
    go run -ldflags "-X main.version=$(version)" "$PKG" "$@"
    ;;
  build)
    build ./agy-switch
    echo "Built ./agy-switch ($(./agy-switch --version))"
    ;;
  install)
    mkdir -p "$INSTALL_DIR"
    tmp="$(mktemp "${INSTALL_DIR}/.agy-switch.XXXXXX")"
    trap 'rm -f "$tmp"' EXIT
    build "$tmp"
    chmod 755 "$tmp"
    mv -f "$tmp" "${INSTALL_DIR}/agy-switch"
    trap - EXIT
    echo "Installed $("${INSTALL_DIR}/agy-switch" --version) to ${INSTALL_DIR}/agy-switch"
    case ":${PATH}:" in
      *":${INSTALL_DIR}:"*) ;;
      *) echo "Note: ${INSTALL_DIR} is not on your PATH." ;;
    esac
    ;;
  uninstall)
    rm -f "${INSTALL_DIR}/agy-switch"
    echo "Removed ${INSTALL_DIR}/agy-switch"
    ;;
  test)
    go test ./... "$@"
    ;;
  -h | --help | help | "")
    usage
    ;;
  *)
    echo "manage.sh: unknown command '$cmd'" >&2
    usage >&2
    exit 1
    ;;
esac
