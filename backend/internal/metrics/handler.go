package metrics

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"golang.org/x/crypto/ssh"

	"diplom/backend/internal/auth"
	"diplom/backend/internal/project"
)

type Handler struct {
	svc      *Service
	projects *project.Repo
	urlSrc   deploymentURLSource
	crypto   *auth.CryptoService
	http     *http.Client
}

type deploymentURLSource interface {
	LatestURLByProject(ctx context.Context, projectID string) (string, error)
}

func NewHandler(svc *Service, projects *project.Repo, urlSrc deploymentURLSource, crypto *auth.CryptoService) *Handler {
	return &Handler{svc: svc, projects: projects, urlSrc: urlSrc, crypto: crypto, http: &http.Client{Timeout: 8 * time.Second}}
}

func (h *Handler) GetProjectMetrics(c *gin.Context) {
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

	p, err := h.projects.GetByID(c.Request.Context(), uid, projectID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "project_not_found"})
		return
	}

	if strings.EqualFold(strings.TrimSpace(p.DeployMode), "remote_ssh") {
		cpu, mem, restarts, err := h.collectRemoteDockerMetrics(c.Request.Context(), p)
		if err != nil {
			c.JSON(http.StatusBadGateway, gin.H{"error": "metrics_failed", "details": err.Error()})
			return
		}

		latencyMs := 0.0
		errorRate := 0.0
		targetURL := h.resolveTargetURL(c.Request.Context(), p)
		if strings.TrimSpace(targetURL) != "" {
			probeStart := time.Now()
			req, _ := http.NewRequestWithContext(c.Request.Context(), http.MethodGet, targetURL, nil)
			resp, reqErr := h.http.Do(req)
			latencyMs = float64(time.Since(probeStart).Milliseconds())
			if reqErr != nil {
				errorRate = 100
			} else {
				if resp.StatusCode >= 400 {
					errorRate = 100
				}
				_ = resp.Body.Close()
			}
		}

		now := time.Now().UTC()
		c.JSON(http.StatusOK, gin.H{
			"cpu_usage":      cpu,
			"memory_usage":   mem,
			"request_rate":   0,
			"error_rate":     errorRate,
			"latency_p95_ms": latencyMs,
			"pod_restarts":   restarts,
			"updated_at":     now,
			"samples":        []Snapshot{},
		})
		return
	}

	limit := 30
	if raw := c.Query("limit"); raw != "" {
		if v, err := strconv.Atoi(raw); err == nil && v > 0 && v <= 200 {
			limit = v
		}
	}

	// Refresh once on read so metrics table is populated even between deploy windows.
	namespace := "project-" + strings.ToLower(strings.ReplaceAll(projectID, "_", "-"))
	appName := sanitizeForK8s(p.RepoName)
	_, _ = h.svc.CollectAndStore(c.Request.Context(), projectID, namespace, appName)

	resp, err := h.svc.LatestWithSamples(c.Request.Context(), projectID, limit)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "metrics_failed", "details": err.Error()})
		return
	}
	c.JSON(http.StatusOK, resp)
}

func sanitizeForK8s(name string) string {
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
	if s == "" {
		return "app"
	}
	if len(s) > 50 {
		return strings.Trim(s[:50], "-")
	}
	return s
}

func (h *Handler) collectRemoteDockerMetrics(ctx context.Context, p project.Project) (float64, float64, int, error) {
	client, sudoPassword, containerName, err := h.openRemoteDockerClient(p)
	if err != nil {
		return 0, 0, 0, err
	}
	defer func() { _ = client.Close() }()

	statsCmd := fmt.Sprintf("if docker info >/dev/null 2>&1; then docker stats --no-stream --format '{{.CPUPerc}}|{{.MemPerc}}' %s; elif [ -n \"$SUDO_PASS\" ]; then printf '%%s\\n' \"$SUDO_PASS\" | sudo -S docker stats --no-stream --format '{{.CPUPerc}}|{{.MemPerc}}' %s; else sudo -n docker stats --no-stream --format '{{.CPUPerc}}|{{.MemPerc}}' %s; fi", shellQuote(containerName), shellQuote(containerName), shellQuote(containerName))
	out, err := runRemoteCommand(ctx, client, sudoPassword, statsCmd)
	if err != nil {
		return 0, 0, 0, err
	}
	parts := strings.Split(strings.TrimSpace(out), "|")
	if len(parts) < 2 {
		return 0, 0, 0, errors.New("remote metrics parse failed")
	}

	cpu, err := parsePercent(parts[0])
	if err != nil {
		return 0, 0, 0, err
	}
	mem, err := parsePercent(parts[1])
	if err != nil {
		return 0, 0, 0, err
	}

	restartCmd := fmt.Sprintf("if docker info >/dev/null 2>&1; then docker inspect -f '{{.RestartCount}}' %s; elif [ -n \"$SUDO_PASS\" ]; then printf '%%s\\n' \"$SUDO_PASS\" | sudo -S docker inspect -f '{{.RestartCount}}' %s; else sudo -n docker inspect -f '{{.RestartCount}}' %s; fi", shellQuote(containerName), shellQuote(containerName), shellQuote(containerName))
	rOut, err := runRemoteCommand(ctx, client, sudoPassword, restartCmd)
	if err != nil {
		return cpu, mem, 0, nil
	}
	rCount, err := strconv.Atoi(strings.TrimSpace(rOut))
	if err != nil {
		rCount = 0
	}

	return cpu, mem, rCount, nil
}

func (h *Handler) openRemoteDockerClient(p project.Project) (*ssh.Client, string, string, error) {
	if h.crypto == nil {
		return nil, "", "", errors.New("crypto_not_configured")
	}
	if p.RemoteHost == nil || strings.TrimSpace(*p.RemoteHost) == "" || p.RemoteUser == nil || strings.TrimSpace(*p.RemoteUser) == "" {
		return nil, "", "", errors.New("remote_target_not_configured")
	}

	containerName := "app-" + strings.ToLower(strings.ReplaceAll(p.ID, "-", ""))
	host := strings.TrimSpace(*p.RemoteHost)
	user := strings.TrimSpace(*p.RemoteUser)
	port := 22
	if p.RemotePort != nil && *p.RemotePort > 0 {
		port = *p.RemotePort
	}

	authType := strings.ToLower(strings.TrimSpace(p.RemoteAuthType))
	if authType == "" {
		authType = "password"
	}

	var methods []ssh.AuthMethod
	sudoPassword := ""
	if authType == "private_key" {
		if p.RemotePrivateKey == nil || strings.TrimSpace(*p.RemotePrivateKey) == "" {
			return nil, "", "", errors.New("remote_private_key_required")
		}
		keyText, err := h.crypto.Decrypt(*p.RemotePrivateKey)
		if err != nil {
			return nil, "", "", errors.New("remote_private_key_decrypt_failed")
		}
		if p.RemotePassphrase != nil && strings.TrimSpace(*p.RemotePassphrase) != "" {
			passphrase, err := h.crypto.Decrypt(*p.RemotePassphrase)
			if err != nil {
				return nil, "", "", errors.New("remote_key_passphrase_decrypt_failed")
			}
			signer, err := ssh.ParsePrivateKeyWithPassphrase([]byte(keyText), []byte(passphrase))
			if err != nil {
				return nil, "", "", err
			}
			methods = []ssh.AuthMethod{ssh.PublicKeys(signer)}
		} else {
			signer, err := ssh.ParsePrivateKey([]byte(keyText))
			if err != nil {
				return nil, "", "", err
			}
			methods = []ssh.AuthMethod{ssh.PublicKeys(signer)}
		}
		if p.RemotePassword != nil && strings.TrimSpace(*p.RemotePassword) != "" {
			if pass, err := h.crypto.Decrypt(*p.RemotePassword); err == nil {
				sudoPassword = strings.TrimSpace(pass)
			}
		}
	} else {
		if p.RemotePassword == nil || strings.TrimSpace(*p.RemotePassword) == "" {
			return nil, "", "", errors.New("remote_credentials_required")
		}
		pass, err := h.crypto.Decrypt(*p.RemotePassword)
		if err != nil {
			return nil, "", "", errors.New("remote_password_decrypt_failed")
		}
		sudoPassword = strings.TrimSpace(pass)
		kbi := ssh.KeyboardInteractive(func(_ string, _ string, questions []string, _ []bool) ([]string, error) {
			ans := make([]string, len(questions))
			for i := range ans {
				ans[i] = sudoPassword
			}
			return ans, nil
		})
		methods = []ssh.AuthMethod{ssh.Password(sudoPassword), kbi}
	}

	client, err := ssh.Dial("tcp", fmt.Sprintf("%s:%d", host, port), &ssh.ClientConfig{
		User:            user,
		Auth:            methods,
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
		Timeout:         15 * time.Second,
	})
	if err != nil {
		return nil, "", "", err
	}

	return client, sudoPassword, containerName, nil
}

func runRemoteCommand(ctx context.Context, client *ssh.Client, sudoPassword, command string) (string, error) {
	wrapped := "bash -lc " + shellQuote("set -e\nSUDO_PASS="+shellQuote(sudoPassword)+"\n"+command)
	resultCh := make(chan struct {
		out string
		err error
	}, 1)

	go func() {
		session, err := client.NewSession()
		if err != nil {
			resultCh <- struct {
				out string
				err error
			}{"", err}
			return
		}
		defer func() { _ = session.Close() }()
		out, err := session.CombinedOutput(wrapped)
		resultCh <- struct {
			out string
			err error
		}{string(out), err}
	}()

	select {
	case <-ctx.Done():
		return "", ctx.Err()
	case r := <-resultCh:
		if r.err != nil {
			return r.out, fmt.Errorf("%w: %s", r.err, strings.TrimSpace(r.out))
		}
		return strings.TrimSpace(r.out), nil
	}
}

func parsePercent(v string) (float64, error) {
	s := strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(v), "%"))
	if s == "" {
		return 0, nil
	}
	return strconv.ParseFloat(s, 64)
}

func shellQuote(v string) string {
	return "'" + strings.ReplaceAll(v, "'", "'\"'\"'") + "'"
}

func (h *Handler) resolveTargetURL(ctx context.Context, p project.Project) string {
	if h.urlSrc != nil {
		if u, err := h.urlSrc.LatestURLByProject(ctx, p.ID); err == nil {
			u = strings.TrimSpace(u)
			if u != "" {
				return u
			}
		}
	}
	if p.ProductionURL != nil {
		return strings.TrimSpace(*p.ProductionURL)
	}
	return ""
}
