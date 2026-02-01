package observability

import (
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

// MetricsMiddleware wraps an HTTP handler to collect Prometheus metrics.
// It records request counts by endpoint and status code, and request latencies.
func MetricsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// Create a response writer wrapper to capture status code
		ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)

		// Call the next handler
		next.ServeHTTP(ww, r)

		// Record metrics after request is complete
		duration := time.Since(start).Seconds()
		endpoint := r.URL.Path
		method := r.Method
		statusCode := strconv.Itoa(ww.Status())

		// Try to get the chi route pattern if available
		if chiCtx := chi.RouteContext(r.Context()); chiCtx != nil {
			if pattern := chiCtx.RoutePattern(); pattern != "" {
				endpoint = pattern
			}
		}

		// Record request count
		HTTPRequestsTotal.WithLabelValues(endpoint, method, statusCode).Inc()

		// Record request duration
		HTTPRequestDuration.WithLabelValues(endpoint, method).Observe(duration)
	})
}
