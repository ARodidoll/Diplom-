package metrics

import (
	"fmt"
	"net/http"
	"sync/atomic"
	"time"

	"github.com/gin-gonic/gin"
)

type HTTPMonitor struct {
	requestTotal uint64
	errorTotal   uint64
	latencyMsSum uint64
}

func NewHTTPMonitor() *HTTPMonitor {
	return &HTTPMonitor{}
}

func (m *HTTPMonitor) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()

		status := c.Writer.Status()
		atomic.AddUint64(&m.requestTotal, 1)
		if status >= 500 {
			atomic.AddUint64(&m.errorTotal, 1)
		}
		atomic.AddUint64(&m.latencyMsSum, uint64(time.Since(start).Milliseconds()))
	}
}

func (m *HTTPMonitor) ServeHTTP(w http.ResponseWriter, _ *http.Request) {
	req := atomic.LoadUint64(&m.requestTotal)
	errCount := atomic.LoadUint64(&m.errorTotal)
	latSum := atomic.LoadUint64(&m.latencyMsSum)

	avgLatency := 0.0
	if req > 0 {
		avgLatency = float64(latSum) / float64(req)
	}
	errorRate := 0.0
	if req > 0 {
		errorRate = (float64(errCount) / float64(req)) * 100
	}

	w.Header().Set("Content-Type", "text/plain; version=0.0.4")
	_, _ = fmt.Fprintf(w, "# HELP backend_http_requests_total Total HTTP requests.\n")
	_, _ = fmt.Fprintf(w, "# TYPE backend_http_requests_total counter\n")
	_, _ = fmt.Fprintf(w, "backend_http_requests_total %d\n", req)
	_, _ = fmt.Fprintf(w, "# HELP backend_http_errors_total Total HTTP 5xx responses.\n")
	_, _ = fmt.Fprintf(w, "# TYPE backend_http_errors_total counter\n")
	_, _ = fmt.Fprintf(w, "backend_http_errors_total %d\n", errCount)
	_, _ = fmt.Fprintf(w, "# HELP backend_http_latency_ms_avg Average request latency in ms.\n")
	_, _ = fmt.Fprintf(w, "# TYPE backend_http_latency_ms_avg gauge\n")
	_, _ = fmt.Fprintf(w, "backend_http_latency_ms_avg %.3f\n", avgLatency)
	_, _ = fmt.Fprintf(w, "# HELP backend_http_error_rate_pct Error rate in percent.\n")
	_, _ = fmt.Fprintf(w, "# TYPE backend_http_error_rate_pct gauge\n")
	_, _ = fmt.Fprintf(w, "backend_http_error_rate_pct %.3f\n", errorRate)
}
