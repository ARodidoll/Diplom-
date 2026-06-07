package deployment

import "time"

type Deployment struct {
	ID             string     `db:"id" json:"id"`
	ProjectID      string     `db:"project_id" json:"project_id"`
	Status         string     `db:"status" json:"status"`
	Version        *string    `db:"version" json:"version"`
	ImageTag       *string    `db:"image_tag" json:"image_tag"`
	CommitSHA      *string    `db:"commit_sha" json:"commit_sha"`
	Namespace      *string    `db:"namespace" json:"namespace"`
	URL            *string    `db:"url" json:"url"`
	Health         *string    `db:"health_status" json:"health_status"`
	GitOpsCommit   *string    `db:"gitops_commit" json:"gitops_commit"`
	ArgoCDApp      *string    `db:"argocd_app" json:"argocd_app"`
	RollbackOfID   *string    `db:"rollback_of_id" json:"rollback_of_id"`
	RollbackReason *string    `db:"rollback_reason" json:"rollback_reason"`
	AutoRollback   bool       `db:"auto_rollback" json:"auto_rollback"`
	CreatedAt      time.Time  `db:"created_at" json:"created_at"`
	CompletedAt    *time.Time `db:"completed_at" json:"completed_at"`
}
