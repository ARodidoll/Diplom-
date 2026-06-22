package deployment

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/rs/zerolog/log"

	"diplom/backend/internal/argocd"
	"diplom/backend/internal/auth"
	gitclone "diplom/backend/internal/git"
	"diplom/backend/internal/github"
	"diplom/backend/internal/gitops"
	"diplom/backend/internal/k8s"
	"diplom/backend/internal/monitoring"
	"diplom/backend/internal/project"
	"diplom/backend/internal/release"
	"diplom/backend/internal/rollback"
	"diplom/backend/internal/user"
)

type Service struct {
	repo       *Repo
	projects   *project.Repo
	users      *user.Repo
	crypto     *auth.CryptoService
	gh         *github.Client
	cloner     *gitclone.Cloner
	gitops     *gitops.Engine
	argocd     *argocd.Client
	release    *release.Service
	rollback   *rollback.Engine
	monitoring *monitoring.Engine
	deployMock bool
	registry   string
	timeout    time.Duration
}

const (
	ErrDockerfileNotFound        = "dockerfile_not_found"
	ErrRegistryNotConfigured     = "registry_not_configured"
	ErrGitOpsRemoteNotConfigured = "gitops_remote_not_configured"
	ErrGitOpsTokenNotConfigured  = "gitops_token_not_configured"
	ErrArgoCDNotConfigured       = "argocd_not_configured"
	ErrGUIAppNotSupported        = "gui_app_not_supported"
	ErrNodeStartScriptMissing    = "node_start_script_missing"
	ErrRemoteTargetNotConfigured = "remote_target_not_configured"
	ErrRemoteDeployFailed        = "remote_deploy_failed"
)

type DeployResult struct {
	Status    string `json:"status"`
	Namespace string `json:"namespace"`
	URL       string `json:"url"`
}

func NewService(repo *Repo, projects *project.Repo, users *user.Repo, crypto *auth.CryptoService, gh *github.Client, gitopsEngine *gitops.Engine, argo *argocd.Client, releaseSvc *release.Service, rollbackEngine *rollback.Engine, monitoringEngine *monitoring.Engine, registry string, deployMock bool, timeout time.Duration) *Service {
	if timeout <= 0 {
		timeout = 3 * time.Minute
	}
	return &Service{
		repo:       repo,
		projects:   projects,
		users:      users,
		crypto:     crypto,
		gh:         gh,
		cloner:     gitclone.NewCloner(200 * 1024 * 1024),
		gitops:     gitopsEngine,
		argocd:     argo,
		release:    releaseSvc,
		rollback:   rollbackEngine,
		monitoring: monitoringEngine,
		deployMock: deployMock,
		registry:   strings.TrimSpace(registry),
		timeout:    timeout,
	}
}

func (s *Service) Deploy(ctx context.Context, userID, projectID string) (DeployResult, error) {
	p, err := s.projects.GetByID(ctx, userID, projectID)
	if err != nil {
		return DeployResult{}, err
	}

	isRemote := strings.EqualFold(strings.TrimSpace(p.DeployMode), "remote_ssh")
	if !s.deployMock && !isRemote {
		if err := s.validateRealConfig(); err != nil {
			return DeployResult{}, err
		}
	}

	u, err := s.users.GetByID(ctx, userID)
	if err != nil {
		return DeployResult{}, err
	}

	token, err := s.crypto.Decrypt(u.AccessToken)
	if err != nil {
		return DeployResult{}, err
	}

	dctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()

	clone, cleanup, err := s.cloneWithRetry(dctx, p.RepoURL, token)
	if err != nil {
		return DeployResult{}, err
	}
	defer cleanup()

	hasDockerfile := fileExists(filepath.Join(clone.Path, "Dockerfile"))
	if !hasDockerfile {
		return DeployResult{}, errors.New(ErrDockerfileNotFound)
	}

	if p.Language != nil && strings.EqualFold(strings.TrimSpace(*p.Language), "Python") {
		if pythonRepoUsesTkinter(clone.Path) {
			return DeployResult{}, errors.New(ErrGUIAppNotSupported)
		}

		if err := patchPythonDockerfileEntrypoint(clone.Path); err != nil {
			log.Warn().Err(err).Str("project_id", p.ID).Msg("failed to patch python Dockerfile entrypoint")
		}
	}

	detectedNodeRunCommand := ""

	if p.Language != nil && strings.EqualFold(strings.TrimSpace(*p.Language), "Node.js") {
		nodeCmd, err := detectNodeRunCommand(clone.Path)
		if err != nil {
			return DeployResult{}, err
		}
		detectedNodeRunCommand = nodeCmd
		if err := patchNodeDockerfileCommand(clone.Path, nodeCmd); err != nil {
			log.Warn().Err(err).Str("project_id", p.ID).Msg("failed to patch node Dockerfile command")
		}
	}

	versionInfo := release.VersionInfo{}
	if s.release != nil {
		versionInfo = s.release.Build("")
	}

	if isRemote {
		authType := strings.ToLower(strings.TrimSpace(p.RemoteAuthType))
		if authType == "" {
			authType = "password"
		}

		if authType == "private_key" {
			if p.RemotePrivateKey == nil || strings.TrimSpace(*p.RemotePrivateKey) == "" {
				return DeployResult{}, errors.New(ErrRemoteTargetNotConfigured)
			}
			decryptedKey, err := s.crypto.Decrypt(*p.RemotePrivateKey)
			if err != nil {
				return DeployResult{}, errors.New(ErrRemoteTargetNotConfigured)
			}
			p.RemotePrivateKey = &decryptedKey

			if p.RemotePassphrase != nil && strings.TrimSpace(*p.RemotePassphrase) != "" {
				decryptedPassphrase, err := s.crypto.Decrypt(*p.RemotePassphrase)
				if err != nil {
					return DeployResult{}, errors.New(ErrRemoteTargetNotConfigured)
				}
				p.RemotePassphrase = &decryptedPassphrase
			}
		} else {
			if p.RemotePassword == nil || strings.TrimSpace(*p.RemotePassword) == "" {
				return DeployResult{}, errors.New(ErrRemoteTargetNotConfigured)
			}

			decryptedPass, err := s.crypto.Decrypt(*p.RemotePassword)
			if err != nil {
				return DeployResult{}, errors.New(ErrRemoteTargetNotConfigured)
			}
			p.RemotePassword = &decryptedPass
		}

		if authType == "private_key" && p.RemotePassword != nil && strings.TrimSpace(*p.RemotePassword) != "" {
			decryptedPass, err := s.crypto.Decrypt(*p.RemotePassword)
			if err == nil {
				p.RemotePassword = &decryptedPass
			}
		}

		remotePort := 8080
		if p.DetectedPort != nil && *p.DetectedPort > 0 {
			remotePort = *p.DetectedPort
		}

		remoteResult, err := deployToRemoteSSH(dctx, p, token, remotePort, detectedNodeRunCommand)
		if err != nil {
			return DeployResult{}, fmt.Errorf("%s: %w", ErrRemoteDeployFailed, err)
		}

		health := "healthy"
		status := "healthy"
		ns := "remote"
		img := remoteResult.ImageTag
		url := remoteResult.URL
		commit := remoteResult.CommitSHA

		reachable := checkHTTPReachable(dctx, url)
		if !reachable {
			status = "failed"
			health = "unreachable"
			log.Warn().Str("project_id", p.ID).Str("url", url).Msg("remote deployment completed but URL is not reachable")
		}

		_, err = s.repo.Create(dctx, CreateInput{
			ProjectID:    p.ID,
			Status:       status,
			Version:      optionalString(versionInfo.Version),
			ImageTag:     &img,
			CommitSHA:    optionalString(commit),
			Namespace:    &ns,
			URL:          &url,
			HealthStatus: &health,
			GitOpsCommit: optionalString(commit),
		})
		if err != nil {
			return DeployResult{}, err
		}

		if err := s.projects.UpdateDeploymentInfo(dctx, userID, p.ID, img, url); err != nil {
			log.Warn().Err(err).Str("project_id", p.ID).Msg("failed updating remote deployment info")
		}

		if !reachable {
			return DeployResult{}, fmt.Errorf("%s: remote url not reachable (%s)", ErrRemoteDeployFailed, url)
		}

		return DeployResult{Status: status, Namespace: ns, URL: url}, nil
	}

	owner, repoName, err := github.ParseGitHubRepoURL(p.RepoURL)
	if err != nil {
		return DeployResult{}, err
	}

	tag := fmt.Sprintf("%s:%d", strings.ToLower(repoName), time.Now().Unix())
	image := "local/" + strings.ToLower(owner) + "/" + tag
	if s.registry != "" {
		image = strings.TrimRight(s.registry, "/") + "/" + strings.ToLower(owner) + "/" + tag
	}

	if !s.deployMock {
		if err := dockerBuildAndPush(dctx, clone.Path, image, true); err != nil {
			return DeployResult{}, err
		}
	}

	port := 8080
	if p.DetectedPort != nil && *p.DetectedPort > 0 {
		port = *p.DetectedPort
	}
	projectType := "backend"
	if p.ProjectType != nil && strings.TrimSpace(*p.ProjectType) != "" {
		projectType = *p.ProjectType
	}

	manifests, err := k8s.Generate(k8s.Input{
		ProjectID:   p.ID,
		ProjectName: p.RepoName,
		ProjectType: projectType,
		Port:        port,
		Image:       image,
	})
	if err != nil {
		return DeployResult{}, err
	}

	// In mock mode the app is not actually deployed anywhere; clear the URL
	// so the frontend does not show an unreachable "Open" link.
	if s.deployMock {
		manifests.URL = ""
	}

	projectFolder := strings.ToLower(strings.ReplaceAll(p.RepoName, " ", "-"))

	mockCommit := fmt.Sprintf("mock-%d", time.Now().Unix())
	var commitHash string

	if s.deployMock {
		// In mock mode skip all external GitOps / ArgoCD operations.
		commitHash = mockCommit
	} else {
		gitopsResult, err := s.gitops.Apply(dctx, projectFolder, manifests.Files, "chore: deploy "+p.RepoName+" manifests")
		if err != nil {
			return DeployResult{}, err
		}
		commitHash = gitopsResult.CommitHash

		appName := "app-" + strings.ToLower(strings.ReplaceAll(p.ID, "-", ""))
		if err := s.argocd.CreateApplication(dctx, argocd.AppSpec{
			Name:      appName,
			RepoURL:   s.gitops.RemoteURL,
			Path:      projectFolder,
			Namespace: manifests.Namespace,
		}); err != nil {
			if !s.argocd.Mock {
				return DeployResult{}, err
			}
		}
	}

	appName := "app-" + strings.ToLower(strings.ReplaceAll(p.ID, "-", ""))
	img := image
	ns := manifests.Namespace
	url := manifests.URL
	health := "deploying"
	status := "deploying"
	commit := commitHash
	argo := appName
	if s.release != nil {
		versionInfo = s.release.Build(commit)
	}

	d, err := s.repo.Create(dctx, CreateInput{
		ProjectID:    p.ID,
		Status:       status,
		Version:      optionalString(versionInfo.Version),
		ImageTag:     &img,
		CommitSHA:    optionalString(versionInfo.CommitSHA),
		Namespace:    &ns,
		URL:          &url,
		HealthStatus: &health,
		GitOpsCommit: &commit,
		ArgoCDApp:    &argo,
	})
	if err != nil {
		return DeployResult{}, err
	}

	if s.deployMock || s.argocd.Mock {
		now := time.Now()
		h := "healthy"
		_ = s.repo.UpdateStatus(dctx, d.ID, "healthy", &h, &now)
		status = "healthy"
	}

	if err := s.projects.UpdateDeploymentInfo(dctx, userID, p.ID, image, manifests.URL); err != nil {
		log.Warn().Err(err).Str("project_id", p.ID).Msg("failed updating project image")
	}

	if s.monitoring != nil && !s.deployMock {
		go s.monitoring.RunWindow(context.Background(), monitoring.MonitorInput{
			ProjectID:    p.ID,
			Namespace:    manifests.Namespace,
			AppName:      sanitizeK8sName(p.RepoName),
			DeploymentID: d.ID,
		}, monitoredRollback{svc: s, deploymentID: d.ID})
	}

	return DeployResult{Status: status, Namespace: manifests.Namespace, URL: manifests.URL}, nil
}

func (s *Service) ListDeployments(ctx context.Context, userID, projectID string) ([]Deployment, error) {
	p, err := s.projects.GetByID(ctx, userID, projectID)
	if err != nil {
		return nil, err
	}
	items, err := s.repo.ListByProject(ctx, p.ID)
	if err != nil {
		return nil, err
	}

	if !s.argocd.Mock {
		for i := range items {
			if items[i].ArgoCDApp == nil || *items[i].ArgoCDApp == "" {
				continue
			}
			st, err := s.argocd.GetApplicationStatus(ctx, *items[i].ArgoCDApp)
			if err != nil {
				continue
			}
			status := normalizeArgoStatus(st)
			health := status
			var completed *time.Time
			if status == "healthy" || status == "failed" || status == "degraded" {
				now := time.Now()
				completed = &now
			}
			_ = s.repo.UpdateStatus(ctx, items[i].ID, status, &health, completed)
			items[i].Status = status
			items[i].Health = &health
			items[i].CompletedAt = completed
		}
	}

	return items, nil
}

func (s *Service) Rollback(ctx context.Context, userID, deploymentID string) error {
	d, err := s.repo.GetByID(ctx, deploymentID)
	if err != nil {
		return err
	}

	p, err := s.projects.GetByID(ctx, userID, d.ProjectID)
	if err != nil {
		return err
	}
	if p.ID == "" {
		return errors.New("not_found")
	}

	if !s.deployMock {
		if s.rollback == nil {
			return errors.New("rollback_not_configured")
		}
		if err := s.rollback.Execute(ctx); err != nil {
			return err
		}
	}

	if err := s.recordRollback(ctx, d, "manual rollback requested", false); err != nil {
		return err
	}
	return nil
}

func (s *Service) TriggerAutoRollbackForProject(ctx context.Context, userID, projectID, reason string) error {
	p, err := s.projects.GetByID(ctx, userID, projectID)
	if err != nil {
		return err
	}
	if p.ID == "" {
		return errors.New("not_found")
	}

	items, err := s.repo.ListByProject(ctx, p.ID)
	if err != nil {
		return err
	}
	if len(items) == 0 {
		return errors.New("deployment_not_found")
	}

	if strings.TrimSpace(reason) == "" {
		reason = "forced_degradation_test"
	}

	latest := items[0]
	rb := monitoredRollback{svc: s, deploymentID: latest.ID}
	return rb.Trigger(ctx, reason)
}

type monitoredRollback struct {
	svc          *Service
	deploymentID string
}

func (m monitoredRollback) Trigger(ctx context.Context, reason string) error {
	target, err := m.svc.repo.GetByID(ctx, m.deploymentID)
	if err != nil {
		return err
	}
	health := "degraded"
	now := time.Now()
	_ = m.svc.repo.UpdateStatus(ctx, target.ID, "degraded", &health, &now)
	if !m.svc.deployMock {
		if m.svc.rollback == nil {
			return errors.New("rollback_not_configured")
		}
		if err := m.svc.rollback.Execute(ctx); err != nil {
			return err
		}
	}
	return m.svc.recordRollback(ctx, target, reason, true)
}

func (s *Service) recordRollback(ctx context.Context, target Deployment, reason string, auto bool) error {
	now := time.Now()
	if err := s.repo.MarkRollback(ctx, target.ID, reason, auto, &now); err != nil {
		return err
	}

	health := "rollback_triggered"
	if s.deployMock {
		health = "healthy"
	}
	d, err := s.repo.Create(ctx, CreateInput{
		ProjectID:      target.ProjectID,
		Status:         "rolled_back",
		Version:        target.Version,
		ImageTag:       target.ImageTag,
		CommitSHA:      target.CommitSHA,
		Namespace:      target.Namespace,
		URL:            target.URL,
		HealthStatus:   &health,
		GitOpsCommit:   target.GitOpsCommit,
		ArgoCDApp:      target.ArgoCDApp,
		RollbackOfID:   &target.ID,
		RollbackReason: &reason,
		AutoRollback:   auto,
	})
	if err != nil {
		return err
	}
	if s.deployMock {
		h := "healthy"
		_ = s.repo.UpdateStatus(ctx, d.ID, "healthy", &h, &now)
	}
	return nil
}

func optionalString(v string) *string {
	v = strings.TrimSpace(v)
	if v == "" {
		return nil
	}
	return &v
}

func sanitizeK8sName(name string) string {
	s := strings.ToLower(strings.TrimSpace(name))
	s = strings.ReplaceAll(s, "_", "-")
	s = strings.ReplaceAll(s, " ", "-")
	filtered := make([]rune, 0, len(s))
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' {
			filtered = append(filtered, r)
		}
	}
	s = strings.Trim(string(filtered), "-")
	if len(s) > 50 {
		s = strings.Trim(s[:50], "-")
	}
	if s == "" {
		return "app"
	}
	return s
}

func (s *Service) cloneWithRetry(ctx context.Context, repoURL, token string) (gitclone.CloneResult, func(), error) {
	var lastErr error
	for attempt := 1; attempt <= 3; attempt++ {
		clone, cleanup, err := s.cloner.Clone(ctx, repoURL, token)
		if err == nil {
			return clone, cleanup, nil
		}
		lastErr = err
		if attempt == 3 {
			break
		}
		select {
		case <-ctx.Done():
			return gitclone.CloneResult{}, nil, ctx.Err()
		case <-time.After(time.Duration(attempt) * time.Second):
		}
	}
	if lastErr != nil {
		return gitclone.CloneResult{}, nil, lastErr
	}
	return gitclone.CloneResult{}, nil, errors.New("clone_failed")
}

func dockerBuildAndPush(ctx context.Context, repoPath, image string, push bool) error {
	if err := runDockerWithRetry(ctx, repoPath, "docker build", []string{"build", "-t", image, "."}); err != nil {
		return err
	}

	if push {
		if err := runDockerWithRetry(ctx, repoPath, "docker push", []string{"push", image}); err != nil {
			return err
		}
	}
	return nil
}

func runDockerWithRetry(ctx context.Context, dir, op string, args []string) error {
	const maxAttempts = 3
	var lastOut string

	for attempt := 1; attempt <= maxAttempts; attempt++ {
		cmd := exec.CommandContext(ctx, "docker", args...)
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		if err == nil {
			return nil
		}

		lastOut = string(out)
		if !isTransientDockerError(lastOut) || attempt == maxAttempts {
			return fmt.Errorf("%s failed: %s", op, lastOut)
		}

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Duration(attempt) * 2 * time.Second):
		}
	}

	return fmt.Errorf("%s failed: %s", op, lastOut)
}

func isTransientDockerError(output string) bool {
	s := strings.ToLower(output)
	return strings.Contains(s, "no such host") ||
		strings.Contains(s, "tls handshake timeout") ||
		strings.Contains(s, "i/o timeout") ||
		strings.Contains(s, "context canceled") ||
		strings.Contains(s, "temporary failure in name resolution")
}

func checkHTTPReachable(ctx context.Context, targetURL string) bool {
	url := strings.TrimSpace(targetURL)
	if url == "" {
		return false
	}

	client := &http.Client{Timeout: 5 * time.Second}
	for attempt := 1; attempt <= 2; attempt++ {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if err != nil {
			return false
		}
		resp, err := client.Do(req)
		if err == nil {
			_ = resp.Body.Close()
			if resp.StatusCode >= 200 && resp.StatusCode < 500 {
				return true
			}
		}

		if attempt < 2 {
			select {
			case <-ctx.Done():
				return false
			case <-time.After(1200 * time.Millisecond):
			}
		}
	}

	return false
}

func normalizeArgoStatus(s argocd.AppStatus) string {
	health := strings.ToLower(strings.TrimSpace(s.Health))
	syncStatus := strings.ToLower(strings.TrimSpace(s.Status))
	if health == "healthy" {
		return "healthy"
	}
	if health == "degraded" {
		return "degraded"
	}
	if health == "missing" || syncStatus == "unknown" {
		return "failed"
	}
	return "deploying"
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func patchPythonDockerfileEntrypoint(repoPath string) error {
	dockerfilePath := filepath.Join(repoPath, "Dockerfile")
	contentBytes, err := os.ReadFile(dockerfilePath)
	if err != nil {
		return err
	}

	content := string(contentBytes)
	target := `CMD ["python", "main.py"]`
	if !strings.Contains(content, target) {
		return nil
	}
	if fileExists(filepath.Join(repoPath, "main.py")) {
		return nil
	}

	replacementScript := ""
	for _, candidate := range []string{"app.py", "run.py", "server.py"} {
		if fileExists(filepath.Join(repoPath, candidate)) {
			replacementScript = candidate
			break
		}
	}
	if replacementScript == "" {
		return nil
	}

	replaced := strings.ReplaceAll(content, target, `CMD ["python", "`+replacementScript+`"]`)
	return os.WriteFile(dockerfilePath, []byte(replaced), 0o644)
}

func pythonRepoUsesTkinter(repoPath string) bool {
	var uses bool
	_ = filepath.WalkDir(repoPath, func(path string, d fs.DirEntry, err error) error {
		if err != nil || uses {
			return nil
		}
		if d.IsDir() {
			name := strings.ToLower(d.Name())
			if name == ".git" || name == "venv" || name == ".venv" || name == "__pycache__" {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(strings.ToLower(d.Name()), ".py") {
			return nil
		}

		content, readErr := os.ReadFile(path)
		if readErr != nil {
			return nil
		}
		s := strings.ToLower(string(content))
		if strings.Contains(s, "import tkinter") || strings.Contains(s, "from tkinter import") {
			uses = true
		}
		return nil
	})
	return uses
}

func detectNodeRunCommand(repoPath string) (string, error) {
	packageJSONPath := filepath.Join(repoPath, "package.json")
	b, err := os.ReadFile(packageJSONPath)
	if err != nil {
		foundPath := ""
		_ = filepath.WalkDir(repoPath, func(path string, d fs.DirEntry, walkErr error) error {
			if walkErr != nil || foundPath != "" {
				return nil
			}
			if d.IsDir() {
				name := strings.ToLower(d.Name())
				if name == ".git" || name == "node_modules" || name == "dist" || name == "build" {
					return filepath.SkipDir
				}
				return nil
			}
			if strings.EqualFold(d.Name(), "package.json") {
				foundPath = path
			}
			return nil
		})
		if foundPath == "" {
			return "", nil
		}
		b, err = os.ReadFile(foundPath)
		if err != nil {
			return "", nil
		}
	}

	var parsed struct {
		Scripts map[string]string `json:"scripts"`
	}
	if err := json.Unmarshal(b, &parsed); err != nil {
		return "", errors.New(ErrNodeStartScriptMissing)
	}

	if strings.TrimSpace(parsed.Scripts["start"]) != "" {
		return "start", nil
	}
	if strings.TrimSpace(parsed.Scripts["preview"]) != "" {
		return "run preview", nil
	}
	if strings.TrimSpace(parsed.Scripts["dev"]) != "" {
		return "run dev", nil
	}
	if strings.TrimSpace(parsed.Scripts["serve"]) != "" {
		return "run serve", nil
	}

	return "", nil
}

func patchNodeDockerfileCommand(repoPath, npmCommand string) error {
	dockerfilePath := filepath.Join(repoPath, "Dockerfile")
	b, err := os.ReadFile(dockerfilePath)
	if err != nil {
		return err
	}

	content := string(b)
	replaced := content
	if npmCommand == "start" {
		replaced = strings.ReplaceAll(replaced, `CMD ["npm", "run", "dev"]`, `CMD ["npm", "start"]`)
		replaced = strings.ReplaceAll(replaced, `CMD ["npm", "run", "serve"]`, `CMD ["npm", "start"]`)
		replaced = strings.ReplaceAll(replaced, `CMD ["npm", "run", "start"]`, `CMD ["npm", "start"]`)
		replaced = strings.ReplaceAll(replaced, `CMD ["npm", "start"]`, `CMD ["npm", "start"]`)
	} else if npmCommand == "run dev" {
		replaced = strings.ReplaceAll(replaced, `CMD ["npm", "start"]`, `CMD ["npm", "run", "dev"]`)
		replaced = strings.ReplaceAll(replaced, `CMD ["npm", "run", "start"]`, `CMD ["npm", "run", "dev"]`)
		replaced = strings.ReplaceAll(replaced, `CMD ["npm", "run", "serve"]`, `CMD ["npm", "run", "dev"]`)
	} else if npmCommand == "run serve" {
		replaced = strings.ReplaceAll(replaced, `CMD ["npm", "start"]`, `CMD ["npm", "run", "serve"]`)
		replaced = strings.ReplaceAll(replaced, `CMD ["npm", "run", "start"]`, `CMD ["npm", "run", "serve"]`)
		replaced = strings.ReplaceAll(replaced, `CMD ["npm", "run", "dev"]`, `CMD ["npm", "run", "serve"]`)
	} else if npmCommand == "run preview" {
		replaced = strings.ReplaceAll(replaced, `CMD ["npm", "start"]`, `CMD ["npm", "run", "preview"]`)
		replaced = strings.ReplaceAll(replaced, `CMD ["npm", "run", "start"]`, `CMD ["npm", "run", "preview"]`)
		replaced = strings.ReplaceAll(replaced, `CMD ["npm", "run", "dev"]`, `CMD ["npm", "run", "preview"]`)
		replaced = strings.ReplaceAll(replaced, `CMD ["npm", "run", "serve"]`, `CMD ["npm", "run", "preview"]`)
	}

	if replaced == content {
		return nil
	}

	return os.WriteFile(dockerfilePath, []byte(replaced), 0o644)
}

func (s *Service) validateRealConfig() error {
	if strings.TrimSpace(s.registry) == "" {
		return errors.New(ErrRegistryNotConfigured)
	}
	if strings.TrimSpace(s.gitops.RemoteURL) == "" {
		return errors.New(ErrGitOpsRemoteNotConfigured)
	}
	if strings.TrimSpace(s.gitops.AuthToken) == "" {
		return errors.New(ErrGitOpsTokenNotConfigured)
	}
	if !s.argocd.Mock {
		if strings.TrimSpace(s.argocd.Server) == "" || strings.TrimSpace(s.argocd.Token) == "" {
			return errors.New(ErrArgoCDNotConfigured)
		}
	}
	return nil
}
