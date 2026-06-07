package argocd

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
)

type Client struct {
	HTTP     *http.Client
	Server   string
	Token    string
	Insecure bool
	Mock     bool
}

type AppSpec struct {
	Name      string
	RepoURL   string
	Path      string
	Namespace string
}

type AppStatus struct {
	Status string
	Health string
}

func (c *Client) CreateApplication(ctx context.Context, spec AppSpec) error {
	if c.Mock {
		return nil
	}
	if c.Server == "" || c.Token == "" {
		return errors.New("argocd is not configured")
	}

	payload := map[string]any{
		"metadata": map[string]any{"name": spec.Name},
		"spec": map[string]any{
			"project": "default",
			"source": map[string]any{
				"repoURL":        spec.RepoURL,
				"path":           spec.Path,
				"targetRevision": "HEAD",
			},
			"destination": map[string]any{
				"server":    "https://kubernetes.default.svc",
				"namespace": spec.Namespace,
			},
			"syncPolicy": map[string]any{
				"automated": map[string]any{"prune": true, "selfHeal": true},
			},
		},
	}
	body, _ := json.Marshal(payload)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(c.Server, "/")+"/api/v1/applications", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.Token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.http().Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		b, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("argocd create application failed: %s", string(b))
	}
	return nil
}

func (c *Client) GetApplicationStatus(ctx context.Context, appName string) (AppStatus, error) {
	if c.Mock {
		return AppStatus{Status: "healthy", Health: "healthy"}, nil
	}
	if c.Server == "" || c.Token == "" {
		return AppStatus{}, errors.New("argocd is not configured")
	}

	url := strings.TrimRight(c.Server, "/") + "/api/v1/applications/" + appName
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return AppStatus{}, err
	}
	req.Header.Set("Authorization", "Bearer "+c.Token)

	resp, err := c.http().Do(req)
	if err != nil {
		return AppStatus{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		b, _ := io.ReadAll(resp.Body)
		return AppStatus{}, fmt.Errorf("argocd get application failed: %s", string(b))
	}

	var raw struct {
		Status struct {
			Health struct {
				Status string `json:"status"`
			} `json:"health"`
			Sync struct {
				Status string `json:"status"`
			} `json:"sync"`
		} `json:"status"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return AppStatus{}, err
	}
	return AppStatus{
		Status: strings.ToLower(raw.Status.Sync.Status),
		Health: strings.ToLower(raw.Status.Health.Status),
	}, nil
}

func (c *Client) http() *http.Client {
	if c.HTTP != nil {
		return c.HTTP
	}
	return http.DefaultClient
}
