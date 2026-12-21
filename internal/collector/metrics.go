package collector

import "github.com/prometheus/client_golang/prometheus"

const (
	counter = prometheus.CounterValue
	gauge   = prometheus.GaugeValue
	untyped = prometheus.UntypedValue
)

// metric maps one /stats field to one Prometheus series.
type metric struct {
	desc  *prometheus.Desc
	typ   prometheus.ValueType
	value func(*stats) float64
}

// plain is a metric without labels.
func plain(name, help string, typ prometheus.ValueType, value func(*stats) float64) metric {
	return metric{prometheus.NewDesc("filebeat_"+name, help, nil, nil), typ, value}
}

// labelled is one series of a metric that has a single fixed label.
func labelled(name, help string, typ prometheus.ValueType, label, labelValue string, value func(*stats) float64) metric {
	desc := prometheus.NewDesc("filebeat_"+name, help, nil, prometheus.Labels{label: labelValue})
	return metric{desc, typ, value}
}

// Names, types, labels and help strings are beat-exporter's, quirks included
// (gauges typed as counters, untyped counters): changing them breaks existing queries.
var filebeatMetrics = []metric{
	labelled("cpu_time_seconds_total", "beat.cpu.time", counter, "mode", "system", func(s *stats) float64 { return s.Beat.CPU.System.Time.seconds() }),
	labelled("cpu_time_seconds_total", "beat.cpu.time", counter, "mode", "user", func(s *stats) float64 { return s.Beat.CPU.User.Time.seconds() }),
	labelled("cpu_ticks_total", "beat.cpu.ticks", counter, "mode", "system", func(s *stats) float64 { return s.Beat.CPU.System.Ticks }),
	labelled("cpu_ticks_total", "beat.cpu.ticks", counter, "mode", "user", func(s *stats) float64 { return s.Beat.CPU.User.Ticks }),
	plain("uptime_seconds_total", "beat.info.uptime.ms", counter, func(s *stats) float64 { return s.Beat.Info.Uptime.seconds() }),
	plain("memstats_gc_next_total", "beat.memstats.gc_next", counter, func(s *stats) float64 { return s.Beat.Memstats.GCNext }),
	plain("memstats_memory_alloc", "beat.memstats.memory_alloc", gauge, func(s *stats) float64 { return s.Beat.Memstats.MemoryAlloc }),
	plain("memstats_memory", "beat.memstats.memory_total", gauge, func(s *stats) float64 { return s.Beat.Memstats.MemoryTotal }),
	plain("memstats_rss", "beat.memstats.rss", gauge, func(s *stats) float64 { return s.Beat.Memstats.RSS }),
	plain("runtime_goroutines", "beat.runtime.goroutines", gauge, func(s *stats) float64 { return s.Beat.Runtime.Goroutines }),

	labelled("filebeat_harvester", "filebeat.harvester", untyped, "harvester", "closed", func(s *stats) float64 { return s.Filebeat.Harvester.Closed }),
	labelled("filebeat_harvester", "filebeat.harvester", untyped, "harvester", "open_files", func(s *stats) float64 { return s.Filebeat.Harvester.OpenFiles }),
	labelled("filebeat_harvester", "filebeat.harvester", untyped, "harvester", "running", func(s *stats) float64 { return s.Filebeat.Harvester.Running }),
	labelled("filebeat_harvester", "filebeat.harvester", untyped, "harvester", "skipped", func(s *stats) float64 { return s.Filebeat.Harvester.Skipped }),
	labelled("filebeat_harvester", "filebeat.harvester", untyped, "harvester", "started", func(s *stats) float64 { return s.Filebeat.Harvester.Started }),
	labelled("filebeat_input_log", "filebeat.input_log", untyped, "files", "renamed", func(s *stats) float64 { return s.Filebeat.Input.Log.Files.Renamed }),
	labelled("filebeat_input_log", "filebeat.input_log", untyped, "files", "truncated", func(s *stats) float64 { return s.Filebeat.Input.Log.Files.Truncated }),

	plain("libbeat_config_reloads_total", "libbeat.config.reloads", counter, func(s *stats) float64 { return s.LibBeat.Config.Reloads }),
	labelled("libbeat_config", "libbeat.config.module", gauge, "module", "running", func(s *stats) float64 { return s.LibBeat.Config.Module.Running }),
	labelled("libbeat_config", "libbeat.config.module", gauge, "module", "starts", func(s *stats) float64 { return s.LibBeat.Config.Module.Starts }),
	labelled("libbeat_config", "libbeat.config.module", gauge, "module", "stops", func(s *stats) float64 { return s.LibBeat.Config.Module.Stops }),
	plain("libbeat_output_read_bytes_total", "libbeat.output.read.bytes", counter, func(s *stats) float64 { return s.LibBeat.Output.Read.Bytes }),
	plain("libbeat_output_read_errors_total", "libbeat.output.read.errors", counter, func(s *stats) float64 { return s.LibBeat.Output.Read.Errors }),
	plain("libbeat_output_write_bytes_total", "libbeat.output.write.bytes", counter, func(s *stats) float64 { return s.LibBeat.Output.Write.Bytes }),
	plain("libbeat_output_write_errors_total", "libbeat.output.write.errors", counter, func(s *stats) float64 { return s.LibBeat.Output.Write.Errors }),
	labelled("libbeat_output_events", "libbeat.output.events", untyped, "type", "acked", func(s *stats) float64 { return s.LibBeat.Output.Events.Acked }),
	labelled("libbeat_output_events", "libbeat.output.events", untyped, "type", "active", func(s *stats) float64 { return s.LibBeat.Output.Events.Active }),
	labelled("libbeat_output_events", "libbeat.output.events", untyped, "type", "batches", func(s *stats) float64 { return s.LibBeat.Output.Events.Batches }),
	labelled("libbeat_output_events", "libbeat.output.events", untyped, "type", "dropped", func(s *stats) float64 { return s.LibBeat.Output.Events.Dropped }),
	labelled("libbeat_output_events", "libbeat.output.events", untyped, "type", "duplicates", func(s *stats) float64 { return s.LibBeat.Output.Events.Duplicates }),
	labelled("libbeat_output_events", "libbeat.output.events", untyped, "type", "failed", func(s *stats) float64 { return s.LibBeat.Output.Events.Failed }),

	plain("libbeat_pipeline_clients", "libbeat.pipeline.clients", gauge, func(s *stats) float64 { return s.LibBeat.Pipeline.Clients }),
	labelled("libbeat_pipeline_queue", "libbeat.pipeline.queue", untyped, "type", "acked", func(s *stats) float64 { return s.LibBeat.Pipeline.Queue.Acked }),
	labelled("libbeat_pipeline_events", "libbeat.pipeline.events", untyped, "type", "active", func(s *stats) float64 { return s.LibBeat.Pipeline.Events.Active }),
	labelled("libbeat_pipeline_events", "libbeat.pipeline.events", untyped, "type", "dropped", func(s *stats) float64 { return s.LibBeat.Pipeline.Events.Dropped }),
	labelled("libbeat_pipeline_events", "libbeat.pipeline.events", untyped, "type", "failed", func(s *stats) float64 { return s.LibBeat.Pipeline.Events.Failed }),
	labelled("libbeat_pipeline_events", "libbeat.pipeline.events", untyped, "type", "filtered", func(s *stats) float64 { return s.LibBeat.Pipeline.Events.Filtered }),
	labelled("libbeat_pipeline_events", "libbeat.pipeline.events", untyped, "type", "published", func(s *stats) float64 { return s.LibBeat.Pipeline.Events.Published }),
	labelled("libbeat_pipeline_events", "libbeat.pipeline.events", untyped, "type", "retry", func(s *stats) float64 { return s.LibBeat.Pipeline.Events.Retry }),

	labelled("registrar_writes", "registrar.writes", gauge, "writes", "fail", func(s *stats) float64 { return s.Registrar.Writes.Fail }),
	labelled("registrar_writes", "registrar.writes", gauge, "writes", "success", func(s *stats) float64 { return s.Registrar.Writes.Success }),
	labelled("registrar_writes", "registrar.writes", gauge, "writes", "total", func(s *stats) float64 { return s.Registrar.Writes.Total }),
	labelled("registrar_states", "registrar.states", gauge, "state", "cleanup", func(s *stats) float64 { return s.Registrar.States.Cleanup }),
	labelled("registrar_states", "registrar.states", gauge, "state", "current", func(s *stats) float64 { return s.Registrar.States.Current }),
	labelled("registrar_states", "registrar.states", gauge, "state", "update", func(s *stats) float64 { return s.Registrar.States.Update }),
}

// optionalMetric is left out of a scrape when Filebeat does not report it.
type optionalMetric struct {
	desc  *prometheus.Desc
	typ   prometheus.ValueType
	value func(*stats) *float64
}

var optionalMetrics = []optionalMetric{
	{
		prometheus.NewDesc("filebeat_filebeat_events", "filebeat.events", nil, prometheus.Labels{"event": "active"}),
		untyped, func(s *stats) *float64 { return s.Filebeat.Events.Active },
	},
	{
		prometheus.NewDesc("filebeat_filebeat_events", "filebeat.events", nil, prometheus.Labels{"event": "added"}),
		untyped, func(s *stats) *float64 { return s.Filebeat.Events.Added },
	},
	{
		prometheus.NewDesc("filebeat_filebeat_events", "filebeat.events", nil, prometheus.Labels{"event": "done"}),
		untyped, func(s *stats) *float64 { return s.Filebeat.Events.Done },
	},

	// Not in beat-exporter. These have their own names, rather than new label
	// values on its metrics, so that existing sums keep their meaning.
	{
		prometheus.NewDesc("filebeat_libbeat_output_toomany_events_total", "Events the output refused because it was overloaded (HTTP 429).", nil, nil),
		counter, func(s *stats) *float64 { return s.LibBeat.Output.Events.TooMany },
	},
	{
		prometheus.NewDesc("filebeat_libbeat_output_dead_letter_events_total", "Events the output sent to a dead letter index.", nil, nil),
		counter, func(s *stats) *float64 { return s.LibBeat.Output.Events.DeadLetter },
	},
	{
		prometheus.NewDesc("filebeat_libbeat_pipeline_queue_filled_ratio", "Fill level of the event queue, from 0 to 1.", nil, nil),
		gauge, func(s *stats) *float64 { return s.LibBeat.Pipeline.Queue.Filled.Pct },
	},
	{
		prometheus.NewDesc("filebeat_libbeat_pipeline_queue_max_events", "Capacity of the event queue, in events.", nil, nil),
		gauge, func(s *stats) *float64 { return s.LibBeat.Pipeline.Queue.MaxEvents },
	},
}

// systemMetrics describe the host, not Filebeat; enabled with -beat.system.
var systemMetrics = []metric{
	plain("system_cpu_cores_total", "cpu cores", counter, func(s *stats) float64 { return s.System.CPU.Cores }),
	labelled("system_load", "system load", gauge, "period", "1", func(s *stats) float64 { return s.System.Load.M1 }),
	labelled("system_load", "system load", gauge, "period", "5", func(s *stats) float64 { return s.System.Load.M5 }),
	labelled("system_load", "system load", gauge, "period", "15", func(s *stats) float64 { return s.System.Load.M15 }),
	labelled("system_load_norm", "system load", gauge, "period", "1", func(s *stats) float64 { return s.System.Load.Norm.M1 }),
	labelled("system_load_norm", "system load", gauge, "period", "5", func(s *stats) float64 { return s.System.Load.Norm.M5 }),
	labelled("system_load_norm", "system load", gauge, "period", "15", func(s *stats) float64 { return s.System.Load.Norm.M15 }),
}
