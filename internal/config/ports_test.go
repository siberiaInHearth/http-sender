package config

import (
	"net"
	"strconv"
	"testing"
)

func TestListenBindsAtOrAboveStart(t *testing.T) {
	ln, port, err := Listen("127.0.0.1", BackendMinPort)
	if err != nil {
		t.Fatalf("Listen: %v", err)
	}
	defer ln.Close()
	if port < BackendMinPort {
		t.Fatalf("port %d below min %d", port, BackendMinPort)
	}
	if port != BackendMinPort {
		t.Fatalf("expected to bind the preferred port %d, got %d", BackendMinPort, port)
	}
}

func TestListenSkipsBusyPort(t *testing.T) {
	// Occupy the preferred port, then verify the next one is chosen.
	occupied, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	// Rebind on a known free port in range for the test.
	start := occupied.Addr().(*net.TCPAddr).Port
	occupied.Close()

	// Occupy `start`, then Listen must return start+1.
	first, err := net.Listen("tcp", addr(start))
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close()

	ln, port, err := Listen("127.0.0.1", start)
	if err != nil {
		t.Fatalf("Listen: %v", err)
	}
	defer ln.Close()
	if port != start+1 {
		t.Fatalf("expected port %d, got %d", start+1, port)
	}
}

func TestPortBelowRangeRejected(t *testing.T) {
	t.Setenv("HTTP_SENDER_BACKEND_PORT", "8080")
	_, err := BackendPortFromEnv()
	if err == nil {
		t.Fatal("expected error for port below range")
	}
	if _, ok := err.(ErrPortBelowRange); !ok {
		t.Fatalf("expected ErrPortBelowRange, got %T: %v", err, err)
	}
}

func TestPortBelowFrontendRangeRejected(t *testing.T) {
	t.Setenv("HTTP_SENDER_FRONTEND_PORT", "5173")
	_, err := FrontendPortFromEnv()
	if err == nil {
		t.Fatal("expected error for frontend port below range")
	}
}

func TestInvalidPortValue(t *testing.T) {
	t.Setenv("HTTP_SENDER_BACKEND_PORT", "not-a-number")
	_, err := BackendPortFromEnv()
	if err == nil {
		t.Fatal("expected error for non-integer port")
	}
}

func TestPortFromEnvDefault(t *testing.T) {
	t.Setenv("HTTP_SENDER_BACKEND_PORT", "")
	t.Setenv("HTTP_SENDER_FRONTEND_PORT", "")
	backend, err := BackendPortFromEnv()
	if err != nil {
		t.Fatal(err)
	}
	if backend != BackendDefaultPort {
		t.Fatalf("default backend port = %d", backend)
	}
	frontend, err := FrontendPortFromEnv()
	if err != nil {
		t.Fatal(err)
	}
	if frontend != FrontendDefaultPort {
		t.Fatalf("default frontend port = %d", frontend)
	}
}

func addr(port int) string {
	return net.JoinHostPort("127.0.0.1", strconv.Itoa(port))
}
