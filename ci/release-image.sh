#!/usr/bin/env bash
# Assembles the release image (.github/workflows/release.yml) from the source tree's Dockerfile, once per
# platform, and publishes them as one multi-architecture image.
#
# Usage:  ci/release-image.sh SRC OUT VERSION REVISION [TAG...]
#
# The Dockerfile takes pigeonhost's binary from beside it, as the gates build it, and fetches the launcher by
# checksum itself: for each platform in PLATFORMS (default "arm64") this stages a build context with
# SRC/Dockerfile and OUT/pigeonhost-linux-<arch> (ci/release-build.sh) as bin/pigeonhost-linux-<arch>, and builds
# it labelled with VERSION and REVISION. A tag up to v0.1.11 has the older Dockerfile, which COPYs bin/pigeonhost
# and launcher-linux-<arch>: for it, the binary is staged as bin/pigeonhost too, and OUT/launcher-linux-<arch>. With TAGs, each platform is pushed by digest and $IMAGE:<TAG> (each TAG) is pointed at all of
# them. Without, nothing is pushed: the dry run.
set -euo pipefail

src="$1"
out="$2"
version="$3"
revision="$4"
shift 4
image="${IMAGE:-ghcr.io/tacplus-dev/pigeon}"

digests=()
for arch in ${PLATFORMS:-arm64}; do
  case "$arch" in
    amd64|arm64) ;;
    *) echo "release-image.sh: unsupported platform $arch (amd64, arm64)" >&2; exit 1 ;;
  esac
  ctx="$out/image/$arch"
  rm -rf "$ctx"
  mkdir -p "$ctx/bin"
  cp "$src/Dockerfile" "$ctx/"
  cp "$out/pigeonhost-linux-$arch" "$ctx/bin/"
  if grep -q '^COPY launcher-linux-' "$src/Dockerfile"; then
    cp "$out/pigeonhost-linux-$arch" "$ctx/bin/pigeonhost"
    cp "$out/launcher-linux-$arch" "$ctx/"
  fi

  output="type=cacheonly"
  (($#)) && output="type=image,name=$image,push-by-digest=true,name-canonical=true,push=true"
  docker buildx build --platform "linux/$arch" \
    --build-arg "VERSION=$version" --build-arg "VCS_REF=$revision" \
    --output "$output" --metadata-file "$ctx.json" "$ctx"
  if (($#)); then
    digest="$(jq -r '."containerimage.digest"' "$ctx.json")"
    echo "linux/$arch: $image@$digest"
    digests+=("$image@$digest")
  fi
done

(($#)) || exit 0
refs=()
for tag in "$@"; do refs+=(-t "$image:$tag"); done
docker buildx imagetools create "${refs[@]}" "${digests[@]}"
