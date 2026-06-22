package observability

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"golang.org/x/crypto/ssh"

	"diplom/backend/internal/auth"
	"diplom/backend/internal/deployment"
	"diplom/backend/internal/project"
)

type Handler struct {
	projects   *project.Repo
	deployRepo *deployment.Repo
	crypto     *auth.CryptoService
	httpClient *http.Client
}

func NewHandler(projects *project.Repo, deployRepo *deployment.Repo, crypto *auth.CryptoService) *Handler {
	return &Handler{
		projects:   projects,
		deployRepo: deployRepo,
		crypto:     crypto,
		httpClient: &http.Client{Timeout: 8 * time.Second},
	}
}

func (h *Handler) GetProjectLogs(c *gin.Context) {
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

	items, err := h.deployRepo.ListByProject(c.Request.Context(), p.ID)
	if err != nil || len(items) == 0 {
		c.JSON(http.StatusOK, gin.H{"logs": "", "note": "no deployments yet"})
		return
	}

	latest := items[0]
	if latest.Namespace == nil {
		c.JSON(http.StatusOK, gin.H{"logs": "", "note": "namespace is unknown"})
		return
	}
	ns := strings.TrimSpace(*latest.Namespace)

	if strings.EqualFold(ns, "remote") {
		// Remote SSH path: only attempt if credentials are actually present.
		if p.RemoteHost == nil || strings.TrimSpace(*p.RemoteHost) == "" ||
			p.RemoteUser == nil || strings.TrimSpace(*p.RemoteUser) == "" {
			c.JSON(http.StatusOK, gin.H{
				"logs": "",
				"note": "remote deployment credentials are not configured; " +
					"configure remote_ssh target in project settings to enable live logs",
			})
			return
		}
		logs, err := h.fetchRemoteDockerLogs(c.Request.Context(), p, 200)
		if err != nil {
			// Treat all remote-log errors as soft: never break the UI polling.
			c.JSON(http.StatusOK, gin.H{"logs": "", "note": "remote logs unavailable: " + err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"logs": logs, "note": "remote logs via docker logs"})
		return
	}

	// Local docker fallback: try "docker logs <container>" before kubectl.
	if localLogs, err := fetchLocalDockerLogs(c.Request.Context(), p.ID, 200); err == nil && strings.TrimSpace(localLogs) != "" {
		c.JSON(http.StatusOK, gin.H{"logs": localLogs, "note": "local docker logs"})
		return
	}

	// Try kubectl (available when a real K8s cluster is configured).
	logs, err := fetchLogs(c.Request.Context(), ns, sanitizeForK8s(p.RepoName), 200)
	if err != nil {
		// Logs are non-critical — always return 200 so the frontend poller
		// does not show a stream of errors to the user.
		note := "Логи недоступны: приложение запущено в режиме симуляции (kubectl не настроен)"
		if !isKubectlUnavailable(err) {
			note = "Логи временно недоступны"
		}
		c.JSON(http.StatusOK, gin.H{"logs": "", "note": note})
		return
	}

	c.JSON(http.StatusOK, gin.H{"logs": logs})
}

func (h *Handler) GetProjectHealth(c *gin.Context) {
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

	items, err := h.deployRepo.ListByProject(c.Request.Context(), p.ID)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "health_check_failed"})
		return
	}

	latestStatus := "unknown"
	latestHealth := "unknown"
	if len(items) > 0 {
		latestStatus = strings.TrimSpace(items[0].Status)
		if items[0].Health != nil && strings.TrimSpace(*items[0].Health) != "" {
			latestHealth = strings.TrimSpace(*items[0].Health)
		} else {
			latestHealth = latestStatus
		}
	}

	targetURL := ""
	if len(items) > 0 && items[0].URL != nil {
		targetURL = strings.TrimSpace(*items[0].URL)
	}
	if targetURL == "" && p.ProductionURL != nil {
		targetURL = strings.TrimSpace(*p.ProductionURL)
	}

	httpStatus := 0
	running := false
	reason := "no_target_url"

	if targetURL != "" {
		req, _ := http.NewRequestWithContext(c.Request.Context(), http.MethodGet, targetURL, nil)
		resp, reqErr := h.httpClient.Do(req)
		if reqErr == nil {
			httpStatus = resp.StatusCode
			_ = resp.Body.Close()
			running = resp.StatusCode >= 200 && resp.StatusCode < 400
			if running {
				reason = "ok"
			} else {
				reason = "http_unhealthy"
			}
		} else {
			var netErr net.Error
			if ok := strings.Contains(strings.ToLower(reqErr.Error()), "connection refused"); ok {
				reason = "connection_refused"
			} else if errors.As(reqErr, &netErr) && netErr.Timeout() {
				reason = "timeout"
			} else {
				reason = "request_failed"
			}
		}
	}

	state := "stopped"
	if running {
		state = "running"
	} else if latestStatus == "deploying" {
		state = "unknown"
	}

	c.JSON(http.StatusOK, gin.H{
		"state":             state,
		"running":           running,
		"target_url":        targetURL,
		"http_status":       httpStatus,
		"reason":            reason,
		"deployment_status": latestStatus,
		"deployment_health": latestHealth,
		"checked_at":        time.Now().UTC(),
	})
}

func fetchLogs(ctx context.Context, namespace string, appName string, tail int) (string, error) {
	if tail <= 0 {
		tail = 200
	}
	cctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	cmd := exec.CommandContext(cctx, "kubectl", "logs", "-n", strings.TrimSpace(namespace), "deploy/"+strings.TrimSpace(appName), "--tail", strconv.Itoa(tail))
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", err
	}
	return string(out), nil
}

func sanitizeForK8s(name string) string {
	s := strings.ToLower(strings.TrimSpace(name))
	s = strings.ReplaceAll(s, "_", "-")
	s = strings.ReplaceAll(s, " ", "-")
	if s == "" {
		return "app"
	}
	return s
}

func (h *Handler) fetchRemoteDockerLogs(ctx context.Context, p project.Project, tail int) (string, error) {
	if tail <= 0 {
		tail = 200
	}
	client, sudoPassword, containerName, err := h.openRemoteDockerClient(p)
	if err != nil {
		return "", err
	}
	defer func() { _ = client.Close() }()

	cmd := fmt.Sprintf("if docker info >/dev/null 2>&1; then docker logs --tail %d %s; elif [ -n \"$SUDO_PASS\" ]; then printf '%%s\\n' \"$SUDO_PASS\" | sudo -S docker logs --tail %d %s; else sudo -n docker logs --tail %d %s; fi", tail, shellQuote(containerName), tail, shellQuote(containerName), tail, shellQuote(containerName))
	out, err := runRemoteCommand(ctx, client, sudoPassword, cmd)
	if err != nil {
		return "", err
	}
	return out, nil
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

func shellQuote(v string) string {
	return "'" + strings.ReplaceAll(v, "'", "'\"'\"'") + "'"
}

// isKubectlUnavailable returns true when the error is caused by kubectl binary
// not being present on the PATH (common in plain Docker Compose setups).
func isKubectlUnavailable(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "executable file not found") ||
		strings.Contains(msg, "exec: \"kubectl\"") ||
		strings.Contains(msg, "no such file or directory") ||
		strings.Contains(msg, "kubectl: not found")
}

// fetchLocalDockerLogs tries to read logs from a locally running Docker
// container named after the project ID (pattern used by the local deploy path).
func fetchLocalDockerLogs(ctx context.Context, projectID string, tail int) (string, error) {
	if tail <= 0 {
		tail = 200
	}
	containerName := "app-" + strings.ToLower(strings.ReplaceAll(projectID, "-", ""))
	cctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	out, err := exec.CommandContext(cctx, "docker", "logs", "--tail", strconv.Itoa(tail), containerName).CombinedOutput()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}
