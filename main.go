// Command filebeat-exporter exposes Filebeat's monitoring stats to Prometheus.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"html"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	versioncollector "github.com/prometheus/client_golang/prometheus/collectors/version"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/prometheus/common/version"

	"github.com/khzied/filebeat-exporter/internal/collector"
)

const shutdownTimeout = 5 * time.Second

type config struct {
	listenAddress string
	metricsPath   string
	tlsCertFile   string
	tlsKeyFile    string
	beatURI       string
	beatTimeout   time.Duration
	beatSystem    bool
	showVersion   bool
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	err := run(ctx, os.Args[1:], os.Stdout, os.Stderr)
	if err != nil && !errors.Is(err, flag.ErrHelp) {
		fmt.Fprintln(os.Stderr, "filebeat-exporter:", err)
		os.Exit(1)
	}
}

func parseConfig(args []string, stderr io.Writer) (config, error) {
	var c config
	fs := flag.NewFlagSet("filebeat-exporter", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.StringVar(&c.listenAddress, "web.listen-address", ":9479", "Address to listen on for web interface and telemetry.")
	fs.StringVar(&c.metricsPath, "web.telemetry-path", "/metrics", "Path under which to expose metrics.")
	fs.StringVar(&c.tlsCertFile, "tls.certfile", "", "TLS certificate file, to serve https instead of http.")
	fs.StringVar(&c.tlsKeyFile, "tls.keyfile", "", "TLS key file, to serve https instead of http.")
	fs.StringVar(&c.beatURI, "beat.uri", "http://localhost:5066", "HTTP API address of Filebeat: http://, https:// or unix:///path.")
	fs.DurationVar(&c.beatTimeout, "beat.timeout", 10*time.Second, "Timeout for getting stats from Filebeat.")
	fs.BoolVar(&c.beatSystem, "beat.system", false, "Expose system stats.")
	fs.BoolVar(&c.showVersion, "version", false, "Show version and exit.")
	if err := fs.Parse(args); err != nil {
		return c, err
	}
	switch {
	case fs.NArg() > 0:
		return c, fmt.Errorf("unexpected argument %q", fs.Arg(0))
	case (c.tlsCertFile == "") != (c.tlsKeyFile == ""):
		return c, errors.New("-tls.certfile and -tls.keyfile must be set together")
	case !strings.HasPrefix(c.metricsPath, "/"):
		return c, errors.New("-web.telemetry-path must start with /")
	case c.beatTimeout <= 0:
		return c, errors.New("-beat.timeout must be positive")
	}
	return c, nil
}

func run(ctx context.Context, args []string, stdout, stderr io.Writer) error {
	cfg, err := parseConfig(args, stderr)
	if err != nil {
		return err
	}
	if cfg.showVersion {
		_, err := fmt.Fprintln(stdout, version.Print("filebeat-exporter"))
		return err
	}
	l, err := net.Listen("tcp", cfg.listenAddress)
	if err != nil {
		return err
	}
	return serve(ctx, cfg, l, slog.New(slog.NewJSONHandler(stderr, nil)))
}

// serve answers scrapes on l until ctx is cancelled. It closes l.
func serve(ctx context.Context, cfg config, l net.Listener, log *slog.Logger) error {
	defer l.Close()

	client, err := collector.NewClient(cfg.beatURI, cfg.beatTimeout)
	if err != nil {
		return fmt.Errorf("-beat.uri: %w", err)
	}
	reg := prometheus.NewRegistry()
	reg.MustRegister(
		versioncollector.NewCollector("beat_exporter"), // beat-exporter's metric name
		collector.New(client, cfg.beatSystem, log),
	)
	metrics := promhttp.HandlerFor(reg, promhttp.HandlerOpts{
		ErrorLog:      slog.NewLogLogger(log.Handler(), slog.LevelError),
		ErrorHandling: promhttp.ContinueOnError,
	})
	index := fmt.Sprintf("<html><head><title>Filebeat Exporter</title></head><body>"+
		"<h1>Filebeat Exporter</h1><p><a href=\"%s\">Metrics</a></p></body></html>\n", html.EscapeString(cfg.metricsPath))

	srv := &http.Server{
		ReadHeaderTimeout: 5 * time.Second,
		ErrorLog:          slog.NewLogLogger(log.Handler(), slog.LevelError),
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.URL.Path {
			case cfg.metricsPath:
				metrics.ServeHTTP(w, r)
			case "/":
				w.Header().Set("Content-Type", "text/html; charset=utf-8")
				io.WriteString(w, index)
			default:
				http.NotFound(w, r)
			}
		}),
	}

	failed := make(chan error, 1)
	go func() {
		if cfg.tlsCertFile != "" {
			failed <- srv.ServeTLS(l, cfg.tlsCertFile, cfg.tlsKeyFile)
		} else {
			failed <- srv.Serve(l)
		}
	}()
	log.Info("listening", "address", l.Addr().String(), "path", cfg.metricsPath, "version", version.Version)

	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
	}
	log.Info("shutting down")
	stopCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	return srv.Shutdown(stopCtx)
}
