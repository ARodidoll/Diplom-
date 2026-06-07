package project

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

func (r *Repo) Create(ctx context.Context, userID, repoName, repoURL string, defaultBranch *string) (Project, error) {
	var p Project
	q := `
INSERT INTO projects (user_id, repo_name, repo_url, default_branch)
VALUES ($1, $2, $3, $4)
RETURNING id, user_id, repo_name, repo_url, default_branch,
		  environment, tags,
		  app_dir,
		  deploy_mode, remote_auth_type, remote_host, remote_port, remote_user, remote_password, remote_private_key, remote_key_passphrase,
		  language, project_type, detected_port, has_dockerfile, dockerfile_pr_url, image_tag, production_url, analysis_completed_at,
          created_at
`
	cctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := r.db.QueryRowxContext(cctx, q, userID, repoName, repoURL, defaultBranch).StructScan(&p); err != nil {
		return Project{}, err
	}
	setRemoteDerived(&p)
	return p, nil
}

func (r *Repo) ListByUser(ctx context.Context, userID string) ([]Project, error) {
	var out []Project
	q := `
SELECT id, user_id, repo_name, repo_url, default_branch,
	environment, tags,
	app_dir,
	deploy_mode, remote_auth_type, remote_host, remote_port, remote_user, remote_password, remote_private_key, remote_key_passphrase,
	language, project_type, detected_port, has_dockerfile, dockerfile_pr_url, image_tag, production_url, analysis_completed_at,
       created_at
FROM projects
WHERE user_id=$1
ORDER BY created_at DESC
`
	cctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := r.db.SelectContext(cctx, &out, q, userID); err != nil {
		return nil, err
	}
	for i := range out {
		setRemoteDerived(&out[i])
	}
	return out, nil
}

func (r *Repo) Delete(ctx context.Context, userID, projectID string) (bool, error) {
	q := `DELETE FROM projects WHERE id=$1 AND user_id=$2`
	cctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	res, err := r.db.ExecContext(cctx, q, projectID, userID)
	if err != nil {
		return false, err
	}
	aff, err := res.RowsAffected()
	if err != nil {
		return false, err
	}
	return aff > 0, nil
}

func (r *Repo) GetByID(ctx context.Context, userID, projectID string) (Project, error) {
	var p Project
	q := `
SELECT id, user_id, repo_name, repo_url, default_branch,
	environment, tags,
	app_dir,
	deploy_mode, remote_auth_type, remote_host, remote_port, remote_user, remote_password, remote_private_key, remote_key_passphrase,
	language, project_type, detected_port, has_dockerfile, dockerfile_pr_url, image_tag, production_url, analysis_completed_at,
       created_at
FROM projects
WHERE id=$1 AND user_id=$2
`
	cctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := r.db.GetContext(cctx, &p, q, projectID, userID); err != nil {
		return Project{}, err
	}
	setRemoteDerived(&p)
	return p, nil
}

func (r *Repo) UpdateDeploymentInfo(ctx context.Context, userID, projectID, imageTag, productionURL string) error {
	q := `
UPDATE projects
SET image_tag=$1,
    production_url=$2
WHERE id=$3 AND user_id=$4
`
	cctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	_, err := r.db.ExecContext(cctx, q, imageTag, productionURL, projectID, userID)
	return err
}

func (r *Repo) UpdateMetadata(ctx context.Context, userID, projectID, environment string, tags []string) error {
	q := `
UPDATE projects
SET environment=$1,
    tags=$2
WHERE id=$3 AND user_id=$4
`
	cctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	_, err := r.db.ExecContext(cctx, q, environment, tags, projectID, userID)
	return err
}

type AnalysisUpdate struct {
	Language      string
	ProjectType   string
	DetectedPort  int
	HasDockerfile bool
	DockerfilePR  *string
	AppDir        *string
}

func (r *Repo) UpdateAnalysis(ctx context.Context, userID, projectID string, in AnalysisUpdate) error {
	q := `
UPDATE projects
SET language=$1,
    project_type=$2,
    detected_port=$3,
    has_dockerfile=$4,
    dockerfile_pr_url=$5,
	app_dir=$6,
	analysis_completed_at=NOW()
WHERE id=$7 AND user_id=$8
`
	cctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	_, err := r.db.ExecContext(cctx, q, in.Language, in.ProjectType, in.DetectedPort, in.HasDockerfile, in.DockerfilePR, in.AppDir, projectID, userID)
	return err
}

type DeployTargetUpdate struct {
	DeployMode     string
	RemoteAuthType string
	RemoteHost     *string
	RemotePort     *int
	RemoteUser     *string
	RemotePassword *string
	RemoteKey      *string
	RemoteKeyPass  *string
	AppDir         *string
}

func (r *Repo) UpdateDeployTarget(ctx context.Context, userID, projectID string, in DeployTargetUpdate) error {
	q := `
UPDATE projects
SET deploy_mode=$1,
	remote_auth_type=$2,
	remote_host=$3,
	remote_port=$4,
	remote_user=$5,
	remote_password=$6,
	remote_private_key=$7,
	remote_key_passphrase=$8,
	app_dir=$9
WHERE id=$10 AND user_id=$11
`
	cctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	_, err := r.db.ExecContext(cctx, q, in.DeployMode, in.RemoteAuthType, in.RemoteHost, in.RemotePort, in.RemoteUser, in.RemotePassword, in.RemoteKey, in.RemoteKeyPass, in.AppDir, projectID, userID)
	return err
}

func setRemoteDerived(p *Project) {
	if p == nil {
		return
	}
	if p.DeployMode == "" {
		p.DeployMode = "local_k8s"
	}
	if p.RemoteAuthType == "" {
		p.RemoteAuthType = "password"
	}
	baseConfigured := p.RemoteHost != nil && *p.RemoteHost != "" && p.RemoteUser != nil && *p.RemoteUser != ""
	if !baseConfigured {
		p.RemoteConfigured = false
		return
	}
	if p.RemoteAuthType == "private_key" {
		p.RemoteConfigured = p.RemotePrivateKey != nil && *p.RemotePrivateKey != ""
		return
	}
	p.RemoteConfigured = p.RemotePassword != nil && *p.RemotePassword != ""
}
