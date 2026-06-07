package main

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"

	"diplom/backend/internal/argocd"
	"diplom/backend/internal/auth"
	"diplom/backend/internal/config"
	"diplom/backend/internal/database"
	"diplom/backend/internal/deployment"
	"diplom/backend/internal/github"
	"diplom/backend/internal/gitops"
	"diplom/backend/internal/metrics"
	"diplom/backend/internal/middleware"
	"diplom/backend/internal/monitoring"
	"diplom/backend/internal/observability"
	"diplom/backend/internal/project"
	"diplom/backend/internal/release"
	"diplom/backend/internal/rollback"
	"diplom/backend/internal/user"
)

type deploymentURLAdapter struct {
	repo *deployment.Repo
}

func (a deploymentURLAdapter) LatestURLByProject(ctx context.Context, projectID string) (string, error) {
	if a.repo == nil {
		return "", nil
	}
	items, err := a.repo.ListByProject(ctx, projectID)
	if err != nil {
		return "", err
	}
	for _, item := range items {
		if item.URL != nil && strings.TrimSpace(*item.URL) != "" {
			return strings.TrimSpace(*item.URL), nil
		}
	}
	return "", nil
}

func main() {
	zerolog.TimeFieldFormat = time.RFC3339Nano
	log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stdout, TimeFormat: time.RFC3339})

	cfg, err := config.Load()
	if err != nil {
		log.Fatal().Err(err).Msg("config load failed")
	}

	db, err := database.Open(cfg.DatabaseURL)
	if err != nil {
		log.Fatal().Err(err).Msg("database open failed")
	}
	defer func() { _ = db.Close() }()

	migrationsPath := "/app/migrations"
	if _, err := os.Stat(migrationsPath); err != nil {
		migrationsPath = filepath.Join(".", "migrations")
	}
	if err := database.Migrate(db, migrationsPath); err != nil {
		log.Fatal().Err(err).Msg("migrations failed")
	}

	jwtSvc := auth.NewJWTService(cfg.JWTSecret, time.Duration(cfg.JWTTTLHours)*time.Hour)
	cryptoSvc, err := auth.NewCryptoService(cfg.AccessTokenEncKey)
	if err != nil {
		log.Fatal().Err(err).Msg("crypto init failed")
	}

	userRepo := user.NewRepo(db)
	projectRepo := project.NewRepo(db)
	deploymentRepo := deployment.NewRepo(db)
	metricsRepo := metrics.NewRepo(db)
	ghClient := github.NewClient(http.DefaultClient)
	gitopsEngine := &gitops.Engine{
		BasePath:   cfg.GitOpsRepoPath,
		RemoteURL:  cfg.GitOpsRepoURL,
		AuthToken:  cfg.GitOpsAuthToken,
		AuthorName: "Diplom Bot",
		AuthorMail: "bot@diplom.local",
	}
	argoClient := &argocd.Client{
		HTTP:   http.DefaultClient,
		Server: cfg.ArgoCDServerURL,
		Token:  cfg.ArgoCDAuthToken,
		Mock:   cfg.ArgoCDMock,
	}

	promCollector := metrics.NewPrometheusCollector(cfg.PrometheusURL)
	metricsService := metrics.NewService(metricsRepo, promCollector)
	httpMonitor := metrics.NewHTTPMonitor()
	releaseService := release.NewService()
	rollbackEngine := rollback.NewEngine(gitopsEngine)
	notifier := monitoring.NewNotifier(monitoring.NotificationConfig{
		SlackWebhookURL: cfg.SlackWebhookURL,
		SMTPHost:        cfg.SMTPHost,
		SMTPPort:        cfg.SMTPPort,
		SMTPUser:        cfg.SMTPUser,
		SMTPPass:        cfg.SMTPPass,
		EmailTo:         cfg.EmailTo,
		EmailFrom:       cfg.EmailFrom,
	})
	monitoringEngine := monitoring.NewEngine(metricsService, monitoring.Thresholds{
		MaxErrorRatePct: cfg.MaxErrorRatePct,
		MaxLatencyP95Ms: cfg.MaxLatencyP95Ms,
		MaxPodRestarts:  cfg.MaxPodRestarts,
	}, time.Duration(cfg.MonitoringWindowSec)*time.Second, time.Duration(cfg.MonitoringIntervalSec)*time.Second, notifier)

	authHandler := github.NewAuthHandler(cfg, ghClient, userRepo, jwtSvc, cryptoSvc)
	projectHandler := project.NewHandler(projectRepo, userRepo, cryptoSvc, ghClient)
	deploymentService := deployment.NewService(
		deploymentRepo,
		projectRepo,
		userRepo,
		cryptoSvc,
		ghClient,
		gitopsEngine,
		argoClient,
		releaseService,
		rollbackEngine,
		monitoringEngine,
		cfg.ContainerRegistry,
		cfg.DeployMock,
		time.Duration(cfg.DeployTimeoutSeconds)*time.Second,
	)
	deploymentHandler := deployment.NewHandler(deploymentService)
	metricsHandler := metrics.NewHandler(metricsService, projectRepo, deploymentURLAdapter{repo: deploymentRepo}, cryptoSvc)
	observabilityHandler := observability.NewHandler(projectRepo, deploymentRepo, cryptoSvc)
	meHandler := user.NewHandler(userRepo)
	ghHandler := github.NewAPIHandler(ghClient, userRepo, cryptoSvc)

	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(middleware.RequestLogger())
	r.Use(httpMonitor.Middleware())

	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{cfg.FrontendOrigin},
		AllowMethods:     []string{"GET", "POST", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Authorization", "Content-Type"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	r.GET("/healthz", func(c *gin.Context) { c.JSON(200, gin.H{"ok": true}) })
	r.GET("/metrics", gin.WrapH(httpMonitor))

	r.GET("/auth/github/login", authHandler.Login)
	r.GET("/auth/github/callback", authHandler.Callback)
	r.POST("/auth/logout", authHandler.Logout)

	api := r.Group("/api")
	api.Use(middleware.Auth(jwtSvc))
	api.GET("/me", meHandler.Me)
	api.GET("/github/repos", ghHandler.ListRepos)

	api.GET("/projects", projectHandler.List)
	api.POST("/projects", projectHandler.Create)
	api.DELETE("/projects/:id", projectHandler.Delete)
	api.PATCH("/projects/:id/metadata", projectHandler.UpdateMetadata)
	api.GET("/projects/:id/files", projectHandler.ListFiles)
	api.GET("/projects/:id/file", projectHandler.GetFileContent)
	api.POST("/projects/:id/deploy-target", projectHandler.UpdateDeployTarget)
	api.POST("/projects/:id/analyze", projectHandler.Analyze)
	api.POST("/projects/:id/deploy", deploymentHandler.Deploy)
	if cfg.EnableTestEndpoints {
		api.POST("/projects/:id/simulate-degradation", deploymentHandler.SimulateDegradation)
	}
	api.GET("/projects/:id/deployments", deploymentHandler.ListByProject)
	api.GET("/projects/:id/metrics", metricsHandler.GetProjectMetrics)
	api.GET("/projects/:id/health", observabilityHandler.GetProjectHealth)
	api.GET("/projects/:id/runtime", observabilityHandler.GetProjectHealth)
	api.GET("/projects/:id/logs", observabilityHandler.GetProjectLogs)
	api.POST("/deployments/:id/rollback", deploymentHandler.Rollback)

	log.Info().Str("port", cfg.Port).Msg("backend starting")
	if err := r.Run("0.0.0.0:" + cfg.Port); err != nil {
		log.Fatal().Err(err).Msg("server stopped")
	}
}
