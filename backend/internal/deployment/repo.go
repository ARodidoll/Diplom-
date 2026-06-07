package deployment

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

type CreateInput struct {
	ProjectID      string
	Status         string
	Version        *string
	ImageTag       *string
	CommitSHA      *string
	Namespace      *string
	URL            *string
	HealthStatus   *string
	GitOpsCommit   *string
	ArgoCDApp      *string
	RollbackOfID   *string
	RollbackReason *string
	AutoRollback   bool
}

func (r *Repo) Create(ctx context.Context, in CreateInput) (Deployment, error) {
	q := `
INSERT INTO deployments (project_id, status, version, image_tag, commit_sha, namespace, url, health_status, gitops_commit, argocd_app, rollback_of_id, rollback_reason, auto_rollback)
VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13)
RETURNING id, project_id, status, version, image_tag, commit_sha, namespace, url, health_status, gitops_commit, argocd_app, rollback_of_id, rollback_reason, auto_rollback, created_at, completed_at
`
	var d Deployment
	cctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := r.db.QueryRowxContext(cctx, q, in.ProjectID, in.Status, in.Version, in.ImageTag, in.CommitSHA, in.Namespace, in.URL, in.HealthStatus, in.GitOpsCommit, in.ArgoCDApp, in.RollbackOfID, in.RollbackReason, in.AutoRollback).StructScan(&d); err != nil {
		return Deployment{}, err
	}
	return d, nil
}

func (r *Repo) ListByProject(ctx context.Context, projectID string) ([]Deployment, error) {
	q := `
SELECT id, project_id, status, version, image_tag, commit_sha, namespace, url, health_status, gitops_commit, argocd_app, rollback_of_id, rollback_reason, auto_rollback, created_at, completed_at
FROM deployments
WHERE project_id=$1
ORDER BY created_at DESC
`
	var out []Deployment
	cctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := r.db.SelectContext(cctx, &out, q, projectID); err != nil {
		return nil, err
	}
	return out, nil
}

func (r *Repo) GetByID(ctx context.Context, deploymentID string) (Deployment, error) {
	q := `
SELECT id, project_id, status, version, image_tag, commit_sha, namespace, url, health_status, gitops_commit, argocd_app, rollback_of_id, rollback_reason, auto_rollback, created_at, completed_at
FROM deployments
WHERE id=$1
`
	var d Deployment
	cctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := r.db.GetContext(cctx, &d, q, deploymentID); err != nil {
		return Deployment{}, err
	}
	return d, nil
}

func (r *Repo) UpdateStatus(ctx context.Context, deploymentID, status string, health *string, completedAt *time.Time) error {
	q := `
UPDATE deployments
SET status=$1, health_status=$2, completed_at=$3
WHERE id=$4
`
	cctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	_, err := r.db.ExecContext(cctx, q, status, health, completedAt, deploymentID)
	return err
}

func (r *Repo) GetLatestSuccessfulByProject(ctx context.Context, projectID string) (Deployment, error) {
	q := `
SELECT id, project_id, status, version, image_tag, commit_sha, namespace, url, health_status, gitops_commit, argocd_app, rollback_of_id, rollback_reason, auto_rollback, created_at, completed_at
FROM deployments
WHERE project_id=$1 AND status='healthy'
ORDER BY created_at DESC
LIMIT 1
`
	var d Deployment
	cctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := r.db.GetContext(cctx, &d, q, projectID); err != nil {
		return Deployment{}, err
	}
	return d, nil
}

func (r *Repo) MarkRollback(ctx context.Context, deploymentID string, rollbackReason string, autoRollback bool, completedAt *time.Time) error {
	q := `
UPDATE deployments
SET status='rolled_back', rollback_reason=$1, auto_rollback=$2, completed_at=$3
WHERE id=$4
`
	cctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	_, err := r.db.ExecContext(cctx, q, rollbackReason, autoRollback, completedAt, deploymentID)
	return err
}
