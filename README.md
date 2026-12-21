# filebeat-exporter

Prometheus exporter for Filebeat. It is a Filebeat-only replacement for the
archived [trustpilot/beat-exporter](https://github.com/trustpilot/beat-exporter):
same metric names, types, labels, flags and port (9479), plus four metrics of its own.

Compatible with [Filebeat 8.0 to 8.19 and 9.0 to 9.6](#compatible-filebeat-versions).

## Use

Enable Filebeat's HTTP endpoint in `filebeat.yml`:

```yaml
http:
  enabled: true
  host: localhost
  port: 5066
```

The endpoint has no authentication. Keep it on localhost and run the exporter
next to Filebeat (same host, or a sidecar in the same pod).

```
make docker VERSION=1.0.0
docker run --rm --network host filebeat-exporter:1.0.0 -beat.uri http://localhost:5066
curl localhost:9479/metrics
```

| Flag | Default | |
|---|---|---|
| `-beat.uri` | `http://localhost:5066` | `http://`, `https://` or `unix:///path/to.sock` |
| `-beat.timeout` | `10s` | For a whole scrape. Keep it below Prometheus' `scrape_timeout`, or a hung Filebeat shows as a failed scrape instead of `filebeat_up 0` |
| `-beat.system` | `false` | Adds host CPU count and load |
| `-web.listen-address` | `:9479` | |
| `-web.telemetry-path` | `/metrics` | |
| `-tls.certfile`, `-tls.keyfile` | | Serve https; set both |
| `-version` | | |

For a liveness probe use `/`, which does not query Filebeat.

## Compatible Filebeat versions

The latest patch of every minor release was tested in a container: start,
delivery of 200 events, stop, restart.

| Filebeat | Tested | Limits |
|---|---|---|
| 8.0 – 8.8 | 8.0.1, 8.1.3, 8.2.3, 8.3.3, 8.4.3, 8.5.3, 8.6.2, 8.7.1, 8.8.2 | No queue fill or dead letter metric. Harvester metrics stay at 0 with `filestream` inputs; they work with `log` inputs |
| 8.9 – 8.14 | 8.9.2, 8.10.4, 8.11.4, 8.12.2, 8.13.4, 8.14.3 | No queue fill or dead letter metric |
| 8.15 – 8.17 | 8.15.5, 8.16.6, 8.17.10 | None |
| 8.18 | 8.18.8 | No `filebeat_filebeat_events` |
| 8.19 | 8.19.13, 8.19.26 | None |
| 9.0 | 9.0.8 | No `filebeat_filebeat_events` |
| 9.1 – 9.6 | 9.1.10, 9.2.8, 9.3.8, 9.4.10, 9.5.8, 9.6.0 | None |

The limits come from Filebeat, which does not report these values. Delivered,
lost and retained events are available on every version above.

Filebeat 7.17 is not covered by these tests: only stats captured from 7.17.29
are checked, in the unit tests.

## Metrics

| Metric | Labels |
|---|---|
| `filebeat_up` | |
| `beat_exporter_target_info` | `beat`, `uri`, `version` |
| `filebeat_filebeat_events` | `event`: active, added, done |
| `filebeat_filebeat_harvester` | `harvester`: closed, open_files, running, skipped, started |
| `filebeat_filebeat_input_log` | `files`: renamed, truncated |
| `filebeat_libbeat_output_events` | `type`: acked, active, batches, dropped, duplicates, failed |
| `filebeat_libbeat_output_{read,write}_{bytes,errors}_total` | |
| `filebeat_libbeat_output_total` | `type`: the configured output |
| `filebeat_libbeat_pipeline_events` | `type`: active, dropped, failed, filtered, published, retry |
| `filebeat_libbeat_pipeline_queue` | `type`: acked |
| `filebeat_libbeat_pipeline_clients` | |
| `filebeat_libbeat_config`, `filebeat_libbeat_config_reloads_total` | `module`: running, starts, stops |
| `filebeat_registrar_states`, `filebeat_registrar_writes` | `state`, `writes` |
| `filebeat_cpu_time_seconds_total`, `filebeat_cpu_ticks_total` | `mode`: system, user |
| `filebeat_memstats_{gc_next_total,memory,memory_alloc,rss}` | |
| `filebeat_runtime_goroutines`, `filebeat_uptime_seconds_total` | |
| `filebeat_system_cpu_cores_total`, `filebeat_system_load`, `filebeat_system_load_norm` | `period`: 1, 5, 15; only with `-beat.system` |

Not in beat-exporter:

| Metric | |
|---|---|
| `filebeat_libbeat_pipeline_queue_filled_ratio` | Queue fill, 0 to 1. At 1 Filebeat stops reading, and new lines wait in the log files, where no metric counts them. Needs Filebeat 8.15 |
| `filebeat_libbeat_pipeline_queue_max_events` | Queue capacity |
| `filebeat_libbeat_output_toomany_events_total` | Events refused with HTTP 429. Counts attempts, which are also in `output_events{type="failed"}`: do not add the two |
| `filebeat_libbeat_output_dead_letter_events_total` | Events sent to the dead letter index; not counted as acked or dropped. Needs Filebeat 8.15 |

Which ones to watch and ready-made alert rules: [MONITORING.md](MONITORING.md).

A metric that Filebeat does not report is left out, not exported as 0.

With `filestream` inputs the `registrar` metrics stayed at 0 on every version we
looked at.

## Differences from beat-exporter

- Filebeat only. `filebeat_auditd_*`, meaningless for Filebeat, is gone.
- It listens immediately and reports `filebeat_up 0` while Filebeat is down.
- A non-200 reply, or one that is not Filebeat stats, counts as down.
- Setting only one of the two TLS flags is an error, not a silent fallback to http.
- It does not run as a Windows service.

## Develop

```
make test         # vet and unit tests with the race detector
make e2e          # the image against a real Filebeat container
make docker && docker compose up -d   # demo: Filebeat 8.19.13 and the exporter on :9479
make scan-code scan-image   # known vulnerabilities
make compat       # e2e on every compatible Filebeat release; long, large downloads
make docker-push IMAGE=registry.example.com/filebeat-exporter VERSION=1.0.0   # amd64 + arm64
```

`docker-push` needs a builder that supports several platforms. If yours does
not, create one first: `docker buildx create --use`.

### GitHub Actions

| Workflow | Runs | Does |
|---|---|---|
| CI | push to `main`, pull requests | unit tests, and end-to-end on Filebeat 8.19 and 9.6 |
| Release | by hand, with a version | checks the changelog, runs CI, creates the tag `v<version>`, publishes `ghcr.io/khzied/filebeat-exporter` for amd64 and arm64 with an SBOM and provenance, and writes the GitHub release page |
| GitHub release page | by Release, or by hand | creates or refreshes the page of one version |
| Publish to Docker Hub | by hand | copies a released image to `docker.io/khzied/filebeat-exporter` |
| Security scan | weekly, or by hand | `make scan-code scan-image` |
| Filebeat compatibility | by hand | `make compat` |

To release, rename the `Unreleased` section of [CHANGELOG.md](CHANGELOG.md) to
the new version and merge that. Then open Actions, then **Release**, then
**Run workflow** on `main`, and enter the version without the `v`; or run
`gh workflow run release.yml -f version=<version>`. The workflow creates the
tag: never push tags yourself. If a release fails half way, run it again with
the same version.

### Docker Hub

Publishing is always manual, and copies the released image unchanged. Either run
the workflow from `main`. It reads a Docker Hub access token from the secret
`DOCKERHUB_TOKEN` of the environment `dockerhub`, which only `main` can use:

```
gh workflow run dockerhub.yml -f version=1.0.3
```

or do it from your machine, logged in to both `ghcr.io` and Docker Hub:

```
make dockerhub VERSION=1.0.3
```

Releases start at 1.0.3 on ghcr.io. Images 1.0.0 to 1.0.2 were built before
the repository history was rewritten and are no longer on ghcr.io; 1.0.2 is
still on Docker Hub, and the commit its labels name is no longer on GitHub.

### SBOM

Read the SBOM (SPDX) of a published image, from 1.0.1 on:

```
docker buildx imagetools inspect ghcr.io/khzied/filebeat-exporter:1.0.3 --format '{{ json .SBOM }}'
```

To copy the image to another registry, use a tool that keeps the whole index,
such as `crane copy`: `docker pull` and `docker push` can drop the SBOM.

## Security

Report a vulnerability privately, as described in [SECURITY.md](SECURITY.md).

## Licence

[MIT](LICENSE). The licences of Go and of the libraries built into the binary
are in `/licenses` in the image. Metric names and help texts follow
[trustpilot/beat-exporter](https://github.com/trustpilot/beat-exporter), also MIT.
