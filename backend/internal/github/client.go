package github

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"strconv"
	"strings"
	"time"

	ghv3 "github.com/google/go-github/v66/github"
	"golang.org/x/oauth2"
)

type Client struct {
	http *http.Client
}

func NewClient(httpClient *http.Client) *Client {
	if httpClient == nil {
		httpClient = http.DefaultClient
	}
	return &Client{http: httpClient}
}

type tokenResp struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	Scope       string `json:"scope"`
	Error       string `json:"error"`
	ErrorDesc   string `json:"error_description"`
}

func (c *Client) ExchangeCode(ctx context.Context, clientID, clientSecret, code, redirectURL string) (string, error) {
	form := url.Values{}
	form.Set("client_id", clientID)
	form.Set("client_secret", clientSecret)
	form.Set("code", code)
	form.Set("redirect_uri", redirectURL)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://github.com/login/oauth/access_token", bytes.NewBufferString(form.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := c.http.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("github token exchange failed: %s", string(body))
	}

	var tr tokenResp
	if err := json.Unmarshal(body, &tr); err != nil {
		return "", err
	}
	if tr.Error != "" {
		return "", fmt.Errorf("github oauth error: %s (%s)", tr.Error, tr.ErrorDesc)
	}
	if tr.AccessToken == "" {
		return "", errors.New("github oauth: empty access_token")
	}
	return tr.AccessToken, nil
}

type GitHubUser struct {
	ID    int64   `json:"id"`
	Login string  `json:"login"`
	Email *string `json:"email"`
}

func (c *Client) GetUser(ctx context.Context, accessToken string) (GitHubUser, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.github.com/user", nil)
	if err != nil {
		return GitHubUser{}, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("Authorization", "Bearer "+accessToken)

	resp, err := c.http.Do(req)
	if err != nil {
		return GitHubUser{}, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return GitHubUser{}, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return GitHubUser{}, fmt.Errorf("github /user failed: %s", string(body))
	}
	var u GitHubUser
	if err := json.Unmarshal(body, &u); err != nil {
		return GitHubUser{}, err
	}
	return u, nil
}

type emailItem struct {
	Email    string `json:"email"`
	Primary  bool   `json:"primary"`
	Verified bool   `json:"verified"`
}

func (c *Client) GetPrimaryEmail(ctx context.Context, accessToken string) (*string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.github.com/user/emails", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("Authorization", "Bearer "+accessToken)

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("github /user/emails failed: %s", string(body))
	}

	var items []emailItem
	if err := json.Unmarshal(body, &items); err != nil {
		return nil, err
	}
	for _, it := range items {
		if it.Primary && it.Verified && it.Email != "" {
			e := it.Email
			return &e, nil
		}
	}
	for _, it := range items {
		if it.Verified && it.Email != "" {
			e := it.Email
			return &e, nil
		}
	}
	return nil, nil
}

type Repo struct {
	Name          string `json:"name"`
	FullName      string `json:"full_name"`
	CloneURL      string `json:"clone_url"`
	DefaultBranch string `json:"default_branch"`
	HTMLURL       string `json:"html_url"`
	Private       bool   `json:"private"`
}

type RepoFile struct {
	Path string `json:"path"`
	Name string `json:"name"`
	Type string `json:"type"`
	Size int64  `json:"size"`
}

func (c *Client) ListRepos(ctx context.Context, accessToken string) ([]Repo, error) {
	var all []Repo
	for page := 1; page <= 10; page++ {
		u := "https://api.github.com/user/repos?per_page=100&sort=updated&page=" + strconv.Itoa(page)
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("Accept", "application/vnd.github+json")
		req.Header.Set("Authorization", "Bearer "+accessToken)

		// keep total bounded; callers can increase if needed
		cctx, cancel := context.WithTimeout(ctx, 10*time.Second)
		req = req.WithContext(cctx)

		resp, err := c.http.Do(req)
		if err != nil {
			cancel()
			return nil, err
		}
		body, err := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		cancel()
		if err != nil {
			return nil, err
		}
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			return nil, fmt.Errorf("github /user/repos failed: %s", string(body))
		}

		var items []Repo
		if err := json.Unmarshal(body, &items); err != nil {
			return nil, err
		}
		all = append(all, items...)
		if len(items) < 100 {
			break
		}
	}
	return all, nil
}

func ParseGitHubRepoURL(raw string) (owner string, name string, err error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return "", "", err
	}
	if !strings.Contains(u.Host, "github.com") {
		return "", "", errors.New("unsupported repository host")
	}
	p := strings.Trim(strings.TrimSuffix(u.Path, ".git"), "/")
	parts := strings.Split(p, "/")
	if len(parts) < 2 || parts[0] == "" || parts[1] == "" {
		return "", "", errors.New("invalid github repository url")
	}
	return parts[0], path.Base(parts[1]), nil
}

func (c *Client) CreatePullRequest(ctx context.Context, accessToken, owner, repoName, headBranch, baseBranch, title, body string) (string, error) {
	ts := oauth2.StaticTokenSource(&oauth2.Token{AccessToken: accessToken})
	hc := oauth2.NewClient(ctx, ts)
	client := ghv3.NewClient(hc)

	pr, _, err := client.PullRequests.Create(ctx, owner, repoName, &ghv3.NewPullRequest{
		Title: ghv3.String(title),
		Head:  ghv3.String(headBranch),
		Base:  ghv3.String(baseBranch),
		Body:  ghv3.String(body),
	})
	if err != nil {
		return "", err
	}
	if pr.GetHTMLURL() == "" {
		return "", errors.New("empty pull request url")
	}
	return pr.GetHTMLURL(), nil
}

func (c *Client) ListRepoFiles(ctx context.Context, accessToken, owner, repoName, ref, dirPath string) ([]RepoFile, error) {
	ts := oauth2.StaticTokenSource(&oauth2.Token{AccessToken: accessToken})
	hc := oauth2.NewClient(ctx, ts)
	client := ghv3.NewClient(hc)

	path := strings.TrimSpace(dirPath)
	if path == "/" {
		path = ""
	}

	opts := &ghv3.RepositoryContentGetOptions{}
	if strings.TrimSpace(ref) != "" {
		opts.Ref = strings.TrimSpace(ref)
	}

	_, dir, _, err := client.Repositories.GetContents(ctx, owner, repoName, path, opts)
	if err != nil {
		return nil, err
	}

	out := make([]RepoFile, 0, len(dir))
	for _, it := range dir {
		out = append(out, RepoFile{
			Path: it.GetPath(),
			Name: it.GetName(),
			Type: it.GetType(),
			Size: int64(it.GetSize()),
		})
	}
	return out, nil
}

func (c *Client) GetRepoFileContent(ctx context.Context, accessToken, owner, repoName, ref, filePath string) (string, error) {
	ts := oauth2.StaticTokenSource(&oauth2.Token{AccessToken: accessToken})
	hc := oauth2.NewClient(ctx, ts)
	client := ghv3.NewClient(hc)

	path := strings.TrimSpace(filePath)
	if path == "" || path == "/" {
		return "", errors.New("file path is required")
	}

	opts := &ghv3.RepositoryContentGetOptions{}
	if strings.TrimSpace(ref) != "" {
		opts.Ref = strings.TrimSpace(ref)
	}

	file, _, _, err := client.Repositories.GetContents(ctx, owner, repoName, path, opts)
	if err != nil {
		return "", err
	}
	if file == nil || file.GetType() != "file" {
		return "", errors.New("not a file")
	}

	content, err := file.GetContent()
	if err != nil {
		return "", err
	}
	return content, nil
}
