package github

import (
	"crypto/rand"
	"encoding/base64"
	"net/http"
	"net/url"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"

	"diplom/backend/internal/auth"
	"diplom/backend/internal/config"
	"diplom/backend/internal/user"
)

const (
	oauthStateCookieName = "oauth_state"
	sessionCookieName    = "session"
)

type AuthHandler struct {
	cfg       config.Config
	gh        *Client
	users     *user.Repo
	jwtSvc    *auth.JWTService
	cryptoSvc *auth.CryptoService
}

func NewAuthHandler(cfg config.Config, gh *Client, users *user.Repo, jwtSvc *auth.JWTService, cryptoSvc *auth.CryptoService) *AuthHandler {
	return &AuthHandler{
		cfg:       cfg,
		gh:        gh,
		users:     users,
		jwtSvc:    jwtSvc,
		cryptoSvc: cryptoSvc,
	}
}

func (h *AuthHandler) Login(c *gin.Context) {
	state, err := newState()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal_error"})
		return
	}

	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(oauthStateCookieName, state, 10*60, "/", "", h.cfg.CookieSecure, true)

	q := url.Values{}
	q.Set("client_id", h.cfg.GitHubClientID)
	q.Set("redirect_uri", h.cfg.GitHubRedirectURL)
	q.Set("state", state)
	q.Set("scope", "read:user user:email repo")

	c.Redirect(http.StatusFound, "https://github.com/login/oauth/authorize?"+q.Encode())
}

func (h *AuthHandler) Callback(c *gin.Context) {
	code := c.Query("code")
	state := c.Query("state")
	if code == "" || state == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "bad_request"})
		return
	}

	expectedState, err := c.Cookie(oauthStateCookieName)
	if err != nil || expectedState == "" || expectedState != state {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_state"})
		return
	}

	// clear state cookie
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(oauthStateCookieName, "", -1, "/", "", h.cfg.CookieSecure, true)

	ctx := c.Request.Context()
	accessToken, err := h.gh.ExchangeCode(ctx, h.cfg.GitHubClientID, h.cfg.GitHubClientSecret, code, h.cfg.GitHubRedirectURL)
	if err != nil {
		log.Error().Err(err).Msg("github code exchange failed")
		c.JSON(http.StatusBadGateway, gin.H{"error": "github_oauth_failed"})
		return
	}

	ghUser, err := h.gh.GetUser(ctx, accessToken)
	if err != nil {
		log.Error().Err(err).Msg("github get user failed")
		c.JSON(http.StatusBadGateway, gin.H{"error": "github_api_failed"})
		return
	}

	email := ghUser.Email
	if email == nil {
		e, err := h.gh.GetPrimaryEmail(ctx, accessToken)
		if err != nil {
			log.Warn().Err(err).Msg("github get email failed")
		} else {
			email = e
		}
	}

	enc, err := h.cryptoSvc.Encrypt(accessToken)
	if err != nil {
		log.Error().Err(err).Msg("access token encrypt failed")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal_error"})
		return
	}

	u, err := h.users.UpsertByGitHubID(ctx, ghUser.ID, ghUser.Login, email, enc)
	if err != nil {
		log.Error().Err(err).Msg("user upsert failed")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal_error"})
		return
	}

	jwtToken, err := h.jwtSvc.Mint(u.ID, u.Username)
	if err != nil {
		log.Error().Err(err).Msg("jwt mint failed")
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal_error"})
		return
	}

	maxAge := int((time.Duration(h.cfg.JWTTTLHours) * time.Hour).Seconds())
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(sessionCookieName, jwtToken, maxAge, "/", "", h.cfg.CookieSecure, true)

	log.Info().Str("user_id", u.ID).Str("username", u.Username).Msg("user login")
	c.Redirect(http.StatusFound, h.cfg.FrontendOrigin+"/dashboard")
}

func (h *AuthHandler) Logout(c *gin.Context) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(sessionCookieName, "", -1, "/", "", h.cfg.CookieSecure, true)
	c.Status(http.StatusNoContent)
}

func newState() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}
