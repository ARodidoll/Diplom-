package config

import (
	"errors"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	Port string

	DatabaseURL string

	JWTSecret   string
	JWTTTLHours int

	AccessTokenEncKey string

	FrontendOrigin string
	CookieSecure   bool

	GitHubClientID     string
	GitHubClientSecret string
	GitHubRedirectURL  string

	GitOpsRepoURL     string
	GitOpsRepoPath    string
	GitOpsAuthToken   string
	ContainerRegistry string

	ArgoCDServerURL string
	ArgoCDAuthToken string
	ArgoCDMock      bool

	DeployMock           bool
	DeployTimeoutSeconds int
	EnableTestEndpoints  bool

	PrometheusURL         string
	MonitoringWindowSec   int
	MonitoringIntervalSec int
	MaxErrorRatePct       float64
	MaxLatencyP95Ms       float64
	MaxPodRestarts        int

	SlackWebhookURL string
	SMTPHost        string
	SMTPPort        string
	SMTPUser        string
	SMTPPass        string
	EmailTo         string
	EmailFrom       string
}

func Load() (Config, error) {
	cfg := Config{
		Port:               getEnv("BACKEND_PORT", "8080"),
		DatabaseURL:        os.Getenv("DATABASE_URL"),
		JWTSecret:          os.Getenv("JWT_SECRET"),
		AccessTokenEncKey:  os.Getenv("ACCESS_TOKEN_ENC_KEY"),
		FrontendOrigin:     getEnv("FRONTEND_ORIGIN", "http://localhost:5173"),
		GitHubClientID:     os.Getenv("GITHUB_CLIENT_ID"),
		GitHubClientSecret: os.Getenv("GITHUB_CLIENT_SECRET"),
		GitHubRedirectURL:  os.Getenv("GITHUB_REDIRECT_URL"),
		GitOpsRepoURL:      os.Getenv("GITOPS_REPO_URL"),
		GitOpsRepoPath:     getEnv("GITOPS_REPO_PATH", "./gitops-repo"),
		GitOpsAuthToken:    os.Getenv("GITOPS_AUTH_TOKEN"),
		ContainerRegistry:  os.Getenv("CONTAINER_REGISTRY"),
		ArgoCDServerURL:    os.Getenv("ARGOCD_SERVER_URL"),
		ArgoCDAuthToken:    os.Getenv("ARGOCD_AUTH_TOKEN"),
		PrometheusURL:      getEnv("PROMETHEUS_URL", "http://localhost:9090"),
		SlackWebhookURL:    os.Getenv("SLACK_WEBHOOK_URL"),
		SMTPHost:           os.Getenv("SMTP_HOST"),
		SMTPPort:           getEnv("SMTP_PORT", "587"),
		SMTPUser:           os.Getenv("SMTP_USER"),
		SMTPPass:           os.Getenv("SMTP_PASS"),
		EmailTo:            os.Getenv("ALERT_EMAIL_TO"),
		EmailFrom:          os.Getenv("ALERT_EMAIL_FROM"),
	}

	if ttl := getEnv("JWT_TTL_HOURS", "24"); ttl != "" {
		v, err := strconv.Atoi(ttl)
		if err != nil {
			return Config{}, err
		}
		cfg.JWTTTLHours = v
	}

	cfg.CookieSecure = strings.EqualFold(getEnv("COOKIE_SECURE", "false"), "true")
	cfg.ArgoCDMock = strings.EqualFold(getEnv("ARGOCD_MOCK", "false"), "true")
	cfg.DeployMock = strings.EqualFold(getEnv("DEPLOY_MOCK", "false"), "true")
	cfg.EnableTestEndpoints = strings.EqualFold(getEnv("ENABLE_TEST_ENDPOINTS", "false"), "true")

	if timeout := getEnv("DEPLOY_TIMEOUT_SECONDS", "180"); timeout != "" {
		v, err := strconv.Atoi(timeout)
		if err != nil {
			return Config{}, err
		}
		cfg.DeployTimeoutSeconds = v
	}

	if window := getEnv("MONITORING_WINDOW_SECONDS", "300"); window != "" {
		v, err := strconv.Atoi(window)
		if err != nil {
			return Config{}, err
		}
		cfg.MonitoringWindowSec = v
	}

	if interval := getEnv("MONITORING_INTERVAL_SECONDS", "30"); interval != "" {
		v, err := strconv.Atoi(interval)
		if err != nil {
			return Config{}, err
		}
		cfg.MonitoringIntervalSec = v
	}

	if maxErr := getEnv("MAX_ERROR_RATE_PCT", "5"); maxErr != "" {
		v, err := strconv.ParseFloat(maxErr, 64)
		if err != nil {
			return Config{}, err
		}
		cfg.MaxErrorRatePct = v
	}

	if maxLatency := getEnv("MAX_LATENCY_P95_MS", "2000"); maxLatency != "" {
		v, err := strconv.ParseFloat(maxLatency, 64)
		if err != nil {
			return Config{}, err
		}
		cfg.MaxLatencyP95Ms = v
	}

	if maxRestarts := getEnv("MAX_POD_RESTARTS", "3"); maxRestarts != "" {
		v, err := strconv.Atoi(maxRestarts)
		if err != nil {
			return Config{}, err
		}
		cfg.MaxPodRestarts = v
	}

	if cfg.DatabaseURL == "" {
		return Config{}, errors.New("DATABASE_URL is required")
	}
	if cfg.JWTSecret == "" {
		return Config{}, errors.New("JWT_SECRET is required")
	}
	if cfg.AccessTokenEncKey == "" {
		return Config{}, errors.New("ACCESS_TOKEN_ENC_KEY is required")
	}
	if cfg.GitHubClientID == "" || cfg.GitHubClientSecret == "" || cfg.GitHubRedirectURL == "" {
		return Config{}, errors.New("GITHUB_CLIENT_ID, GITHUB_CLIENT_SECRET, GITHUB_REDIRECT_URL are required")
	}

	return cfg, nil
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
