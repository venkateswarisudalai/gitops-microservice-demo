package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRootHandler(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()

	rootHandler(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}

	var body map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("response is not valid JSON: %v", err)
	}
	if body["service"] != "gitops-microservice-demo" {
		t.Errorf("unexpected service field: %q", body["service"])
	}
}

func TestHealthAndReady(t *testing.T) {
	for _, tc := range []struct {
		name    string
		handler http.HandlerFunc
		want    string
	}{
		{"healthz", healthHandler, "ok"},
		{"readyz", readyHandler, "ready"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			tc.handler(rec, httptest.NewRequest(http.MethodGet, "/"+tc.name, nil))
			if rec.Code != http.StatusOK {
				t.Fatalf("%s: expected 200, got %d", tc.name, rec.Code)
			}
			var body map[string]string
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatalf("%s: invalid JSON: %v", tc.name, err)
			}
			if body["status"] != tc.want {
				t.Errorf("%s: expected status %q, got %q", tc.name, tc.want, body["status"])
			}
		})
	}
}

func TestMetricsExposition(t *testing.T) {
	// Drive one instrumented request so the counter is non-zero.
	instrument(rootHandler)(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/", nil))

	rec := httptest.NewRecorder()
	metricsHandler(rec, httptest.NewRequest(http.MethodGet, "/metrics", nil))

	out := rec.Body.String()
	for _, want := range []string{
		"# TYPE app_requests_total counter",
		"app_requests_total ",
		"# TYPE app_requests_in_flight gauge",
		"app_build_info{",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("metrics output missing %q\n---\n%s", want, out)
		}
	}
}

func TestGetenv(t *testing.T) {
	if got := getenv("DEFINITELY_UNSET_VAR_XYZ", "fallback"); got != "fallback" {
		t.Errorf("expected fallback, got %q", got)
	}
	t.Setenv("SET_VAR", "real")
	if got := getenv("SET_VAR", "fallback"); got != "real" {
		t.Errorf("expected real, got %q", got)
	}
}
