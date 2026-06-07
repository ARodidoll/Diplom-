package deployment

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type simulateDegradationRequest struct {
	Reason string `json:"reason"`
}

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) Deploy(c *gin.Context) {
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

	res, err := h.svc.Deploy(c.Request.Context(), uid, projectID)
	if err != nil {
		errMsg := err.Error()
		switch err.Error() {
		case ErrDockerfileNotFound:
			c.JSON(http.StatusBadRequest, gin.H{"error": "dockerfile_not_found"})
		case ErrRegistryNotConfigured:
			c.JSON(http.StatusBadRequest, gin.H{"error": "registry_not_configured"})
		case ErrGitOpsRemoteNotConfigured:
			c.JSON(http.StatusBadRequest, gin.H{"error": "gitops_remote_not_configured"})
		case ErrGitOpsTokenNotConfigured:
			c.JSON(http.StatusBadRequest, gin.H{"error": "gitops_token_not_configured"})
		case ErrArgoCDNotConfigured:
			c.JSON(http.StatusBadRequest, gin.H{"error": "argocd_not_configured"})
		case ErrGUIAppNotSupported:
			c.JSON(http.StatusBadRequest, gin.H{"error": "gui_app_not_supported"})
		case ErrNodeStartScriptMissing:
			c.JSON(http.StatusBadRequest, gin.H{"error": "node_start_script_missing"})
		case ErrRemoteTargetNotConfigured:
			c.JSON(http.StatusBadRequest, gin.H{"error": "remote_target_not_configured"})
		default:
			if strings.HasPrefix(errMsg, ErrRemoteDeployFailed) {
				c.JSON(http.StatusBadGateway, gin.H{"error": "remote_deploy_failed", "details": errMsg})
			} else {
				c.JSON(http.StatusBadGateway, gin.H{"error": "deploy_failed", "details": errMsg})
			}
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":    res.Status,
		"namespace": res.Namespace,
		"url":       res.URL,
	})
}

func (h *Handler) ListByProject(c *gin.Context) {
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

	items, err := h.svc.ListDeployments(c.Request.Context(), uid, projectID)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "deployments_failed"})
		return
	}
	c.JSON(http.StatusOK, items)
}

func (h *Handler) Rollback(c *gin.Context) {
	userID, _ := c.Get("user_id")
	uid, _ := userID.(string)
	if uid == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	deploymentID := c.Param("id")
	if _, err := uuid.Parse(deploymentID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "bad_request"})
		return
	}

	if err := h.svc.Rollback(c.Request.Context(), uid, deploymentID); err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "rollback_failed", "details": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "rollback_started"})
}

func (h *Handler) SimulateDegradation(c *gin.Context) {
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

	var req simulateDegradationRequest
	_ = c.ShouldBindJSON(&req)

	if err := h.svc.TriggerAutoRollbackForProject(c.Request.Context(), uid, projectID, req.Reason); err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "simulate_degradation_failed", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "auto_rollback_triggered"})
}
