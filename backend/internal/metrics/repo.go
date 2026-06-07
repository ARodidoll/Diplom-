package metrics

import (
	"context"
	"time"

	"github.com/jmoiron/sqlx"
)

type Repo struct {
	db *sqlx.DB
}

func NewRepo(db *sqlx.DB) *Repo {
	return &Repo{db: db}
}

func (r *Repo) Insert(ctx context.Context, s Snapshot) error {
	q := `
INSERT INTO metrics (project_id, cpu_usage, memory_usage, request_rate, error_rate, latency_p95_ms, pod_restarts, readiness_failed)
VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
`
	cctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	_, err := r.db.ExecContext(cctx, q, s.ProjectID, s.CPUUsage, s.MemoryUsage, s.RequestRate, s.ErrorRate, s.LatencyP95Ms, s.PodRestarts, s.ReadinessFailed)
	return err
}

func (r *Repo) LatestByProject(ctx context.Context, projectID string) (Snapshot, error) {
	q := `
SELECT project_id, cpu_usage, memory_usage, request_rate, error_rate, latency_p95_ms, pod_restarts, readiness_failed, created_at
FROM metrics
WHERE project_id=$1
ORDER BY created_at DESC
LIMIT 1
`
	var out Snapshot
	cctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := r.db.GetContext(cctx, &out, q, projectID); err != nil {
		return Snapshot{}, err
	}
	return out, nil
}

func (r *Repo) ListRecentByProject(ctx context.Context, projectID string, limit int) ([]Snapshot, error) {
	if limit <= 0 {
		limit = 30
	}
	q := `
SELECT project_id, cpu_usage, memory_usage, request_rate, error_rate, latency_p95_ms, pod_restarts, readiness_failed, created_at
FROM metrics
WHERE project_id=$1
ORDER BY created_at DESC
LIMIT $2
`
	var out []Snapshot
	cctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := r.db.SelectContext(cctx, &out, q, projectID, limit); err != nil {
		return nil, err
	}
	return out, nil
}
