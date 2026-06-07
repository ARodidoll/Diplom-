package monitoring

import (
	"context"
	"fmt"
	"time"

	"diplom/backend/internal/metrics"
)

type Thresholds struct {
	MaxErrorRatePct float64
	MaxLatencyP95Ms float64
	MaxPodRestarts  int
}

type Rollbacker interface {
	Trigger(ctx context.Context, reason string) error
}

type Notifier interface {
	Notify(ctx context.Context, title string, body string) error
}

type Engine struct {
	metrics    *metrics.Service
	thresholds Thresholds
	window     time.Duration
	interval   time.Duration
	notifier   Notifier
}

func NewEngine(metricsSvc *metrics.Service, t Thresholds, window time.Duration, interval time.Duration, notifier Notifier) *Engine {
	if window <= 0 {
		window = 5 * time.Minute
	}
	if interval <= 0 {
		interval = 30 * time.Second
	}
	if t.MaxErrorRatePct <= 0 {
		t.MaxErrorRatePct = 5
	}
	if t.MaxLatencyP95Ms <= 0 {
		t.MaxLatencyP95Ms = 2000
	}
	if t.MaxPodRestarts <= 0 {
		t.MaxPodRestarts = 3
	}
	return &Engine{metrics: metricsSvc, thresholds: t, window: window, interval: interval, notifier: notifier}
}

type MonitorInput struct {
	ProjectID    string
	Namespace    string
	AppName      string
	DeploymentID string
}

func (e *Engine) RunWindow(ctx context.Context, in MonitorInput, rb Rollbacker) {
	if e.metrics == nil {
		return
	}

	deadline := time.Now().Add(e.window)
	ticker := time.NewTicker(e.interval)
	defer ticker.Stop()

	for {
		if time.Now().After(deadline) {
			return
		}

		snapshot, err := e.metrics.CollectAndStore(ctx, in.ProjectID, in.Namespace, in.AppName)
		if err == nil {
			degraded, reason := e.isDegraded(snapshot)
			if degraded {
				if rb != nil {
					_ = rb.Trigger(ctx, reason)
				}
				if e.notifier != nil {
					_ = e.notifier.Notify(ctx, "Service degraded: auto-rollback triggered", fmt.Sprintf("deployment=%s project=%s reason=%s", in.DeploymentID, in.ProjectID, reason))
				}
				return
			}
		}

		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (e *Engine) isDegraded(s metrics.Snapshot) (bool, string) {
	if s.ErrorRate > e.thresholds.MaxErrorRatePct {
		return true, fmt.Sprintf("error_rate_5xx_too_high: %.2f%%", s.ErrorRate)
	}
	if s.LatencyP95Ms > e.thresholds.MaxLatencyP95Ms {
		return true, fmt.Sprintf("latency_p95_too_high: %.0fms", s.LatencyP95Ms)
	}
	if s.PodRestarts > e.thresholds.MaxPodRestarts {
		return true, fmt.Sprintf("pod_restarts_too_high: %d", s.PodRestarts)
	}
	if s.ReadinessFailed {
		return true, "readiness_probe_failed"
	}
	return false, ""
}
