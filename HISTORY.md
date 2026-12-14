# History: pigeon

Append-only: add entries at the end, never edit or remove one (CI enforces it). One line each:
`- <YYYY-MM-DD> <who: looper|agent|jody> <kind: issue|decision|release|deploy> <one line> (<links>)`

- 2026-10-30 looper issue Gates fail on main: stratum (via coop) needs tacplus 2.5; move the floor from 2.4 to 2.5 (#5, 164e73e)
- 2026-10-30 looper issue Vulnerable golang.org/x/net v0.61.0 (GO-2026-6866, GO-2026-6860): bump to v0.62.0 (#6, 21ba35f)
- 2026-11-03 looper issue Host.OnMessage drops the inbound trace_id on the results and failures it publishes (#7, c593490)
- 2026-11-06 looper issue Declare the tacplus floor: 2.4 (#1)
- 2026-11-08 looper issue tacplus floor 2.5 is behind the latest released line (2.6): move the floor to 2.6 and commit tacplus.lock (#8, 7ddb081)
- 2026-11-08 looper issue Pin the build: floor 2.6 and a committed tacplus.lock, so the build pipeline and its security checks run on this repository (#9, 7604a0d)
- 2026-11-14 looper release v0.1.3 (https://github.com/tacplus-dev/pigeon/releases/tag/v0.1.3)
- 2026-11-14 looper issue STATE.md's Blocked on names a closed issue (tacplus-dev/looper#12): rewrite it to name what blocks #2 now (tacplus-dev/looper#115) (#11, 93f3f92)
- 2026-11-15 looper issue Release: tag vMAJOR.MINOR.PATCH (start at v0.1.0) and publish its image (#2, 59b9f0e)
- 2026-11-15 looper release v0.1.4 (https://github.com/tacplus-dev/pigeon/releases/tag/v0.1.4)
- 2026-11-15 looper issue Pinned build image build:2.6.1 ships go1.27.3, vulnerable to GO-2026-6859 (net/http): pin tacplus 2.6.8 (go1.27.4) (#10, 2fb48ce)
- 2026-11-17 looper issue New LOW finding in the nightly security report: trivy DS-0026 (no HEALTHCHECK in Dockerfile) (#14)
- 2026-11-17 looper issue Release image keeps the base's vulnerable zlib 1.3.2-r1 (CVE-2026-4738): the Dockerfile never runs apk upgrade (#13)
- 2026-11-17 looper release v0.1.6 (https://github.com/tacplus-dev/pigeon/releases/tag/v0.1.6)
- 2026-11-17 looper issue Release image's launcher is built with go1.27.3 (GO-2026-6859): LAUNCHER_COMMIT c54ae30 predates launcher's go1.27.4 toolchain; move it to launcher v0.1.0 (#12)
- 2026-11-20 looper release v0.1.7 (https://github.com/tacplus-dev/pigeon/releases/tag/v0.1.7)
- 2026-11-20 looper issue Release image v0.1.6 ships openssl 3.5.9-r0 (CVE-2026-107496, -88822, -88823, -95691, -95692): Alpine 3.24 has 3.5.9-r1; cut v0.1.7 to rebuild (#15)
- 2026-11-23 looper release v0.1.8 (https://github.com/tacplus-dev/pigeon/releases/tag/v0.1.8)
- 2026-11-23 looper issue Pinned images behind their lines: relock (tacplus.lock: tacplus 2.6.13 → 2.6.14, and 1 more) (#16)
- 2026-11-24 looper issue Release image base pinned by digest, not the floating tag (#17)
- 2026-11-28 looper issue Pinned images behind their lines: relock (tacplus.lock: tacplus 2.6.14 → 2.6.16, and 1 more) (#19)
- 2026-11-29 looper release v0.1.11 (https://github.com/tacplus-dev/pigeon/releases/tag/v0.1.11)
- 2026-11-29 looper issue Pinned images behind their lines: relock (tacplus.lock: tacplus 2.6.16 → 2.6.17, and 1 more) (#20)
- 2026-12-01 looper release v0.1.9 (https://github.com/tacplus-dev/pigeon/releases/tag/v0.1.9)
- 2026-12-01 looper release v0.1.10 (https://github.com/tacplus-dev/pigeon/releases/tag/v0.1.10)
- 2026-12-07 agent issue The release image's apk upgrade fails the build below libssl3, libcrypto3 3.5.10-r0 and busybox 1.37.0-r32 (alpine 3.24.4's CVE-2026-107494, CVE-2026-124709, CVE-2026-140044) (tacplus-dev/tenantecho#28; no issue in this repository)
- 2026-12-08 looper release pipeline would refuse the image at publish (main 3cef4e9: bin/pigeonhost, launcher-linux-*): gates build bin/pigeonhost-linux-{amd64,arm64}, the Dockerfile COPYs its platform's and fetches the launcher v0.1.0 by checksum
- 2026-12-08 looper issue tacplus pinned to main at 5e7e5901 (its main release) instead of the tag 2.8.0, with the main-built build image 20261207-5728ae2: the release cycle pins a tacplus main build (rule 5), and the fleet refuses a release built with another tacplus than main's (fleet-seatrials ci/releases.sh, D4) (tacplus-dev/tacplus#1169)
- 2026-12-08 project looper Dockerfile: the launcher probes HEALTH_PORT=8444, the chassis's plaintext health_probe_port, not the TLS port 8443: pointed at 8443 without HEALTH_CA the launcher (v0.1.0) fails every probe and kills the child after 5 minutes, which restarted every pod of this image every 5-7 minutes in fleet-seatrials (tacplus-dev/tacplus#1169, the deploys of 2026-12-08); the release test pins the line
- 2026-12-08 project looper A task publishes its result only after the pigeon's Ready has been published: `ready` means published, a task waits (bounded by its context) for a Ready publish in flight, and a Ready whose publish failed is said again by the next caller; locking unchanged (mu never held across Publish); 4 tests, red on main (#26)
- 2026-12-08 project looper tacplus.lock: tacplus main commit 5e7e5901 → 591a2681 (the chassis: Go pool drops its active endpoint when none is routable, Rust static pool keeps redialing endpoints down at startup, Rust/Java keep the refresh token across renewals: tacplus#1246, #1248, #1249); build image unchanged
- 2026-12-10 project looper: pin tacplus main 4437592c (tacplus#1256: the explicit tenant settings-write grant; stratum's contract now declares its SliceWriter, which an older tacplus cannot read); build image unchanged.
- 2026-12-10 project looper: golang.org/x/net v0.62.0 → v0.64.0 (GO-2026-7051, GO-2026-7052, tacplus#1169); tidy moved golang.org/x/text v0.44.0, golang.org/x/sys v0.50.0 with it; the go1.27.5 standard library (GO-2026-7037/7038/7039/7049/7051/7052) comes with the tacplus build image published after its go1.27.5 floor, pinned in a following commit
- 2026-12-10 project looper: go.mod selects toolchain go1.27.5 (GO-2026-7037/7038/7039/7049/7051/7052, tacplus#1169): the build image (build:20261207-5728ae2, go1.27.4) runs with GOTOOLCHAIN=auto, so its go switches to go1.27.5 for this module, and the binary and `govulncheck ./...` show go1.27.5; a GOTOOLCHAIN=local build ignores the line rather than failing. Redundant, and harmless, once the build image pin carries go1.27.5
- 2026-12-11 project looper: tacplus pin → main d235a070 (#1261 no network write on fleet config roots, #1260 flock purge) and build image 20261211-b087e16 (go1.27.5, x/net 0.64.0; tacplus#1169)
- 2026-12-11 project looper: launcher v0.1.0 → v0.1.1 (launcher 50b47a5: go1.27.5, x/net 0.64.0; v0.1.0 carried go1.27.4's GO-2026-7037/7038/7039/7049/7051/7052; tacplus#1169)
- 2026-12-11 project looper: tacplus pin → main 6c553eec, tacplus's release commit (same compiler as d235a070; D4 matches records by exact commit; tacplus#1169)
- 2026-12-11 project looper: tacplus pin → main 7fcf10b4, the rustls 0.23.49 builder fix (D4 matches records by exact commit; tacplus#1169)
- 2026-12-12 project looper: tacplus pin → main b02000fe, the post-acceptance batch (kernel#35 tid, #1259, #132 trace publisher import, #1038; tacplus#1169)
- 2026-12-13 project looper: tacplus pin → main 987bf3cd (#1038: the fleet build table from registry declarations; the fleet release check wants records built with tacplus's release record)
- 2026-12-14 project looper: tacplus pin → main 8a65bbc1 (#1169: the Go pool keeps its active endpoint through a health blip; the fleet release check wants records built with tacplus's release record)
