package collector

import (
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/testutil"
)

const down = `
# HELP filebeat_up Target up
# TYPE filebeat_up gauge
filebeat_up 0
`

func fixture(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// beatHandler mimics the two Filebeat endpoints the exporter reads.
func beatHandler(info, stats string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/{$}", func(w http.ResponseWriter, _ *http.Request) { io.WriteString(w, info) })
	mux.HandleFunc("/stats", func(w http.ResponseWriter, _ *http.Request) { io.WriteString(w, stats) })
	return mux
}

func serve(t *testing.T, h http.Handler) string {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	return srv.URL
}

func newRegistry(t *testing.T, uri string, system bool) *prometheus.Registry {
	t.Helper()
	client, err := NewClient(uri, 2*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	reg := prometheus.NewPedanticRegistry()
	reg.MustRegister(New(client, system, slog.New(slog.DiscardHandler)))
	return reg
}

func expect(t *testing.T, reg prometheus.Gatherer, want string) {
	t.Helper()
	if err := testutil.GatherAndCompare(reg, strings.NewReader(want)); err != nil {
		t.Error(err)
	}
}

// Every metric must keep beat-exporter's name, type, labels and help, and read
// the right JSON field: each field in the fixture has a distinct value.
func TestMetricsMatchBeatExporter(t *testing.T) {
	uri := serve(t, beatHandler(fixture(t, "info-distinct.json"), fixture(t, "stats-distinct.json")))
	want := strings.ReplaceAll(fixture(t, "expected.prom"), "TARGET", strings.TrimPrefix(uri, "http://"))

	t.Run("default", func(t *testing.T) { expect(t, newRegistry(t, uri, false), want) })
	t.Run("with system", func(t *testing.T) {
		expect(t, newRegistry(t, uri, true), want+fixture(t, "expected-system.prom"))
	})
}

// Output captured from real Filebeat containers that had shipped 400 lines.
func TestRealFilebeatVersions(t *testing.T) {
	for _, v := range []string{"7.17", "8.19", "9.6"} {
		t.Run(v, func(t *testing.T) {
			uri := serve(t, beatHandler(fixture(t, "info-"+v+".json"), fixture(t, "stats-"+v+".json")))
			reg := newRegistry(t, uri, true)
			want := `
# HELP filebeat_up Target up
# TYPE filebeat_up gauge
filebeat_up 1
# HELP filebeat_libbeat_output_total libbeat.output.type
# TYPE filebeat_libbeat_output_total counter
filebeat_libbeat_output_total{type="file"} 1
# HELP filebeat_libbeat_pipeline_queue libbeat.pipeline.queue
# TYPE filebeat_libbeat_pipeline_queue untyped
filebeat_libbeat_pipeline_queue{type="acked"} 400
# HELP filebeat_filebeat_harvester filebeat.harvester
# TYPE filebeat_filebeat_harvester untyped
filebeat_filebeat_harvester{harvester="closed"} 0
filebeat_filebeat_harvester{harvester="open_files"} 2
filebeat_filebeat_harvester{harvester="running"} 2
filebeat_filebeat_harvester{harvester="skipped"} 0
filebeat_filebeat_harvester{harvester="started"} 2
`
			err := testutil.GatherAndCompare(reg, strings.NewReader(want), "filebeat_up",
				"filebeat_libbeat_output_total", "filebeat_libbeat_pipeline_queue", "filebeat_filebeat_harvester")
			if err != nil {
				t.Error(err)
			}
		})
	}
}

// No Filebeat before 8.15 reports queue fill or dead letters, and 8.18 and 9.0
// do not report filebeat.events. Exporting 0 would be a false value, so those
// series must be absent.
func TestFieldsFilebeatLacksAreOmitted(t *testing.T) {
	names := []string{
		"filebeat_filebeat_events", // 3 series
		"filebeat_libbeat_output_dead_letter_events_total",
		"filebeat_libbeat_output_toomany_events_total",
		"filebeat_libbeat_pipeline_queue_filled_ratio",
		"filebeat_libbeat_pipeline_queue_max_events",
	}
	for v, want := range map[string]int{"7.17": 5, "8.0": 5, "8.19": 7, "9.0": 4, "9.6": 7} {
		uri := serve(t, beatHandler(fixture(t, "info-"+v+".json"), fixture(t, "stats-"+v+".json")))
		got, err := testutil.GatherAndCount(newRegistry(t, uri, false), names...)
		if err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Errorf("%s: %d of the series, want %d", v, got, want)
		}
	}
}

// Old Filebeat releases report "time": 1500 instead of "time": {"ms": 1500}.
func TestLegacyCPUTime(t *testing.T) {
	stats := strings.ReplaceAll(fixture(t, "stats-distinct.json"), `{"ms": 1500}`, `1500`)
	uri := serve(t, beatHandler(fixture(t, "info-distinct.json"), stats))
	want := strings.ReplaceAll(fixture(t, "expected.prom"), "TARGET", strings.TrimPrefix(uri, "http://"))
	expect(t, newRegistry(t, uri, false), want)
}

func TestTargetDown(t *testing.T) {
	info, stats := fixture(t, "info-distinct.json"), fixture(t, "stats-distinct.json")
	status := func(code int) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(code)
			beatHandler(info, stats).ServeHTTP(w, r) // valid body, bad status
		})
	}
	closed := httptest.NewServer(http.NotFoundHandler())
	closed.Close()

	for name, uri := range map[string]string{
		"connection refused": closed.URL,
		"http 500":           serve(t, status(500)),
		"invalid json":       serve(t, beatHandler(info, "{not json")),
		"not a stats reply":  serve(t, beatHandler(info, "{}")),
		"another beat":       serve(t, beatHandler(`{"beat":"metricbeat","version":"8.19.26"}`, stats)),
	} {
		t.Run(name, func(t *testing.T) { expect(t, newRegistry(t, uri, true), down) })
	}
}

func TestTimeout(t *testing.T) {
	uri := serve(t, http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) { <-r.Context().Done() }))
	client, err := NewClient(uri, 50*time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	reg := prometheus.NewRegistry()
	reg.MustRegister(New(client, false, slog.New(slog.DiscardHandler)))
	start := time.Now()
	expect(t, reg, down)
	if d := time.Since(start); d > time.Second {
		t.Errorf("scrape took %s, want about 50ms", d)
	}
}

// The same collector must notice Filebeat going away and coming back, and must
// not repeat values from an earlier scrape.
func TestRecoveryWithoutStaleValues(t *testing.T) {
	var body atomic.Pointer[string]
	set := func(s string) { body.Store(&s) }
	info := fixture(t, "info-distinct.json")
	uri := serve(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if *body.Load() == "" {
			http.Error(w, "down", http.StatusServiceUnavailable)
			return
		}
		beatHandler(info, *body.Load()).ServeHTTP(w, r)
	}))
	reg := newRegistry(t, uri, false)

	set("")
	expect(t, reg, down)
	set(fixture(t, "stats-distinct.json"))
	expect(t, reg, strings.ReplaceAll(fixture(t, "expected.prom"), "TARGET", strings.TrimPrefix(uri, "http://")))
	set(`{"beat":{},"libbeat":{}}`)
	err := testutil.GatherAndCompare(reg, strings.NewReader(`
# HELP filebeat_libbeat_pipeline_clients libbeat.pipeline.clients
# TYPE filebeat_libbeat_pipeline_clients gauge
filebeat_libbeat_pipeline_clients 0
`), "filebeat_libbeat_pipeline_clients")
	if err != nil {
		t.Error(err)
	}
	set("")
	expect(t, reg, down)
}

// Meaningful under -race.
func TestConcurrentScrapes(t *testing.T) {
	uri := serve(t, beatHandler(fixture(t, "info-distinct.json"), fixture(t, "stats-distinct.json")))
	reg := newRegistry(t, uri, true)
	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() {
			if _, err := reg.Gather(); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
}

func TestUnixSocket(t *testing.T) {
	dir, err := os.MkdirTemp("", "fbx") // t.TempDir can exceed the socket path limit
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	path := filepath.Join(dir, "fb.sock")
	l, err := net.Listen("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	srv := &http.Server{Handler: beatHandler(fixture(t, "info-distinct.json"), fixture(t, "stats-distinct.json"))}
	go srv.Serve(l)
	t.Cleanup(func() { srv.Close() })

	want := strings.ReplaceAll(fixture(t, "expected.prom"), "TARGET", "localhost:")
	expect(t, newRegistry(t, "unix://"+path, false), want)
}

func TestNewClientRejectsBadURI(t *testing.T) {
	for _, uri := range []string{"", "localhost:5066", "ftp://localhost", "http://", "unix://", "http://[::1"} {
		if _, err := NewClient(uri, time.Second); err == nil {
			t.Errorf("NewClient(%q) succeeded, want an error", uri)
		}
	}
}

func TestTrailingSlashInURI(t *testing.T) {
	uri := serve(t, beatHandler(fixture(t, "info-distinct.json"), fixture(t, "stats-distinct.json")))
	want := strings.ReplaceAll(fixture(t, "expected.prom"), "TARGET", strings.TrimPrefix(uri, "http://"))
	expect(t, newRegistry(t, uri+"/", false), want)
}
