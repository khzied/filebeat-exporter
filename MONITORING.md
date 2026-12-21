# Monitoring Filebeat: which metrics to use

Recommendations for the metrics exposed by filebeat-exporter. The full metric
list is in the [README](README.md#metrics).

## Start here

| Question | Metric | Healthy |
|---|---|---|
| Is Filebeat running? | `filebeat_up` | 1 |
| Are messages delivered? | `filebeat_libbeat_output_events{type="acked"}` | rising when there are logs |
| Are messages lost? | `filebeat_libbeat_output_events{type="dropped"}` and `filebeat_libbeat_pipeline_events{type="dropped"}` | flat |
| Are messages retained? | `filebeat_libbeat_pipeline_events{type="active"}` | goes up and down, does not keep climbing |
| Is the queue full? | `filebeat_libbeat_pipeline_queue_filled_ratio` | well below 0.8 |
| Is the output overloaded? | `filebeat_libbeat_output_toomany_events_total` | flat |
| Are messages set aside? | `filebeat_libbeat_output_dead_letter_events_total` | flat |

## Life of a message

```
log file -> read -> queue -> output -> acked        delivered
                      |         |----> dropped      lost
                      |         |----> dead_letter  stored in another index
                      |         '----> failed       retried, back to the queue
                      '-> active: read, not delivered yet
```

| Stage | Series | Meaning |
|---|---|---|
| Read | `filebeat_filebeat_events{event="added"}` | Picked up by the inputs (not on 8.18 and 9.0) |
| | `filebeat_filebeat_events{event="done"}` | Finished with |
| Pipeline | `filebeat_libbeat_pipeline_events{type="published"}` | Accepted into the queue |
| | `...{type="filtered"}` | Removed on purpose by processors such as `drop_event` |
| | `...{type="dropped"}` | Lost before reaching the output |
| | `...{type="active"}` | Retained: queued, being sent or being retried |
| | `...{type="retry"}` | Sent again after a failed attempt |
| Output | `filebeat_libbeat_output_events{type="acked"}` | Delivered and confirmed |
| | `...{type="dropped"}` | Lost: rejected for good, for example by a mapping error |
| | `...{type="failed"}` | Attempt failed; normally retried, so not lost |
| | `...{type="active"}` | Sent, waiting for a reply |
| | `...{type="batches"}` | Number of batches, not events |

## Alert rules

Thresholds and durations are starting points: adjust them to your traffic.
Replace `job="filebeat"` with the name of your scrape job.

```yaml
groups:
  - name: filebeat
    rules:
      - alert: FilebeatExporterDown
        expr: up{job="filebeat"} == 0
        for: 5m
        labels: {severity: warning}
        annotations:
          summary: "No metrics from {{ $labels.instance }}: the state of Filebeat is unknown"

      - alert: FilebeatDown
        expr: filebeat_up == 0
        for: 2m
        labels: {severity: critical}
        annotations:
          summary: "Filebeat is not answering on {{ $labels.instance }}"

      - alert: FilebeatEventsLost
        expr: |
          increase(filebeat_libbeat_output_events{type="dropped"}[5m])
            + increase(filebeat_libbeat_pipeline_events{type="dropped"}[5m]) > 0
        labels: {severity: critical}
        annotations:
          summary: "Filebeat is losing events on {{ $labels.instance }}"

      - alert: FilebeatDeliveryStuck
        expr: |
          filebeat_libbeat_pipeline_events{type="active"} > 0
            and ignoring(type) rate(filebeat_libbeat_output_events{type="acked"}[5m]) == 0
        for: 5m
        labels: {severity: critical}
        annotations:
          summary: "Filebeat holds events on {{ $labels.instance }} but delivers none"

      - alert: FilebeatQueueNearlyFull
        expr: filebeat_libbeat_pipeline_queue_filled_ratio > 0.8
        for: 5m
        labels: {severity: warning}
        annotations:
          summary: "Filebeat queue on {{ $labels.instance }} is {{ $value | humanizePercentage }} full"

      - alert: FilebeatOutputOverloaded
        expr: rate(filebeat_libbeat_output_toomany_events_total[5m]) > 0
        for: 5m
        labels: {severity: warning}
        annotations:
          summary: "The output refuses events from {{ $labels.instance }} (HTTP 429)"

      - alert: FilebeatDeliveryFailing
        expr: rate(filebeat_libbeat_output_events{type="failed"}[5m]) > 0
        for: 15m
        labels: {severity: warning}
        annotations:
          summary: "Filebeat keeps retrying events on {{ $labels.instance }}"

      - alert: FilebeatDeadLetters
        expr: increase(filebeat_libbeat_output_dead_letter_events_total[5m]) > 0
        labels: {severity: warning}
        annotations:
          summary: "Events from {{ $labels.instance }} go to the dead letter index"
```

## Dashboard queries

```promql
# read and delivered, per second: the two lines should stay together
rate(filebeat_libbeat_pipeline_events{type="published"}[5m])
rate(filebeat_libbeat_output_events{type="acked"}[5m])

# retained events, and how full the queue is
filebeat_libbeat_pipeline_events{type="active"}
filebeat_libbeat_pipeline_queue_filled_ratio

# bytes sent per second
rate(filebeat_libbeat_output_write_bytes_total[5m])

# open files, memory, CPU cores used
filebeat_filebeat_harvester{harvester="open_files"}
filebeat_memstats_rss
sum by (instance) (rate(filebeat_cpu_time_seconds_total[5m]))
```

## What to look at when an alert fires

| Symptom | Likely cause | Check |
|---|---|---|
| Queue full, `toomany` rising | Output overloaded | Elasticsearch load and write queue |
| Queue full, `toomany` flat | Output unreachable or slow | Filebeat's log, network, credentials |
| `dropped` or `dead_letter` rising | Events rejected as invalid | Mapping errors in Filebeat's log or the dead letter index |
| `filebeat_up` 0 | Filebeat stopped, or its HTTP endpoint is off or unreachable | Filebeat process, `http.enabled`, `-beat.uri` |

## Traps

- **The backlog can be larger than `active`.** When the queue is full Filebeat
  stops reading, and new lines wait in the log files where no metric counts
  them. A fill ratio of 1 is the sign. The risk is a log file being rotated
  away or deleted before it is read.
- **Retained is not lost.** Filebeat saves its position in a file only once
  events are acknowledged. After a restart it reads the rest again, which can
  create duplicates.
- **`toomany` is part of `failed`.** Do not add them. Both count attempts, so
  one event can count several times.
- **Dead-lettered events are not in `acked` or `dropped`.** They need their own
  alert.
- **`filebeat_registrar_*` stays at 0 with `filestream` inputs** (seen on
  every version we looked at). Do not alert on it.
- **Filebeat before 8.15 reports neither queue fill nor dead letters.** Those
  series are absent, so their alerts never fire. Use
  `filebeat_libbeat_pipeline_events{type="active"} / ignoring(type) filebeat_libbeat_pipeline_queue_max_events`
  for queue fill there.
- **Filebeat 8.18 and 9.0 have no `filebeat_filebeat_events`.** Use
  `filebeat_libbeat_pipeline_events` instead, which every version has.
- **Harvester metrics stay at 0 with `filestream` inputs before 8.9.** They work
  with `log` inputs.
- **Metrics are totals for one Filebeat process.** There is no detail per file
  or input, and counters restart at 0 with Filebeat; `rate()` and `increase()`
  handle that.
- **Keep `-beat.timeout` below Prometheus' `scrape_timeout`.** Both default to
  10s; otherwise a hung Filebeat looks like a failed scrape, not
  `filebeat_up 0`.

## How this was checked

Queue fill, 429 refusals, recovery, rejected events and dead letters were
observed with Filebeat 8.19.13 sending to a fake Elasticsearch. Pipeline
`dropped` and `failed` and output `duplicates` were not triggered: their
meaning here comes from general knowledge of Filebeat, not from a test.
