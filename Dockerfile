# Copyright (c) 2026 Jody Scott
# SPDX-License-Identifier: Apache-2.0
#
# Release image: the pre-built static pigeon binary on a minimal base. The binary
# is built by the fleet's image pipeline against the fleet's merged protos.
#
# The base is pinned by digest, never a floating tag, so a rebuild of the same commit ships the base it was
# gated and scanned on (#17); the nightly maintenance moves the digest (alpine:3.24 at 3.24.4 on 2026-11-24).
ARG BASE_IMAGE=alpine:3.24.4@sha256:f59abe656b692d901e184be3445e084786602108599d2a51d229c0f5a48c71bf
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
COPY bin/pigeonhost /usr/local/bin/pigeonhost
USER 65532
# Every service runs under the launcher (github.com/tacplus-dev/launcher): PID 1
# that forwards signals, propagates the exit code, and kills a deadlocked child
# on gRPC health. The fleet's image pipeline puts the binary beside the Dockerfile.
ARG TARGETARCH
COPY launcher-linux-${TARGETARCH} /usr/local/bin/launcher
ENV LAUNCH_CMD="pigeonhost" HEALTH_PORT=8443
ENTRYPOINT ["launcher"]
