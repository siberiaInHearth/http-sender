package config

import (
	"errors"
	"fmt"
	"net"
	"os"
	"strconv"
	"syscall"
)

// Port ranges. These are the single source of truth for allowed ports.
// The frontend (Vite) and backend (Go HTTP server) each have their own
// minimum, per the project specification. They must never be lowered.
const (
	FrontendMinPort     = 5180
	FrontendDefaultPort = 5180

	BackendMinPort     = 8190
	BackendDefaultPort = 8190

	// DefaultBackendHost binds the backend to loopback only by default so the
	// web mode does not become an open proxy on the local network.
	DefaultBackendHost = "127.0.0.1"

	// maxPortAttempts bounds the upward search for a free port.
	maxPortAttempts = 1000
)

// ErrPortBelowRange is returned when an explicitly configured port is lower
// than the minimum allowed for that service.
type ErrPortBelowRange struct {
	Kind string
	Port int
	Min  int
}

func (e ErrPortBelowRange) Error() string {
	return fmt.Sprintf("%s port %d is below the minimum allowed port %d", e.Kind, e.Port, e.Min)
}

// Listen binds a TCP listener on host starting at startPort and incrementing
// until a free port is found. Binding immediately (rather than checking then
// binding) removes the race between the availability check and the actual
// listen. It returns the listener and the port it bound to.
func Listen(host string, startPort int) (net.Listener, int, error) {
	for port := startPort; port < startPort+maxPortAttempts; port++ {
		addr := net.JoinHostPort(host, strconv.Itoa(port))
		ln, err := net.Listen("tcp", addr)
		if err == nil {
			return ln, port, nil
		}
		if !isAddrInUse(err) {
			return nil, 0, fmt.Errorf("listen on %s: %w", addr, err)
		}
	}
	return nil, 0, fmt.Errorf("no free port available from %d upward", startPort)
}

func isAddrInUse(err error) bool {
	return errors.Is(err, syscall.EADDRINUSE)
}

// FrontendPortFromEnv resolves the frontend (Vite dev server) port from the
// environment, enforcing the minimum range.
func FrontendPortFromEnv() (int, error) {
	return portFromEnv("HTTP_SENDER_FRONTEND_PORT", FrontendDefaultPort, FrontendMinPort)
}

// BackendPortFromEnv resolves the backend (Go HTTP server) port from the
// environment, enforcing the minimum range.
func BackendPortFromEnv() (int, error) {
	return portFromEnv("HTTP_SENDER_BACKEND_PORT", BackendDefaultPort, BackendMinPort)
}

// BackendHostFromEnv resolves the backend listen host from the environment.
func BackendHostFromEnv() string {
	if h := os.Getenv("HTTP_SENDER_BACKEND_HOST"); h != "" {
		return h
	}
	return DefaultBackendHost
}

func portFromEnv(key string, def, min int) (int, error) {
	v := os.Getenv(key)
	if v == "" {
		return def, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return 0, fmt.Errorf("%s must be an integer, got %q", key, v)
	}
	if n < min {
		return 0, ErrPortBelowRange{Kind: key, Port: n, Min: min}
	}
	return n, nil
}
