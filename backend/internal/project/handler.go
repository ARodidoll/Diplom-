package project

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/rs/zerolog/log"

	"diplom/backend/internal/analyzer"
	"diplom/backend/internal/auth"
	"diplom/backend/internal/docker"
	gitops "diplom/backend/internal/git"
	"diplom/backend/internal/github"
	"diplom/backend/internal/user"
)

type Handler struct {
	repo      *Repo
	users     *user.Repo
	cryptoSvc *auth.CryptoService
	gh        *github.Client
	analyzer  *analyzer.Analyzer
	cloner    *gitops.Cloner
}

func NewHandler(repo *Repo, users *user.Repo, cryptoSvc *auth.CryptoService, gh *github.Client) *Handler {
	return &Handler{
		repo:      repo,
		users:     users,
		cryptoSvc: cryptoSvc,
		gh:        gh,
		analyzer:  analyzer.New(),
		cloner:    gitops.NewCloner(200 * 1024 * 1024),
	}
}

func (h *Handler) List(c *gin.Context) {
	userID, _ := c.Get("user_id")
	uid, _ := userID.(string)
	if uid == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	items, err := h.repo.ListByUser(c.Request.Context(), uid)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal_error"})
		return
	}
	c.JSON(http.StatusOK, items)
}

type createReq struct {
	RepoName      string  `json:"repo_name" binding:"required"`
	RepoURL       string  `json:"repo_url" binding:"required"`
	DefaultBranch *string `json:"default_branch"`
}

type deployTargetReq struct {
	DeployMode         string `json:"deploy_mode"`
	AppDir             string `json:"app_dir"`
	RemoteAuthType     string `json:"remote_auth_type"`
	RemoteHost         string `json:"remote_host"`
	RemotePort         int    `json:"remote_port"`
	RemoteUser         string `json:"remote_user"`
	RemotePassword     string `json:"remote_password"`
	RemotePrivateKey   string `json:"remote_private_key"`
	RemoteKeyPassphase string `json:"remote_key_passphrase"`
}

type metadataReq struct {
	Environment string   `json:"environment"`
	Tags        []string `json:"tags"`
}

func (h *Handler) Create(c *gin.Context) {
	userID, _ := c.Get("user_id")
	uid, _ := userID.(string)
	if uid == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	var req createReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "bad_request"})
		return
	}

	p, err := h.repo.Create(c.Request.Context(), uid, req.RepoName, req.RepoURL, req.DefaultBranch)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal_error"})
		return
	}

	log.Info().Str("user_id", uid).Str("project_id", p.ID).Str("repo", req.RepoName).Msg("project created")
	c.JSON(http.StatusCreated, p)
}

func (h *Handler) Delete(c *gin.Context) {
	userID, _ := c.Get("user_id")
	uid, _ := userID.(string)
	if uid == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	id := c.Param("id")
	if _, err := uuid.Parse(id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "bad_request"})
		return
	}

	ok, err := h.repo.Delete(c.Request.Context(), uid, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal_error"})
		return
	}
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "not_found"})
		return
	}

	log.Info().Str("user_id", uid).Str("project_id", id).Msg("project deleted")
	c.Status(http.StatusNoContent)
}

func (h *Handler) Analyze(c *gin.Context) {
	userID, _ := c.Get("user_id")
	uid, _ := userID.(string)
	if uid == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	projectID := c.Param("id")
	if _, err := uuid.Parse(projectID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "bad_request"})
		return
	}

	p, err := h.repo.GetByID(c.Request.Context(), uid, projectID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{"error": "not_found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal_error"})
		return
	}

	u, err := h.users.GetByID(c.Request.Context(), uid)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	accessToken, err := h.cryptoSvc.Decrypt(u.AccessToken)
	if err != nil {
		log.Error().Err(err).Str("project_id", projectID).Msg("failed to decrypt token for analysis")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal_error"})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 90*time.Second)
	defer cancel()

	log.Info().Str("project_id", projectID).Str("repo", p.RepoURL).Msg("analysis started")
	clone, cleanup, err := h.cloner.Clone(ctx, p.RepoURL, accessToken)
	if err != nil {
		log.Error().Err(err).Str("project_id", projectID).Str("repo", p.RepoURL).Msg("clone failed")
		msg := strings.ToLower(err.Error())
		switch {
		case strings.Contains(msg, "private repository"):
			c.JSON(http.StatusForbidden, gin.H{"error": "private_repo_no_access"})
		case strings.Contains(msg, "too large"):
			c.JSON(http.StatusBadRequest, gin.H{"error": "repository_too_large"})
		case strings.Contains(msg, "empty"):
			c.JSON(http.StatusBadRequest, gin.H{"error": "empty_repository"})
		default:
			c.JSON(http.StatusBadGateway, gin.H{"error": "clone_failed"})
		}
		return
	}
	defer cleanup()

	preferredAppDir := ""
	if p.AppDir != nil {
		preferredAppDir = strings.TrimSpace(*p.AppDir)
	}

	result, err := h.analyzer.AnalyzeWithPreferredAppDir(clone.Path, preferredAppDir)
	if err != nil {
		if errors.Is(err, analyzer.ErrUnsupportedLanguage) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "unsupported_language"})
			return
		}
		if strings.Contains(strings.ToLower(err.Error()), "empty repository") {
			c.JSON(http.StatusBadRequest, gin.H{"error": "empty_repository"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "analysis_failed"})
		return
	}

	log.Info().Str("project_id", projectID).Str("language", result.Language).Str("project_type", result.ProjectType).Int("port", result.Port).Msg("analysis completed")

	dockerfileGenerated := false
	dockerfileCommitted := false
	persistedHasDockerfile := result.HasDockerfile
	var prURL *string
	warningCode := ""
	warningDetails := ""

	if !result.HasDockerfile {
		baseBranch := clone.DefaultBranch
		if p.DefaultBranch != nil && strings.TrimSpace(*p.DefaultBranch) != "" {
			baseBranch = strings.TrimSpace(*p.DefaultBranch)
		}

		dockerfileContent, err := docker.Generate(result.Language, result.Port, result.Entrypoint, result.AppDir)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "unsupported_language"})
			return
		}

		if err := gitops.CreateOrUpdateDockerfileOnBranch(ctx, clone.Path, accessToken, baseBranch, dockerfileContent); err == nil {
			persistedHasDockerfile = true
			dockerfileGenerated = true
			dockerfileCommitted = true
			log.Info().Str("project_id", projectID).Str("base_branch", baseBranch).Msg("dockerfile committed to repository")
		} else {
			log.Warn().Err(err).Str("project_id", projectID).Str("base_branch", baseBranch).Msg("direct dockerfile commit failed, trying PR fallback")

			branch, prErr := gitops.CreateDockerfileBranch(ctx, clone.Path, accessToken, dockerfileContent)
			if prErr != nil {
				log.Warn().Err(prErr).Str("project_id", projectID).Msg("dockerfile branch push failed")
				warningCode = "github_push_failed"
				warningDetails = "analysis completed, but failed to push Dockerfile branch"
			} else {
				owner, repoName, parseErr := github.ParseGitHubRepoURL(p.RepoURL)
				if parseErr != nil {
					warningCode = "bad_repo_url"
					warningDetails = "analysis completed, but failed to parse repository URL for PR"
				} else {
					link, createPRErr := h.gh.CreatePullRequest(
						ctx,
						accessToken,
						owner,
						repoName,
						branch,
						baseBranch,
						"chore: add Dockerfile",
						"Auto-generated Dockerfile by Diplom Repo Analyzer.",
					)
					if createPRErr != nil {
						log.Warn().Err(createPRErr).Str("project_id", projectID).Msg("pull request create failed")
						warningCode = "github_api_failed"
						warningDetails = "analysis completed, but failed to create Dockerfile PR"
					} else {
						log.Info().Str("project_id", projectID).Str("pr_url", link).Msg("dockerfile PR created")
						prURL = &link
						dockerfileGenerated = true
					}
				}
			}
		}
	}

	err = h.repo.UpdateAnalysis(c.Request.Context(), uid, projectID, AnalysisUpdate{
		Language:      result.Language,
		ProjectType:   result.ProjectType,
		DetectedPort:  result.Port,
		HasDockerfile: persistedHasDockerfile,
		DockerfilePR:  prURL,
		AppDir:        optionalTrimmedString(result.AppDir),
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal_error"})
		return
	}

	resp := gin.H{
		"language":             result.Language,
		"project_type":         result.ProjectType,
		"port":                 result.Port,
		"app_dir":              result.AppDir,
		"dockerfile_generated": dockerfileGenerated,
		"dockerfile_committed": dockerfileCommitted,
		"has_dockerfile":       persistedHasDockerfile,
		"pr_url":               prURL,
	}
	if warningCode != "" {
		resp["warning_code"] = warningCode
		resp["warning_details"] = warningDetails
	}

	c.JSON(http.StatusOK, resp)
}

func (h *Handler) UpdateDeployTarget(c *gin.Context) {
	userID, _ := c.Get("user_id")
	uid, _ := userID.(string)
	if uid == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	projectID := c.Param("id")
	if _, err := uuid.Parse(projectID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "bad_request"})
		return
	}

	var req deployTargetReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "bad_request"})
		return
	}

	mode := strings.ToLower(strings.TrimSpace(req.DeployMode))
	appDir := normalizeAppDir(req.AppDir)
	if req.AppDir != "" && appDir == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_app_dir"})
		return
	}
	if mode == "" {
		mode = "local_k8s"
	}
	if mode != "local_k8s" && mode != "remote_ssh" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_deploy_mode"})
		return
	}

	update := DeployTargetUpdate{DeployMode: mode, RemoteAuthType: "password", AppDir: optionalTrimmedString(appDir)}
	if mode == "local_k8s" {
		if err := h.repo.UpdateDeployTarget(c.Request.Context(), uid, projectID, update); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal_error"})
			return
		}

		p, err := h.repo.GetByID(c.Request.Context(), uid, projectID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal_error"})
			return
		}

		c.JSON(http.StatusOK, p)
		return
	}

	host := strings.TrimSpace(req.RemoteHost)
	user := strings.TrimSpace(req.RemoteUser)
	authType := strings.ToLower(strings.TrimSpace(req.RemoteAuthType))
	if authType == "" {
		authType = "password"
	}
	if authType != "password" && authType != "private_key" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_remote_auth_type"})
		return
	}

	if host == "" || user == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "remote_credentials_required"})
		return
	}

	password := strings.TrimSpace(req.RemotePassword)
	privateKey := strings.TrimSpace(req.RemotePrivateKey)
	keyPassphrase := strings.TrimSpace(req.RemoteKeyPassphase)
	if authType == "password" && password == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "remote_credentials_required"})
		return
	}
	if authType == "private_key" && privateKey == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "remote_private_key_required"})
		return
	}

	port := req.RemotePort
	if port <= 0 {
		port = 22
	}

	update = DeployTargetUpdate{
		DeployMode:     "remote_ssh",
		RemoteAuthType: authType,
		RemoteHost:     &host,
		RemoteUser:     &user,
		RemotePort:     &port,
		AppDir:         optionalTrimmedString(appDir),
	}

	if password != "" {
		encryptedPass, err := h.cryptoSvc.Encrypt(password)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "encryption_failed"})
			return
		}
		update.RemotePassword = &encryptedPass
	}

	if privateKey != "" {
		encryptedKey, err := h.cryptoSvc.Encrypt(privateKey)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "encryption_failed"})
			return
		}
		update.RemoteKey = &encryptedKey
	}

	if keyPassphrase != "" {
		encryptedPassphrase, err := h.cryptoSvc.Encrypt(keyPassphrase)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "encryption_failed"})
			return
		}
		update.RemoteKeyPass = &encryptedPassphrase
	}

	if err := h.repo.UpdateDeployTarget(c.Request.Context(), uid, projectID, update); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal_error"})
		return
	}

	p, err := h.repo.GetByID(c.Request.Context(), uid, projectID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal_error"})
		return
	}

	c.JSON(http.StatusOK, p)
}

func (h *Handler) UpdateMetadata(c *gin.Context) {
	userID, _ := c.Get("user_id")
	uid, _ := userID.(string)
	if uid == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	projectID := c.Param("id")
	if _, err := uuid.Parse(projectID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "bad_request"})
		return
	}

	var req metadataReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "bad_request"})
		return
	}

	environment := strings.ToLower(strings.TrimSpace(req.Environment))
	if environment == "" {
		environment = "production"
	}
	if environment != "production" && environment != "staging" && environment != "dev" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_environment"})
		return
	}

	tags := normalizeTags(req.Tags)
	if err := h.repo.UpdateMetadata(c.Request.Context(), uid, projectID, environment, tags); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal_error"})
		return
	}

	p, err := h.repo.GetByID(c.Request.Context(), uid, projectID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal_error"})
		return
	}

	c.JSON(http.StatusOK, p)
}

func (h *Handler) ListFiles(c *gin.Context) {
	userID, _ := c.Get("user_id")
	uid, _ := userID.(string)
	if uid == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	projectID := c.Param("id")
	if _, err := uuid.Parse(projectID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "bad_request"})
		return
	}

	p, err := h.repo.GetByID(c.Request.Context(), uid, projectID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "project_not_found"})
		return
	}

	u, err := h.users.GetByID(c.Request.Context(), uid)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	token, err := h.cryptoSvc.Decrypt(u.AccessToken)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal_error"})
		return
	}

	owner, repoName, err := github.ParseGitHubRepoURL(p.RepoURL)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_repo_url"})
		return
	}

	ref := strings.TrimSpace(c.Query("ref"))
	if ref == "" && p.DefaultBranch != nil {
		ref = strings.TrimSpace(*p.DefaultBranch)
	}
	dirPath := strings.TrimSpace(c.Query("path"))

	files, err := h.gh.ListRepoFiles(c.Request.Context(), token, owner, repoName, ref, dirPath)
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "repository is empty") {
			c.JSON(http.StatusOK, gin.H{
				"path":  dirPath,
				"ref":   ref,
				"items": []github.RepoFile{},
				"note":  "repository is empty",
			})
			return
		}
		log.Error().Err(err).Str("project_id", projectID).Str("owner", owner).Str("repo", repoName).Str("ref", ref).Msg("list files github api failed")
		c.JSON(http.StatusBadGateway, gin.H{"error": "github_api_failed"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"path":  dirPath,
		"ref":   ref,
		"items": files,
	})
}

func (h *Handler) GetFileContent(c *gin.Context) {
	userID, _ := c.Get("user_id")
	uid, _ := userID.(string)
	if uid == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	projectID := c.Param("id")
	if _, err := uuid.Parse(projectID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "bad_request"})
		return
	}

	filePath := strings.TrimSpace(c.Query("path"))
	if filePath == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "path_required"})
		return
	}

	p, err := h.repo.GetByID(c.Request.Context(), uid, projectID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "project_not_found"})
		return
	}

	u, err := h.users.GetByID(c.Request.Context(), uid)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	token, err := h.cryptoSvc.Decrypt(u.AccessToken)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal_error"})
		return
	}

	owner, repoName, err := github.ParseGitHubRepoURL(p.RepoURL)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_repo_url"})
		return
	}

	ref := strings.TrimSpace(c.Query("ref"))
	if ref == "" && p.DefaultBranch != nil {
		ref = strings.TrimSpace(*p.DefaultBranch)
	}

	content, err := h.gh.GetRepoFileContent(c.Request.Context(), token, owner, repoName, ref, filePath)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "github_api_failed"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"path":    filePath,
		"ref":     ref,
		"content": content,
	})
}

func normalizeAppDir(v string) string {
	s := strings.TrimSpace(strings.ReplaceAll(v, "\\", "/"))
	if s == "" || s == "." || s == "/" {
		return ""
	}
	s = strings.TrimPrefix(s, "./")
	s = strings.Trim(s, "/")
	if s == "" || strings.Contains(s, "..") {
		return ""
	}
	if len(s) > 255 {
		return ""
	}
	return s
}

func optionalTrimmedString(v string) *string {
	s := strings.TrimSpace(v)
	if s == "" {
		return nil
	}
	return &s
}

func normalizeTags(tags []string) []string {
	if len(tags) == 0 {
		return []string{}
	}
	out := make([]string, 0, len(tags))
	seen := map[string]struct{}{}
	for _, raw := range tags {
		t := strings.ToLower(strings.TrimSpace(raw))
		if t == "" {
			continue
		}
		if len(t) > 32 {
			t = t[:32]
		}
		if _, ok := seen[t]; ok {
			continue
		}
		seen[t] = struct{}{}
		out = append(out, t)
		if len(out) >= 10 {
			break
		}
	}
	return out
}
