package project

import (
	"time"

	"github.com/lib/pq"
)

type Project struct {
	ID               string     `db:"id" json:"id"`
	UserID           string     `db:"user_id" json:"-"`
	RepoName         string     `db:"repo_name" json:"repo_name"`
	RepoURL          string     `db:"repo_url" json:"repo_url"`
	Environment      string         `db:"environment" json:"environment"`
	Tags             pq.StringArray `db:"tags" json:"tags"`
	DefaultBranch    *string    `db:"default_branch" json:"default_branch"`
	AppDir           *string    `db:"app_dir" json:"app_dir"`
	DeployMode       string     `db:"deploy_mode" json:"deploy_mode"`
	RemoteAuthType   string     `db:"remote_auth_type" json:"remote_auth_type"`
	RemoteHost       *string    `db:"remote_host" json:"remote_host"`
	RemotePort       *int       `db:"remote_port" json:"remote_port"`
	RemoteUser       *string    `db:"remote_user" json:"remote_user"`
	RemotePassword   *string    `db:"remote_password" json:"-"`
	RemotePrivateKey *string    `db:"remote_private_key" json:"-"`
	RemotePassphrase *string    `db:"remote_key_passphrase" json:"-"`
	RemoteConfigured bool       `json:"remote_configured"`
	Language         *string    `db:"language" json:"language"`
	ProjectType      *string    `db:"project_type" json:"project_type"`
	DetectedPort     *int       `db:"detected_port" json:"detected_port"`
	HasDockerfile    *bool      `db:"has_dockerfile" json:"has_dockerfile"`
	DockerfilePR     *string    `db:"dockerfile_pr_url" json:"dockerfile_pr_url"`
	ImageTag         *string    `db:"image_tag" json:"image_tag"`
	ProductionURL    *string    `db:"production_url" json:"production_url"`
	AnalyzedAt       *time.Time `db:"analysis_completed_at" json:"analysis_completed_at"`
	CreatedAt        time.Time  `db:"created_at" json:"created_at"`
}
