# State: pigeon

Overwritten to stay current (loopers and agents). Last updated: 2026-12-08 by a looper child (Ready before any result, #26).

- **Version / line:** v0.1.11 (the 0.1 line, tagged at 2dbf75d; #20), its image `ghcr.io/tacplus-dev/pigeon:0.1.11`,
  which the line tag `:0.1` names once its release run publishes it (linux/arm64; #2); tacplus floor 2.8 (#22; 2.7 was #18's, 2.6 #8's;
  coop and opa declare 2.7, eventbus and stratum 2.6, which a 2.8 floor allows), the build pinned by `tacplus.lock` to
  tacplus 2.8.0 and its `build:2.8.0` image by digest (#22; 2.7.2 was #18's, 2.6.17 #20's, 2.6.16 #19's, 2.6.14 #16's,
  2.6.13 #10's, Go 1.27.4, fixing GO-2026-6859)
- **Works:** the generic pigeon host `pigeonhost` with the built-in kind `echo.ping`; every message a task causes (its
  Ready, result or failure) carries the task's `trace_id` (#7). A task's result is published only after the pigeon's Ready has been: a task waits (bounded by its context) for a Ready in flight, and a Ready whose publish failed is said again (#26). In the pinned image (tacplus 2.8.0), `just gates` (`tacplus build` leaving every tracked file as it was, `go mod tidy` with no diff, gofmt,
  `go build`, `go vet`, `go test ./...`; the justfile is #9's) passes; govulncheck v1.9.0 finds no vulnerabilities in the
  `pigeonhost` it builds (#8, #10).
  A pushed `vX.Y.Z` tag runs `.github/workflows/release.yml` (#2; README, Releases): the gates on the tag in its
  pinned build image, then the image `X.Y.Z` (the line tag `X.Y` only for the line's highest release) and the GitHub
  release with the binaries; its scripts are `ci/` (`go test ./ci/`). The package is public: pulls need no credential.
  The image runs `apk upgrade --no-cache` before its `apk add`, so each release carries its Alpine line's
  security fixes (zlib 1.4-r0 for CVE-2026-4738, which v0.1.4's image lacks; #13, shipped in v0.1.5).
  The image's launcher is built from launcher v0.1.0 (`LAUNCHER_COMMIT` 0e139ca, go1.27.4, fixing GO-2026-6859, which
  the launcher of v0.1.5 and earlier images has; its health probe verifies the child's certificate; #12, shipped in
  v0.1.6). v0.1.7 is v0.1.6's tree rebuilt for openssl 3.5.9-r1 (libssl3, libcrypto3: CVE-2026-107496, -88822,
  -88823, -95691, -95692, which v0.1.6's image has; #15): trivy 0.76.1 finds no vulnerability in its image.
  v0.1.8 is v0.1.7's tree built and gated on the tacplus 2.6.14 pin (#16); v0.1.10 on the 2.6.16 pin (#19), v0.1.11
  on the 2.6.17 pin (#20).
  Since v0.1.9 (#17) the image's base is pinned by digest, `alpine:3.24.4@sha256:f59abe65…`
  (`BASE_IMAGE`; `TestDockerfileBasesPinnedByDigest` fails on any `FROM` without one), so a rebuild ships the base it
  was gated on; the nightly maintenance moves the digest (tacplus-dev/looper#234).
- **Released / deployed:** v0.1.1 to v0.1.3 are published (image and GitHub release, linux/arm64); v0.1.4 (#10, the
  tacplus 2.6.13 pin) and v0.1.5 (#13) are published; v0.1.6 (#12, launcher v0.1.0) is published; v0.1.7
  (#15, openssl 3.5.9-r1) is published; v0.1.8 (#16, the tacplus 2.6.14 pin) is published; v0.1.9 (#17, the base
  pinned by digest) is published; v0.1.10 (#19, the tacplus 2.6.16 pin) is published as Latest and `:0.1`; v0.1.11
  (#20, the tacplus 2.6.17 pin) is tagged, its release run publishing it. v0.1.0 is tagged with no image: its tree predates
  `tacplus.lock`, and the floor's `build:2.5` image has no `tacplus` on the PATH of the non-root user the workflow
  builds as, so v0.1.1 is the first image, as #2 allows. Not deployed.
- **Release image base (tacplus-dev/tenantecho#28; no pigeon issue):** `alpine:3.24@sha256:f59abe65…` (3.24.4, still the
  tag's newest) ships OpenSSL 3.5.9-r0 (libssl3, libcrypto3: CVE-2026-107494, CVE-2026-124709) and busybox 1.37.0-r31
  (busybox, busybox-binsh, ssl_client: CVE-2026-140044). The upgrade (#13) took whatever the index held; now the image's
  stage runs `apk upgrade --no-cache`, then fails the build below libssl3 and libcrypto3 3.5.10-r0 and busybox and
  ssl_client 1.37.0-r32 (`apk version -t` against `/lib/apk/db/installed`); Alpine keeps no dated snapshot of its index,
  so the floors are what pin. `TestDockerfileFloors` (`ci/release_test.go`) checks that the last stage's upgrade holds
  the floors and that `bash -n` parses its script. Unreleased: no image is built with it yet (move the digest once
  `alpine:3.24` carries the fixes). `security-exceptions.yaml` accepts the base digest's CVE-2026-107494,
  CVE-2026-124709 and CVE-2026-140044 (busybox, busybox-binsh, ssl_client), until 2026-12-31: the release scan reads
  them once it scans an ARG-named base (tacplus-dev/looper#398). ssl_client is floored too and busybox-binsh depends on
  exactly its busybox's version, so the floors hold every package those findings name, and that scan passes.
- **Release image's build (unreleased):** the Dockerfile COPYs `bin/pigeonhost-linux-${TARGETARCH}`, which `just gates`
  builds for amd64 and arm64 (`just binaries`, ci/release-build.sh's flags), so the looper's release pipeline
  (looper-build's publish, linux/amd64,linux/arm64, from the gates' `context/`) ships each platform its own binary; main
  3cef4e9's Dockerfile (`bin/pigeonhost`, which the gates never built, and `launcher-linux-${TARGETARCH}`, which nothing
  in the repository builds) would be refused there. The launcher comes from a `FROM scratch AS launcher` stage that ADDs
  tacplus-dev/launcher v0.1.0's two binaries by URL and `--checksum` (opa's shape), so `TestDockerfileBasesPinnedByDigest`
  passes exactly `scratch` (`TestUnpinnedBases`). `ci/release-image.sh` stages release.yml's from-source launcher
  (`LAUNCHER_COMMIT`) only for a tag whose Dockerfile still COPYs it (v0.1.11 and before).
  `TestDockerfileBinaryPerPlatform` and `TestGatesBuildEveryPlatform` check the COPYs and that the gates build both. No
  image of this Dockerfile has been built yet.
- **Known gaps:** the image is linux/arm64 only, as the fleets run (`PLATFORMS` in release.yml turns amd64 on;
  PROPOSALS.md). The looper's `tacplus` wrapper runs the pinned release, in its line's `build:2.8` image; the Go gates
  run in the lock's `build_image`. Building main in tacplus-dev/build from the pin is #9.
- **Blocked on:** nothing.
