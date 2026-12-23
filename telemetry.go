package djonggo

import (
	"fmt"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"
)

// routeMetric aggregates per-route HTTP status counts and cumulative duration.
type routeMetric struct {
	method         string
	path           string
	statusCounts   map[int]uint64
	durationSumSec float64
}

// Telemetry collects thread-safe HTTP request counts, error totals, and latency
// sums and renders them in Prometheus text exposition format.
type Telemetry struct {
	mu             sync.Mutex
	totalRequests  uint64
	totalErrors    uint64
	durationSumSec float64
	byRoute        map[string]*routeMetric
}

// NewTelemetry creates a new Telemetry collector.
func NewTelemetry() *Telemetry {
	return &Telemetry{
		byRoute: make(map[string]*routeMetric),
	}
}

// Middleware returns a DjongGO middleware that records request metrics.
func (t *Telemetry) Middleware() Middleware {
	return func(c *Context, next func()) {
		start := time.Now()
		next()
		elapsed := time.Since(start).Seconds()
		status := c.StatusCode()
		method := c.Request.Method
		path := c.Request.URL.Path

		t.mu.Lock()
		t.totalRequests++
		if status >= 500 {
			t.totalErrors++
		}
		t.durationSumSec += elapsed

		key := method + " " + path
		rm, ok := t.byRoute[key]
		if !ok {
			rm = &routeMetric{
				method:       method,
				path:         path,
				statusCounts: make(map[int]uint64),
			}
			t.byRoute[key] = rm
		}
		rm.statusCounts[status]++
		rm.durationSumSec += elapsed
		t.mu.Unlock()
	}
}

// escapePromLabel escapes backslashes, quotes, and newlines for Prometheus label values.
func escapePromLabel(v string) string {
	r := strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", `\n`)
	return r.Replace(v)
}

// RenderPrometheus renders all collected metrics in Prometheus text exposition format.
func (t *Telemetry) RenderPrometheus() string {
	t.mu.Lock()
	defer t.mu.Unlock()

	var b strings.Builder
	b.WriteString("# HELP djong_http_requests_total Total number of HTTP requests processed.\n")
	b.WriteString("# TYPE djong_http_requests_total counter\n")
	b.WriteString(fmt.Sprintf("djong_http_requests_total %d\n", t.totalRequests))

	b.WriteString("# HELP djong_http_errors_total Total number of HTTP 5xx responses.\n")
	b.WriteString("# TYPE djong_http_errors_total counter\n")
	b.WriteString(fmt.Sprintf("djong_http_errors_total %d\n", t.totalErrors))

	b.WriteString("# HELP djong_http_request_duration_seconds_sum Cumulative HTTP request duration in seconds.\n")
	b.WriteString("# TYPE djong_http_request_duration_seconds_sum counter\n")
	b.WriteString(fmt.Sprintf("djong_http_request_duration_seconds_sum %.6f\n", t.durationSumSec))

	if len(t.byRoute) > 0 {
		b.WriteString("# HELP djong_http_route_requests_total HTTP requests partitioned by method, path, and status.\n")
		b.WriteString("# TYPE djong_http_route_requests_total counter\n")

		keys := make([]string, 0, len(t.byRoute))
		for k := range t.byRoute {
			keys = append(keys, k)
		}
		sort.Strings(keys)

		for _, k := range keys {
			rm := t.byRoute[k]
			statuses := make([]int, 0, len(rm.statusCounts))
			for code := range rm.statusCounts {
				statuses = append(statuses, code)
			}
			sort.Ints(statuses)
			for _, code := range statuses {
				b.WriteString(fmt.Sprintf(
					"djong_http_route_requests_total{method=\"%s\",path=\"%s\",status=\"%d\"} %d\n",
					escapePromLabel(rm.method),
					escapePromLabel(rm.path),
					code,
					rm.statusCounts[code],
				))
			}
		}
	}

	return b.String()
}

// EnableTelemetry attaches the Telemetry middleware to the App and exposes
// Prometheus metrics at GET /__djong/metrics.
func (a *App) EnableTelemetry() *App {
	if a.Telemetry == nil {
		a.Telemetry = NewTelemetry()
	}
	a.Use(a.Telemetry.Middleware())
	a.Get("/__djong/metrics", func(c *Context) {
		c.SetHeader("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
		c.Status = http.StatusOK
		c.Writer.WriteHeader(http.StatusOK)
		_, _ = c.Writer.Write([]byte(a.Telemetry.RenderPrometheus()))
	})
	return a
}
