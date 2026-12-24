package http

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"example.com/mvpci/internal/inspects"
	"example.com/mvpci/internal/logger"
	"example.com/mvpci/internal/runtime"
)

type httpRuntimeBenchmarkMode struct {
	name       string
	accessLogs bool
	inspect    bool
}

type noopRuntimeBenchmarkPublisher struct{}

func (noopRuntimeBenchmarkPublisher) Publish(inspects.Record) {}

func BenchmarkHTTPRuntimeModes(b *testing.B) {
	req := httptest.NewRequest(http.MethodGet, "/-/health", nil)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("X-Request-ID", "bench-health-123")

	modes := []httpRuntimeBenchmarkMode{
		{
			name:       "baseline",
			accessLogs: false,
			inspect:    false,
		},
		{
			name:       "logging_only",
			accessLogs: true,
			inspect:    false,
		},
		{
			name:       "inspect_only",
			accessLogs: false,
			inspect:    true,
		},
		{
			name:       "full_stack",
			accessLogs: true,
			inspect:    true,
		},
	}

	b.Run("health_route", func(b *testing.B) {
		for _, mode := range modes {
			mode := mode
			b.Run(mode.name, func(b *testing.B) {
				handler := newHTTPRuntimeBenchmarkServer(b, mode)
				b.ReportAllocs()
				b.ResetTimer()

				for i := 0; i < b.N; i++ {
					rec := httptest.NewRecorder()
					handler.ServeHTTP(rec, req)
					if rec.Code != http.StatusOK {
						b.Fatalf("unexpected status code: got %d want %d", rec.Code, http.StatusOK)
					}
				}
			})
		}
	})
}

// newHTTPRuntimeBenchmarkServer isolates each benchmark mode's optional runtime dependencies.
func newHTTPRuntimeBenchmarkServer(b *testing.B, mode httpRuntimeBenchmarkMode) http.Handler {
	b.Helper()

	if mode.accessLogs {
		b.Setenv("HTTP_ACCESS_LOG_ENABLED", "true")
	} else {
		b.Setenv("HTTP_ACCESS_LOG_ENABLED", "false")
	}

	inspectManager := inspects.NewManager()
	if mode.inspect {
		inspectManager = inspects.NewManager()
		inspectManager.SetPublisher(noopRuntimeBenchmarkPublisher{})
		inspectManager.SetPublishOnly(true)
	}

	s := NewServer(
		logger.NewSilentLogger(),
		runtime.NewTimeouts(),
		nil,
		nil,
		nil,
		newTestMaintenanceState(b),
		inspectManager,
	)
	server, err := s.bootstrap("")
	if err != nil {
		b.Fatalf("bootstrap server: %v", err)
	}
	return server
}
