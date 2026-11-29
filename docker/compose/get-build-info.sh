# Gegenstueck zu get-build-info.ps1 fuer macOS/Linux.
# Setzt BUILD_NUMBER, BUILD_COMMIT und BUILD_DATE.
#
#   . docker/compose/get-build-info.sh <repo-root>

get_build_info() {
    local root="$1"
    BUILD_NUMBER="$(git -C "$root" rev-list --count HEAD)" || return 1
    BUILD_COMMIT="$(git -C "$root" rev-parse --short HEAD)" || return 1
    if [ -n "$(git -C "$root" status --porcelain --untracked-files=no)" ]; then
        BUILD_COMMIT="$BUILD_COMMIT-dirty"
    fi
    BUILD_DATE="$(date +%Y-%m-%d)"
}
