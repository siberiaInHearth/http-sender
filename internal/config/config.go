package config

import (
	"fmt"
	"os"
	"path/filepath"
)

const dbFileName = "http_sender.db"

// Config holds the centralized, resolved configuration for a single mode
// (desktop or web). It is assembled once at startup and passed to the
// components that need addresses and paths, so no other package hardcodes
// a port or path.
type Config struct {
	// FrontendPort is the Vite dev server port (desktop dev mode only).
	FrontendPort int
	// BackendPort is the desired Go HTTP server port (web mode).
	BackendPort int
	// BackendHost is the host the Go HTTP server binds to (web mode).
	BackendHost string
	// DBPath is the resolved SQLite database file path.
	DBPath string
	// AllowPrivateNetwork controls whether the HTTP engine may connect to
	// loopback/private/link-local addresses. Desktop allows it; web blocks it.
	AllowPrivateNetwork bool
}

// DesktopConfig builds the configuration for the desktop (Wails) mode.
func DesktopConfig() (*Config, error) {
	frontendPort, err := FrontendPortFromEnv()
	if err != nil {
		return nil, err
	}
	return &Config{
		FrontendPort:        frontendPort,
		BackendPort:         BackendDefaultPort,
		BackendHost:         DefaultBackendHost,
		DBPath:              DesktopDBPath(),
		AllowPrivateNetwork: true,
	}, nil
}

// WebConfig builds the configuration for the web server mode.
func WebConfig() (*Config, error) {
	backendPort, err := BackendPortFromEnv()
	if err != nil {
		return nil, err
	}
	return &Config{
		FrontendPort:        FrontendDefaultPort,
		BackendPort:         backendPort,
		BackendHost:         BackendHostFromEnv(),
		DBPath:              WebDBPath(),
		AllowPrivateNetwork: false,
	}, nil
}

// DesktopDBPath resolves the SQLite path for the desktop app. An explicit
// environment override always wins; otherwise it uses the user's per-app
// config directory.
func DesktopDBPath() string {
	if p := envDBPath(); p != "" {
		return p
	}
	dir, err := os.UserConfigDir()
	if err != nil || dir == "" {
		return filepath.Join("data", dbFileName)
	}
	return filepath.Join(dir, "http-sender", dbFileName)
}

// WebDBPath resolves the SQLite path for the web server. An explicit
// environment override always wins; otherwise it uses a local project
// directory, which is convenient during development.
func WebDBPath() string {
	if p := envDBPath(); p != "" {
		return p
	}
	return filepath.Join("data", dbFileName)
}

func envDBPath() string {
	if p := os.Getenv("HTTP_SENDER_DB_PATH"); p != "" {
		return p
	}
	if d := os.Getenv("HTTP_SENDER_DATA_DIR"); d != "" {
		return filepath.Join(d, dbFileName)
	}
	return ""
}

// Validate ensures the resolved configuration is usable before any service
// starts. It is called at the top of each entrypoint.
func (c *Config) Validate() error {
	if c.FrontendPort != 0 && c.FrontendPort < FrontendMinPort {
		return ErrPortBelowRange{Kind: "frontend", Port: c.FrontendPort, Min: FrontendMinPort}
	}
	if c.BackendPort != 0 && c.BackendPort < BackendMinPort {
		return ErrPortBelowRange{Kind: "backend", Port: c.BackendPort, Min: BackendMinPort}
	}
	if c.DBPath == "" {
		return fmt.Errorf("database path is empty")
	}
	return nil
}
