# Copyright (c) 2026 Jody Scott
# SPDX-License-Identifier: Apache-2.0
#
# Release image: the pre-built static pigeon binary on a minimal base. The binary
# is built by the fleet's image pipeline against the fleet's merged protos, or by
# this repository's gates against its own (`just binaries`: bin/pigeonhost-linux-<arch>,
# one per platform).

# The launcher every service runs under (github.com/tacplus-dev/launcher): PID 1
# that forwards signals, propagates the exit code, and kills a deadlocked child
# on gRPC health. It comes from a pinned launcher release, each binary's sha256
# from that release's checksums.txt: the build fails on any other binary. To move
# it, change the version and both checksums together.
ARG LAUNCHER_VERSION=v0.1.0
ARG LAUNCHER_SHA256_amd64=903693ab56879b5a5b54779c3e20efa3ddd5f1269fb0c2274882befb7df69e0f
ARG LAUNCHER_SHA256_arm64=f07933da11e08812afa87d814ecbd187087f20c2af7f62d0c1d356754643ec16
#
# The base is pinned by digest, never a floating tag, so a rebuild of the same commit ships the base it was
# gated and scanned on (#17); the nightly maintenance moves the digest (alpine:3.24 at 3.24.4 on 2026-11-24).
ARG BASE_IMAGE=alpine:3.24.4@sha256:f59abe656b692d901e184be3445e084786602108599d2a51d229c0f5a48c71bf

# Both launcher binaries are fetched and checked in one stage, and the final stage
# copies its platform's. scratch is no image: nothing to pull, nothing to pin.
FROM scratch AS launcher
ARG LAUNCHER_VERSION
ARG LAUNCHER_SHA256_amd64
ARG LAUNCHER_SHA256_arm64
ADD --chmod=0755 --checksum=sha256:${LAUNCHER_SHA256_amd64} \
    https://github.com/tacplus-dev/launcher/releases/download/${LAUNCHER_VERSION}/launcher-linux-amd64 /launcher-amd64
ADD --chmod=0755 --checksum=sha256:${LAUNCHER_SHA256_arm64} \
    https://github.com/tacplus-dev/launcher/releases/download/${LAUNCHER_VERSION}/launcher-linux-arm64 /launcher-arm64

FROM ${BASE_IMAGE}
ARG VERSION=0.0.0
ARG VCS_REF=local
LABEL org.opencontainers.image.title="pigeonhost" \
      org.opencontainers.image.version="${VERSION}" \
      org.opencontainers.image.revision="${VCS_REF}" \
      org.opencontainers.image.licenses="Apache-2.0" \
      org.opencontainers.image.source="https://github.com/tacplus-dev/pigeon"
# Upgrade the base's own packages first, so each release carries its Alpine line's security fixes
# without waiting for a new base image (#13: zlib CVE-2026-4738), and fail the build below the fixed OpenSSL
# 3.5.10-r0 (libssl3, libcrypto3: CVE-2026-107494, CVE-2026-124709) and busybox 1.37.0-r32 (busybox,
# ssl_client: CVE-2026-140044), which 3.24.4's base lacks (tacplus-dev/tenantecho#28; no pigeon issue). Alpine
# keeps no dated snapshot of its index, so what the upgrade installs moves with the index: the floors are what
# pin.
RUN apk upgrade --no-cache && apk add --no-cache ca-certificates && adduser -D -u 65532 app \
 && for floor in libssl3=3.5.10-r0 libcrypto3=3.5.10-r0 busybox=1.37.0-r32 ssl_client=1.37.0-r32; do \
      have="$(awk -v p="${floor%%=*}" '/^P:/ { n = substr($0, 3) } /^V:/ && n == p { print substr($0, 3) }' /lib/apk/db/installed)"; \
      [ -n "$have" ] && apk version -t "$have" "${floor#*=}" | grep -qx '[=>]' \
        || { echo "${floor%%=*} ${have:-(not installed)} is older than ${floor#*=} (tenantecho#28)" >&2; exit 1; }; \
    done
# The binary of this image's platform, as the gates built it: they run on one machine, so a
# single bin/pigeonhost would ship that machine's binary into every platform's image.
ARG TARGETARCH
COPY bin/pigeonhost-linux-${TARGETARCH} /usr/local/bin/pigeonhost
USER 65532
COPY --from=launcher /launcher-${TARGETARCH} /usr/local/bin/launcher
ENV LAUNCH_CMD="pigeonhost" HEALTH_PORT=8444
ENTRYPOINT ["launcher"]
