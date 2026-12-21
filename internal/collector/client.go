package collector

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"time"
)

// maxResponseBytes bounds what is read from Filebeat; real replies are a few KiB.
const maxResponseBytes = 10 << 20

// Client reads Filebeat's HTTP monitoring endpoint.
type Client struct {
	http    *http.Client
	base    *url.URL
	timeout time.Duration
}

// NewClient accepts http://, https:// and unix:///path/to.sock URIs. The
// timeout covers a whole scrape, not each request.
func NewClient(uri string, timeout time.Duration) (*Client, error) {
	u, err := url.Parse(uri)
	if err != nil {
		return nil, err
	}
	transport := http.DefaultTransport.(*http.Transport).Clone()

	switch u.Scheme {
	case "http", "https":
		if u.Hostname() == "" {
			return nil, errors.New("missing host")
		}
	case "unix":
		path := u.Path
		if path == "" {
			return nil, errors.New("missing socket path")
		}
		transport.Proxy = nil
		transport.DialContext = func(ctx context.Context, _, _ string) (net.Conn, error) {
			return (&net.Dialer{}).DialContext(ctx, "unix", path)
		}
		u = &url.URL{Scheme: "http", Host: "localhost"}
	default:
		return nil, fmt.Errorf("unsupported scheme %q: use http, https or unix", u.Scheme)
	}
	return &Client{http: &http.Client{Transport: transport}, base: u, timeout: timeout}, nil
}

// target is the "uri" label value, in beat-exporter's host:port form.
func (c *Client) target() string {
	return c.base.Hostname() + ":" + c.base.Port()
}

func (c *Client) fetch() (beatInfo, *stats, error) {
	ctx, cancel := context.WithTimeout(context.Background(), c.timeout)
	defer cancel()

	var info beatInfo
	if err := c.get(ctx, "/", &info); err != nil {
		return info, nil, err
	}
	if info.Beat != "filebeat" {
		return info, nil, fmt.Errorf("target is %q, not filebeat", info.Beat)
	}
	s := &stats{}
	if err := c.get(ctx, "/stats", s); err != nil {
		return info, nil, err
	}
	if s.Beat == nil || s.LibBeat == nil {
		return info, nil, errors.New("/stats reply has no beat or libbeat section")
	}
	return info, s, nil
}

func (c *Client) get(ctx context.Context, path string, into any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base.JoinPath(path).String(), nil)
	if err != nil {
		return err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("GET %s: unexpected status %s", path, resp.Status)
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxResponseBytes)).Decode(into); err != nil {
		return fmt.Errorf("GET %s: decode reply: %w", path, err)
	}
	return nil
}
