package github

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"

	"diplom/backend/internal/auth"
	"diplom/backend/internal/user"
)

type APIHandler struct {
	gh        *Client
	users     *user.Repo
	cryptoSvc *auth.CryptoService
}

func NewAPIHandler(gh *Client, users *user.Repo, cryptoSvc *auth.CryptoService) *APIHandler {
	return &APIHandler{gh: gh, users: users, cryptoSvc: cryptoSvc}
}

func (h *APIHandler) ListRepos(c *gin.Context) {
	userID, _ := c.Get("user_id")
	uid, _ := userID.(string)
	if uid == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	u, err := h.users.GetByID(c.Request.Context(), uid)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	token, err := h.cryptoSvc.Decrypt(u.AccessToken)
	if err != nil {
		log.Error().Err(err).Msg("access token decrypt failed")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal_error"})
		return
	}

	repos, err := h.gh.ListRepos(c.Request.Context(), token)
	if err != nil {
		log.Error().Err(err).Msg("github list repos failed")
		c.JSON(http.StatusBadGateway, gin.H{"error": "github_api_failed"})
		return
	}

	out := make([]gin.H, 0, len(repos))
	for _, r := range repos {
		out = append(out, gin.H{
			"name":           r.Name,
			"full_name":      r.FullName,
			"clone_url":      r.CloneURL,
			"default_branch": r.DefaultBranch,
			"repo_url":       r.HTMLURL,
			"private":        r.Private,
		})
	}
	c.JSON(http.StatusOK, out)
}
