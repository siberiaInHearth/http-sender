package engine

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"http-sender/internal/model"
)

const (
	// DefaultTimeout bounds the entire request including body read.
	DefaultTimeout = 30 * time.Second
	// DefaultMaxResponseBytes caps how much of a response is read into memory.
	DefaultMaxResponseBytes = 10 * 1024 * 1024 // 10 MiB
	// DefaultMaxRedirects caps manual redirect following.
	DefaultMaxRedirects = 10
)

// Options configures an Engine. Zero values fall back to defaults.
type Options struct {
	Timeout          time.Duration
	MaxResponseBytes int64
	MaxRedirects     int
	// AllowPrivate permits connections to loopback/private/link-local
	// addresses. Desktop enables it; web mode disables it for SSRF protection.
	AllowPrivate bool
}

func (o Options) withDefaults() Options {
	if o.Timeout <= 0 {
		o.Timeout = DefaultTimeout
	}
	if o.MaxResponseBytes <= 0 {
		o.MaxResponseBytes = DefaultMaxResponseBytes
	}
	if o.MaxRedirects <= 0 {
		o.MaxRedirects = DefaultMaxRedirects
	}
	return o
}

// Engine sends HTTP requests. It is shared by the desktop and web modes.
type Engine struct {
	opts   Options
	client *http.Client
}

// New builds an Engine. When AllowPrivate is false, the transport's dialer
// resolves the hostname and rejects blocked (loopback/private/link-local)
// addresses, and dials a validated IP directly to prevent DNS rebinding.
func New(opts Options) *Engine {
	opts = opts.withDefaults()
	tr := http.DefaultTransport.(*http.Transport).Clone()
	// Serve raw bodies; do not transparently add Accept-Encoding or decompress.
	tr.DisableCompression = true
	if !opts.AllowPrivate {
		tr.DialContext = secureDialContext(opts.Timeout)
	}
	return &Engine{
		opts: opts,
		client: &http.Client{
			Transport: tr,
			Timeout:   opts.Timeout,
			// Do not follow redirects automatically; the engine follows them
			// manually so each hop is re-validated.
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}
}

// Send executes one request and returns the response. If the request never
// produced an HTTP response (DNS, connection, timeout, cancellation), it
// returns a nil response and a descriptive error.
func (e *Engine) Send(ctx context.Context, cfg model.RequestConfig) (*model.Response, error) {
	method := model.NormalizeMethod(cfg.Method)
	if method == "" {
		return nil, fmt.Errorf("unsupported HTTP method %q", cfg.Method)
	}
	fullURL, err := buildURL(cfg.URL, cfg.Params)
	if err != nil {
		return nil, err
	}

	start := time.Now()
	current := fullURL
	for redirect := 0; ; redirect++ {
		req, err := e.newRequest(ctx, method, current, cfg.Headers, cfg.Body)
		if err != nil {
			return nil, err
		}
		resp, err := e.client.Do(req)
		if err != nil {
			return nil, wrapTransportError(err)
		}
		if isRedirect(resp.StatusCode) {
			location := resp.Header.Get("Location")
			// Drain and close the redirect body to avoid leaking connections.
			io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
			resp.Body.Close()

			if redirect+1 >= e.opts.MaxRedirects {
				return nil, fmt.Errorf("stopped after %d redirects", e.opts.MaxRedirects)
			}
			next, err := resolveRedirect(current, location)
			if err != nil {
				return nil, err
			}
			current = next
			continue
		}
		return e.buildResponse(resp, time.Since(start))
	}
}

func (e *Engine) newRequest(ctx context.Context, method, urlStr string, headers []model.Header, body model.Body) (*http.Request, error) {
	if err := validateURL(urlStr); err != nil {
		return nil, err
	}
	bodyReader, contentType, err := buildBody(body)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, method, urlStr, bodyReader)
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}
	for _, h := range headers {
		if h.Enabled && strings.TrimSpace(h.Key) != "" {
			req.Header.Add(h.Key, h.Value)
		}
	}
	// The body-derived content type wins over any user-supplied one, mirroring
	// the body editor being the source of truth for the body's media type.
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	return req, nil
}

func (e *Engine) buildResponse(resp *http.Response, duration time.Duration) (*model.Response, error) {
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, e.opts.MaxResponseBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read response body: %w", err)
	}
	truncated := int64(len(body)) > e.opts.MaxResponseBytes
	if truncated {
		body = body[:e.opts.MaxResponseBytes]
	}

	out := &model.Response{
		Status:     resp.Status,
		StatusCode: resp.StatusCode,
		Proto:      resp.Proto,
		DurationMS: duration.Milliseconds(),
		SizeBytes:  int64(len(body)),
		Truncated:  truncated,
		Headers:    flattenHeaders(resp.Header),
	}
	if utf8.Valid(body) {
		out.Body = string(body)
	} else {
		out.Body = base64.StdEncoding.EncodeToString(body)
		out.BodyBase64 = true
	}
	return out, nil
}

// ResolveURL returns the full URL (base plus enabled query params) for a
// config, matching what Send will request. It is used for history recording.
func ResolveURL(cfg model.RequestConfig) (string, error) {
	return buildURL(cfg.URL, cfg.Params)
}

func buildURL(baseURL string, params []model.QueryParam) (string, error) {
	u, err := url.Parse(strings.TrimSpace(baseURL))
	if err != nil {
		return "", fmt.Errorf("invalid URL: %w", err)
	}
	if u.Scheme == "" || u.Host == "" {
		return "", fmt.Errorf("invalid URL %q: scheme and host are required", baseURL)
	}
	if len(params) == 0 {
		return u.String(), nil
	}
	q := u.Query()
	for _, p := range params {
		if p.Enabled && p.Key != "" {
			q.Add(p.Key, p.Value)
		}
	}
	u.RawQuery = q.Encode()
	return u.String(), nil
}

func validateURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil {
		return fmt.Errorf("invalid URL: %w", err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return fmt.Errorf("unsupported URL scheme %q (only http and https are allowed)", u.Scheme)
	}
	if u.Host == "" {
		return fmt.Errorf("URL %q is missing a host", raw)
	}
	return nil
}

func resolveRedirect(base, location string) (string, error) {
	if strings.TrimSpace(location) == "" {
		return "", fmt.Errorf("redirect response has no Location header")
	}
	baseURL, err := url.Parse(base)
	if err != nil {
		return "", fmt.Errorf("resolve redirect: %w", err)
	}
	ref, err := url.Parse(location)
	if err != nil {
		return "", fmt.Errorf("invalid redirect Location %q: %w", location, err)
	}
	return baseURL.ResolveReference(ref).String(), nil
}

func isRedirect(code int) bool {
	switch code {
	case http.StatusMovedPermanently, http.StatusFound, http.StatusSeeOther,
		http.StatusTemporaryRedirect, http.StatusPermanentRedirect:
		return true
	}
	return false
}

func flattenHeaders(h http.Header) []model.HeaderKV {
	keys := make([]string, 0, len(h))
	for k := range h {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	out := make([]model.HeaderKV, 0, len(h))
	for _, k := range keys {
		for _, v := range h[k] {
			out = append(out, model.HeaderKV{Key: k, Value: v})
		}
	}
	return out
}

func wrapTransportError(err error) error {
	switch {
	case errors.Is(err, context.Canceled):
		return fmt.Errorf("request cancelled: %w", err)
	case errors.Is(err, context.DeadlineExceeded):
		return fmt.Errorf("request timed out: %w", err)
	}
	var dnsErr *net.DNSError
	if errors.As(err, &dnsErr) {
		return fmt.Errorf("DNS error: %w", err)
	}
	var opErr *net.OpError
	if errors.As(err, &opErr) {
		return fmt.Errorf("connection error: %w", err)
	}
	return fmt.Errorf("request failed: %w", err)
}

// secureDialContext returns a dialer that resolves the hostname, rejects any
// blocked address, and dials a validated IP directly. Dialing the IP (not the
// hostname) prevents DNS rebinding between resolution and connection.
func secureDialContext(timeout time.Duration) func(ctx context.Context, network, addr string) (net.Conn, error) {
	dialer := &net.Dialer{Timeout: timeout, KeepAlive: 30 * time.Second}
	return func(ctx context.Context, network, addr string) (net.Conn, error) {
		host, port, err := net.SplitHostPort(addr)
		if err != nil {
			return nil, err
		}
		addrs, err := net.DefaultResolver.LookupIPAddr(ctx, host)
		if err != nil {
			return nil, err
		}
		if len(addrs) == 0 {
			return nil, fmt.Errorf("no addresses resolved for %s", host)
		}
		for _, a := range addrs {
			if blockedIP(a.IP) {
				return nil, fmt.Errorf("blocked address %s resolves to %s", host, a.IP)
			}
		}
		return dialer.DialContext(ctx, network, net.JoinHostPort(addrs[0].IP.String(), port))
	}
}

func blockedIP(ip net.IP) bool {
	if ip == nil {
		return true
	}
	if ip.IsLoopback() || ip.IsPrivate() || ip.IsUnspecified() ||
		ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() ||
		ip.IsMulticast() || ip.IsInterfaceLocalMulticast() {
		return true
	}
	return isCloudMetadata(ip)
}

func isCloudMetadata(ip net.IP) bool {
	return ip.Equal(net.IPv4(169, 254, 169, 254)) || ip.Equal(net.ParseIP("fd00:ec2::254"))
}
