# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.2.3] — 2026-12-12

### Security

- **C1:** Peel `X-Forwarded-For` right→left through trusted CIDRs (was leftmost / client-spoofable). Closes #34.
- **C2:** Cap per-IP rate-limit map (`4096` entries, arbitrary eviction) so spoofed IPs cannot grow memory without bound. Closes #35.
- **C4:** Never accept `api_key` from the query string (`PostForm` / headers only; query → **400**). Closes #36.
- **C3:** Mutex around Job list+create single-flight (1-replica Deployment). Closes #37.
- **C5:** `ReadTimeout` / `WriteTimeout` / `IdleTimeout` on the HTTP server; `MaxBytesReader` (1 MiB) on POST bodies. Closes #38.
- **C6:** `MaskSecret` prints `[set len=N]` only (no secret bytes in the startup banner). Closes #39.
- **Go 1.27.4 → 1.27.5** in `go.mod` and the **Dockerfile** builder (`golang:1.27.5-alpine`, digest-pinned). Picks up the **2026-12-08** stdlib security fixes (**CVE-2026-97053**, **CVE-2026-97044**, **CVE-2026-97050**, **CVE-2026-97049**, **CVE-2026-97048**, **CVE-2026-97047**). README Go badge synced to **1.27.5**. Already published binaries do not pick this up until they are rebuilt.
- **`golang.org/x/net` floor `v0.65.0`:** `go.mod` replace + `make check-x-net-pin` (CI lint job).
- **Scanner gates:** `make security` and the Security workflow run pinned **gosec**, **staticcheck**, and **gitleaks** in addition to govulncheck, gocyclo, and Grype (image digest-pinned).
- **CI hardening:** Actions pinned by commit SHA; Dependabot for gomod / github-actions / docker; patch coverage gate (`tools/coverpatch`, ≥80% on changed coverable Go lines).

## [0.2.2] — 2026-11-20

### Security

- **Go 1.27.3 → 1.27.4** in `go.mod` and the **Dockerfile** builder (`golang:1.27.4-alpine`). Clears **GO-2026-6859** (`net/http`). README Go badge synced to **1.27.4**.

## [0.2.1] — 2026-11-08

### Security

- **MPTCP disabled on the trigger listener** (**CVE-2026-98432**). Go 1.24+ enables Multipath TCP on Linux listeners by default (`multipathtcp=2`), and the Linux kernel IPv4 TCP options use-after-free (CVSS 9.8) has a public remote-root exploit against hosts exposing an MPTCP listener. The listener now uses `net.ListenConfig.SetMultipathTCP(false)` — which overrides the system default *and* `GODEBUG` — `go.mod` sets `godebug multipathtcp=0` for the module, and the reference Deployment sets `GODEBUG=multipathtcp=0`. A patched kernel is still the real fix: plain IPv4 TCP can still reach the underlying race (#22)

### Changed

- Kubernetes client stack **0.33.3 → 0.37.2** (`k8s.io/api`, `apimachinery`, `client-go`); `golang.org/x/time` **v0.11.0 → v0.15.0** (same band as groot).
- `golang.org/x/net` **v0.60.0 → v0.62.0** (grype: **GO-2026-6860** / **6866**).

## [0.2.0] — 2026-10-26

### Security

- **Go 1.26.6 → 1.27.3** in `go.mod` and the **Dockerfile** builder (`golang:1.27.3-alpine`). `crypto/x509` rejects chains that include compromised eMudhra intermediates (**CVE-2026-111943** / **GO-2026-6809**). Toolchain minor move, so the product cut is a minor. golangci-lint **v2.12.2 → v2.14.0** (v2.12.2 exits on `go 1.27` modules).
- Pin `goreleaser-action` to **v2.19.0** (was `version: "~> v2"`).
- **Dependencies:** bump `golang.org/x/net` to **v0.60.0** (govulncheck: **GO-2026-6617** / **6612** / **6611** / **6610** / **6603** on `v0.56.0`).

### Changed

- After every `develop` → `main` merge, sync **`main` into `develop`** so the next release PR is not **"out-of-date with the base branch"** (documented in git-flow / CONTRIBUTING).

## [0.1.3] — 2026-08-19

### Changed

- Optional POST `message` cap reduced from 128 to **48** Unicode characters (HTML `maxlength`, API validation, archive basename slug). Collect UI label states the limit; placeholder hints filename use.

## [0.1.2] — 2026-08-19

### Added

- Optional POST `message` (max 128 characters) is passed to the collect Job as groot `--message`, so the sanitized slug appears in the archive basename. Empty omits the flag. HTML `maxlength=128`; over-length → `400` `message_too_long` (#13)
- Collect UI footer shows the binary version (`POST /v1/collect · fire-and-forget · v0.1.2`)

### Changed

- `deploy/k8s`: split the single `manifests.yaml` into `always/` (trigger) and `job-sa/` (collector SA + ClusterRole). Skip `job-sa/` when groot-selfhosted Helm already owns the Job SA (`GROOT_JOB_SA`) (#12)

### Fixed

- Release job no longer runs `apt-get update` to install `bc` (that step hung ~1h on ubuntu-latest). `make cover` uses `awk` when `bc` is absent. Release job `timeout-minutes: 30`.
- CI skips same-repo pull_request duplicates; fork PRs still run. Push to `develop` / `main` remains the CI signal.
- Bump Go to **1.26.6** so `govulncheck` is clean (stdlib GO-2026-6218 / 6091 / 6090 / 6089 / 5972 / 5026 on 1.26.5). CI now runs `govulncheck` on push so this fails **before** a release tag.

## [0.1.1] — 2026-08-12

### Changed

- `deploy/k8s`: anonymize optional image-pull-secret sample (`YOUR_PULL_SECRET` / `YOUR_REGISTRY_HOST`; no lab-specific secret name)
- Drop “MVP” from operator deploy docs and live SPEC
- Docs: post-collect upload is **groot** (`s3` / `gcs` / `sftp`); HTTP(S)/WebDAV planned upstream — not S3-only
- Drop leftover “when GHCR publishes / after first release” wording
- Collect Job: `readOnlyRootFilesystem`, numeric nonroot `65532`, emptyDir `/tmp`; `/out` stays emptyDir or `GROOT_OUT_PVC`

## [0.1.0] — 2026-08-12

### Added

- Behavior contract: `docs/SPECIFICATIONS.md` (approved 2026-08-12)
- Packaging scaffold aligned with groot: Dockerfile, Dockerfile.release, Makefile/GNUmakefile, `.goreleaser.yaml`, `.golangci.yml`, `.dockerignore`
- Make security targets: `govulncheck`, `gocyclo`, `grype`, `security`, `docker-scan`; **`COVER_MIN=80`** gate in `make cover` / `release-check` (#10)
- GitHub Actions CI workflow (lint + test)
- GitHub Actions Release workflow: tag `v*` → GoReleaser (binaries, GHCR, cosign, SBOM) (#3, #9)
- `deploy/k8s` flat manifests (ClusterIP, dual SA, collector ClusterRole) (#4)
- CONTRIBUTING.md, SECURITY.md, `.cursor` rules (English, git-flow, triad, no-delete) (#5)
- BSD packaging: FreeBSD/OpenBSD port skeletons, `contrib/man/man1/groot-trigger.1`, `make dist-freebsd` / `dist-openbsd` / `port-*-sync` / `man-sync`; GoReleaser builds freebsd+openbsd (#5b)
- MVP application (SPEC): `GET/POST /v1/collect`, API key auth, rate limits, trusted proxies, slog access logs, client-go Job create + single-flight 409, vanilla HTML UI (#6, #7)
- Family-style README (K8s-first) + hero asset

### Changed

- `deploy/k8s`: distroless numeric `runAsUser`/`runAsGroup` `65532`; optional commented `imagePullSecrets` / `GROOT_ENVFROM_SECRET` / upload skeleton; GHCR image pin (#4)
- CI / Make: pin **golangci-lint v2.12.2** (Go 1.26.5 support; v2.5.0 binaries fail on CI)
- Make `grype`: drop in-recipe `check-docker` so the container fallback works on GitHub Actions (align with groot)

### Notes

- Helm chart for trigger (#8) deferred: ship flat `deploy/k8s` first; add a thin chart later only if operators ask or overlays become painful. Scheduled collect packaging stays in **groot-selfhosted**.
