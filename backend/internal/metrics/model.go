package metrics

import "time"

type Snapshot struct {
	ProjectID       string    `db:"project_id" json:"project_id"`
	CPUUsage        float64   `db:"cpu_usage" json:"cpu_usage"`
	MemoryUsage     float64   `db:"memory_usage" json:"memory_usage"`
	RequestRate     float64   `db:"request_rate" json:"request_rate"`
	ErrorRate       float64   `db:"error_rate" json:"error_rate"`
	LatencyP95Ms    float64   `db:"latency_p95_ms" json:"latency_p95_ms"`
	PodRestarts     int       `db:"pod_restarts" json:"pod_restarts"`
	ReadinessFailed bool      `db:"readiness_failed" json:"readiness_failed"`
	Timestamp       time.Time `db:"created_at" json:"timestamp"`
}

type APIResponse struct {
	CPUUsage      float64    `json:"cpu_usage"`
	MemoryUsage   float64    `json:"memory_usage"`
	RequestRate   float64    `json:"request_rate"`
	ErrorRate     float64    `json:"error_rate"`
	LatencyP95Ms  float64    `json:"latency_p95_ms"`
	PodRestarts   int        `json:"pod_restarts"`
	UpdatedAt     *time.Time `json:"updated_at,omitempty"`
	WindowSamples []Snapshot `json:"samples"`
}
