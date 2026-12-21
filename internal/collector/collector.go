// Package collector turns Filebeat's monitoring endpoint into Prometheus metrics.
package collector

import (
	"log/slog"
	"slices"

	"github.com/prometheus/client_golang/prometheus"
)

var (
	upDesc         = prometheus.NewDesc("filebeat_up", "Target up", nil, nil)
	targetDesc     = prometheus.NewDesc("beat_exporter_target_info", "target information", []string{"beat", "uri", "version"}, nil)
	outputTypeDesc = prometheus.NewDesc("filebeat_libbeat_output_total", "libbeat.output.type", []string{"type"}, nil)
)

// Collector queries Filebeat on every scrape. It keeps no state between
// scrapes, so concurrent scrapes are safe and values are never stale.
type Collector struct {
	client  *Client
	metrics []metric
	log     *slog.Logger
}

// New returns a Collector. system adds the host CPU and load metrics.
func New(client *Client, system bool, log *slog.Logger) *Collector {
	metrics := filebeatMetrics
	if system {
		metrics = slices.Concat(filebeatMetrics, systemMetrics)
	}
	return &Collector{client: client, metrics: metrics, log: log}
}

// Describe implements prometheus.Collector.
func (c *Collector) Describe(ch chan<- *prometheus.Desc) {
	ch <- upDesc
	ch <- targetDesc
	ch <- outputTypeDesc
	for _, m := range c.metrics {
		ch <- m.desc
	}
	for _, m := range optionalMetrics {
		ch <- m.desc
	}
}

// Collect implements prometheus.Collector. If Filebeat cannot be read, only
// filebeat_up 0 is reported.
func (c *Collector) Collect(ch chan<- prometheus.Metric) {
	info, s, err := c.client.fetch()
	if err != nil {
		c.log.Error("cannot read filebeat stats", "err", err)
		ch <- prometheus.MustNewConstMetric(upDesc, gauge, 0)
		return
	}
	ch <- prometheus.MustNewConstMetric(upDesc, gauge, 1)
	ch <- prometheus.MustNewConstMetric(targetDesc, gauge, 1, info.Beat, c.client.target(), info.Version)
	ch <- prometheus.MustNewConstMetric(outputTypeDesc, counter, 1, s.LibBeat.Output.Type)
	for _, m := range c.metrics {
		ch <- prometheus.MustNewConstMetric(m.desc, m.typ, m.value(s))
	}
	for _, m := range optionalMetrics {
		if v := m.value(s); v != nil {
			ch <- prometheus.MustNewConstMetric(m.desc, m.typ, *v)
		}
	}
}
