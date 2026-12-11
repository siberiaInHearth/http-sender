package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"http-sender/internal/config"
	"http-sender/internal/engine"
	"http-sender/internal/service"
	"http-sender/internal/storage"
	"http-sender/internal/web"
)

func main() {
	cfg, err := config.WebConfig()
	if err != nil {
		log.Fatalf("config: %v", err)
	}
	if err := cfg.Validate(); err != nil {
		log.Fatalf("config: %v", err)
	}

	store, err := storage.Open(cfg.DBPath)
	if err != nil {
		log.Fatalf("storage: %v", err)
	}
	defer store.Close()

	eng := engine.New(engine.Options{AllowPrivate: cfg.AllowPrivateNetwork})
	svc := service.New(eng, store)
	srv := web.New(svc, web.FrontendDir())

	// Bind first, then serve, so the reported port is the one actually held.
	ln, port, err := config.Listen(cfg.BackendHost, cfg.BackendPort)
	if err != nil {
		log.Fatalf("backend: %v", err)
	}

	addr := net.JoinHostPort(cfg.BackendHost, fmt.Sprintf("%d", port))
	log.Println("HTTP Sender starting...")
	log.Println()
	log.Printf("Backend:  http://%s", addr)
	log.Printf("Database: %s", cfg.DBPath)
	log.Println()
	log.Println("Application started successfully.")

	serverErr := make(chan error, 1)
	go func() {
		serverErr <- srv.Serve(ln)
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	select {
	case sig := <-stop:
		log.Printf("Received %s, shutting down...", sig)
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := srv.Shutdown(ctx); err != nil {
			log.Printf("shutdown: %v", err)
		}
	case err := <-serverErr:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server: %v", err)
		}
	}
}
