package metrics

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type Collector interface {
	Collect(ctx context.Context, namespace string, appName string) (Snapshot, error)
}

type PrometheusCollector struct {
	HTTP      *http.Client
	ServerURL string
}

type prometheusResponse struct {
	Status string `json:"status"`
	Data   struct {
		Result []struct {
			Value []any `json:"value"`
		} `json:"result"`
	} `json:"data"`
}

func NewPrometheusCollector(serverURL string) *PrometheusCollector {
	return &PrometheusCollector{
		HTTP:      &http.Client{Timeout: 10 * time.Second},
		ServerURL: strings.TrimRight(strings.TrimSpace(serverURL), "/"),
	}
}

func (p *PrometheusCollector) Collect(ctx context.Context, namespace string, appName string) (Snapshot, error) {
	if p.ServerURL == "" {
		return Snapshot{}, fmt.Errorf("prometheus_server_not_configured")
	}

	cpu := p.queryAny(ctx,
		fmt.Sprintf(`sum(rate(container_cpu_usage_seconds_total{namespace="%s",pod=~"%s-.*"}[2m])) * 100`, namespace, appName),
		fmt.Sprintf(`sum(rate(container_cpu_usage_seconds_total{pod=~"%s-.*"}[2m])) * 100`, appName),
	)

	memory := p.queryAny(ctx,
		fmt.Sprintf(`sum(container_memory_working_set_bytes{namespace="%s",pod=~"%s-.*"}) / 1024 / 1024`, namespace, appName),
		fmt.Sprintf(`sum(container_memory_working_set_bytes{pod=~"%s-.*"}) / 1024 / 1024`, appName),
	)

	reqRate := p.queryAny(ctx,
		fmt.Sprintf(`sum(rate(nginx_ingress_controller_requests{namespace="%s",service=~"%s.*"}[2m]))`, namespace, appName),
		`sum(rate(backend_http_requests_total[2m]))`,
	)

	errorRate := p.queryAny(ctx,
		fmt.Sprintf(`(sum(rate(nginx_ingress_controller_requests{namespace="%s",service=~"%s.*",status=~"5.."}[2m])) / clamp_min(sum(rate(nginx_ingress_controller_requests{namespace="%s",service=~"%s.*"}[2m])), 1)) * 100`, namespace, appName, namespace, appName),
		`backend_http_error_rate_pct`,
	)

	latencyP95 := p.queryAny(ctx,
		fmt.Sprintf(`histogram_quantile(0.95, sum(rate(nginx_ingress_controller_request_duration_seconds_bucket{namespace="%s",service=~"%s.*"}[5m])) by (le)) * 1000`, namespace, appName),
		`backend_http_latency_ms_avg`,
	)

	restarts := p.queryAny(ctx,
		fmt.Sprintf(`sum(kube_pod_container_status_restarts_total{namespace="%s",pod=~"%s-.*"})`, namespace, appName),
		fmt.Sprintf(`sum(kube_pod_container_status_restarts_total{pod=~"%s-.*"})`, appName),
	)

	readinessFailures := p.queryAny(ctx,
		fmt.Sprintf(`sum(kube_pod_status_ready{namespace="%s",condition="true",pod=~"%s-.*"} == 0)`, namespace, appName),
		fmt.Sprintf(`sum(kube_pod_status_ready{condition="true",pod=~"%s-.*"} == 0)`, appName),
	)

	return Snapshot{
		CPUUsage:        cpu,
		MemoryUsage:     memory,
		RequestRate:     reqRate,
		ErrorRate:       errorRate,
		LatencyP95Ms:    latencyP95,
		PodRestarts:     int(restarts),
		ReadinessFailed: readinessFailures > 0,
	}, nil
}

func (p *PrometheusCollector) queryAny(ctx context.Context, expressions ...string) float64 {
	for _, expr := range expressions {
		expr = strings.TrimSpace(expr)
		if expr == "" {
			continue
		}
		v, err := p.query(ctx, expr)
		if err == nil {
			return v
		}
	}
	return 0
}

func (p *PrometheusCollector) query(ctx context.Context, promQL string) (float64, error) {
	u, err := url.Parse(p.ServerURL + "/api/v1/query")
	if err != nil {
		return 0, err
	}
	q := u.Query()
	q.Set("query", promQL)
	u.RawQuery = q.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return 0, err
	}

	res, err := p.HTTP.Do(req)
	if err != nil {
		return 0, err
	}
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode >= 400 {
		return 0, fmt.Errorf("prometheus_query_failed")
	}

	var payload prometheusResponse
	if err := json.NewDecoder(res.Body).Decode(&payload); err != nil {
		return 0, err
	}
	if payload.Status != "success" || len(payload.Data.Result) == 0 || len(payload.Data.Result[0].Value) < 2 {
		return 0, fmt.Errorf("prometheus_empty_result")
	}

	raw, ok := payload.Data.Result[0].Value[1].(string)
	if !ok {
		return 0, fmt.Errorf("prometheus_parse_failed")
	}
	v, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		return 0, err
	}
	if v < 0 {
		return 0, nil
	}
	return v, nil
}
