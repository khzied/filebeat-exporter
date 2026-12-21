# Changelog

Each release needs a section here: its text opens the GitHub release notes, and
a release without one fails before anything is published. Versions follow
[semantic versioning](https://semver.org).

## [Unreleased]

### Changed

- The Docker Hub workflow reads its token from the `dockerhub` environment,
  which only `main` can use.

### Added

- A security policy, `SECURITY.md`, with private vulnerability reporting.

## [1.0.3] - 2026-12-21

### Added

- Dependabot updates for the Go modules, the GitHub Actions and the base images.
- A handover file for AI tools and new maintainers: `project-context.yaml`.

### Changed

- The base images are pinned by digest, so two builds of the same commit are
  identical.
- Releases are started from the Release workflow, which creates the version
  tag itself. Tags are no longer pushed by hand.
- The GitHub releases of 1.0.0 to 1.0.2 were removed with the repository's
  history cleanup; their images are unchanged on ghcr.io and Docker Hub.

## [1.0.2] - 2026-12-20

### Added

- MIT licence. The image carries it in `/licenses`, with those of Go and every
  library built into the binary.
- GitHub releases with the changelog, contributors, image details and SBOM files.
- Manual publishing of a released image to Docker Hub.

## [1.0.1] - 2026-12-20

### Added

- The image carries an SBOM (SPDX) and full build provenance for each platform.

## [1.0.0] - 2026-12-20

First release: a Filebeat-only replacement for the archived
[trustpilot/beat-exporter](https://github.com/trustpilot/beat-exporter).

### Added

- The same metric names, types, labels, flags and port as beat-exporter.
- Metrics for queue fill, queue capacity, HTTP 429 refusals and dead letters.
- Support for Filebeat 8.0 to 8.19 and 9.0 to 9.6.
- A non-root image for amd64 and arm64.
- Alert rules and monitoring advice in [MONITORING.md](https://github.com/khzied/filebeat-exporter/blob/main/MONITORING.md).

### Changed from beat-exporter

- `filebeat_up 0` is served while Filebeat is down, including at startup.
- Values that a Filebeat version does not report are left out, not exported as 0.
- `filebeat_auditd_*` metrics and Windows service support are gone.
