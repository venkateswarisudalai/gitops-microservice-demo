// Command server is a small, cloud-native HTTP service used to demonstrate a
// production-shaped DevOps pipeline: containerization, Kubernetes/Helm
// deployment, CI/CD and Prometheus observability.
//
// It intentionally has zero third-party dependencies so the build is fast and
// the resulting container image is tiny. The Prometheus exposition format is
// simple enough to emit by hand.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"sync/atomic"
	"syscall"
	"time"
)

// Build metadata. Overridden at build time via -ldflags, e.g.
//
//	go build -ldflags "-X main.version=v1.2.3 -X main.commit=abc123"
var (
	version = "dev"
	commit  = "none"
)

// metrics holds the process-wide counters exposed at /metrics.
type metrics struct {
	requestsTotal atomic.Int64
	inFlight      atomic.Int64
}

var m = &metrics{}

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	slog.SetDefault(logger)

	addr := getenv("LISTEN_ADDR", ":8080")

	mux := http.NewServeMux()
	mux.HandleFunc("/", instrument(rootHandler))
	mux.HandleFunc("/healthz", healthHandler) // liveness: is the process up?
	mux.HandleFunc("/readyz", readyHandler)   // readiness: can it serve traffic?
	mux.HandleFunc("/metrics", metricsHandler)

	srv := &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	// Start the server in the background so main can block on shutdown signals.
	go func() {
		slog.Info("server starting", "addr", addr, "version", version, "commit", commit)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("server failed", "err", err)
			os.Exit(1)
		}
	}()

	// Graceful shutdown: Kubernetes sends SIGTERM before removing the pod.
	// Draining in-flight requests avoids dropped connections during rollouts.
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	slog.Info("shutdown signal received, draining connections")
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		slog.Error("graceful shutdown failed", "err", err)
		os.Exit(1)
	}
	slog.Info("shutdown complete")
}

// instrument wraps a handler to track total and in-flight request counts.
func instrument(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		m.requestsTotal.Add(1)
		m.inFlight.Add(1)
		defer m.inFlight.Add(-1)
		next(w, r)
	}
}

func rootHandler(w http.ResponseWriter, r *http.Request) {
	host, _ := os.Hostname()
	writeJSON(w, http.StatusOK, map[string]string{
		"service": "gitops-microservice-demo",
		"version": version,
		"commit":  commit,
		"host":    host,
		"message": "hello from a cloud-native pod",
	})
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func readyHandler(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
}

// metricsHandler emits a minimal but valid Prometheus exposition payload.
func metricsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; version=0.0.4")
	fmt.Fprintf(w, "# HELP app_requests_total Total number of HTTP requests served.\n")
	fmt.Fprintf(w, "# TYPE app_requests_total counter\n")
	fmt.Fprintf(w, "app_requests_total %d\n", m.requestsTotal.Load())
	fmt.Fprintf(w, "# HELP app_requests_in_flight Current number of in-flight HTTP requests.\n")
	fmt.Fprintf(w, "# TYPE app_requests_in_flight gauge\n")
	fmt.Fprintf(w, "app_requests_in_flight %d\n", m.inFlight.Load())
	fmt.Fprintf(w, "# HELP app_build_info Build metadata exposed as a labeled constant.\n")
	fmt.Fprintf(w, "# TYPE app_build_info gauge\n")
	fmt.Fprintf(w, "app_build_info{version=%q,commit=%q} 1\n", version, commit)
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func getenv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}
