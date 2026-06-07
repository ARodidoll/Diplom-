package git

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	gogit "github.com/go-git/go-git/v5"
	httpauth "github.com/go-git/go-git/v5/plumbing/transport/http"
)

type CloneResult struct {
	Path          string
	DefaultBranch string
}

type Cloner struct {
	maxRepoSizeBytes int64
}

func NewCloner(maxRepoSizeBytes int64) *Cloner {
	return &Cloner{maxRepoSizeBytes: maxRepoSizeBytes}
}

func normalizeGitHubCloneURL(repoURL string) string {
	trimmed := strings.TrimSpace(repoURL)
	if trimmed == "" {
		return trimmed
	}
	if strings.Contains(strings.ToLower(trimmed), "github.com/") && !strings.HasSuffix(strings.ToLower(trimmed), ".git") {
		return strings.TrimRight(trimmed, "/") + ".git"
	}
	return trimmed
}

func (c *Cloner) Clone(ctx context.Context, repoURL, accessToken string) (CloneResult, func(), error) {
	tmpDir, err := os.MkdirTemp("", "project-*")
	if err != nil {
		return CloneResult{}, func() {}, err
	}

	cleanup := func() {
		_ = os.RemoveAll(tmpDir)
	}

	cloneOpts := &gogit.CloneOptions{
		URL:   normalizeGitHubCloneURL(repoURL),
		Depth: 1,
	}
	if accessToken != "" {
		cloneOpts.Auth = &httpauth.BasicAuth{Username: "oauth2", Password: accessToken}
	}

	var repo *gogit.Repository
	const maxAttempts = 3
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		// Each attempt uses a fresh temp subdir so partial writes don't accumulate.
		attemptDir := tmpDir
		if attempt > 1 {
			_ = os.RemoveAll(tmpDir)
			tmpDir, err = os.MkdirTemp("", "project-*")
			if err != nil {
				return CloneResult{}, func() {}, err
			}
			cleanup = func() { _ = os.RemoveAll(tmpDir) }
			attemptDir = tmpDir
			cloneOpts.URL = normalizeGitHubCloneURL(repoURL)
			time.Sleep(time.Duration(attempt) * 500 * time.Millisecond)
		}
		repo, err = gogit.PlainCloneContext(ctx, attemptDir, false, cloneOpts)
		if err == nil {
			break
		}
		msg := strings.ToLower(err.Error())
		// Only retry on transient network errors; auth/size errors are permanent.
		if strings.Contains(msg, "authentication") || strings.Contains(msg, "authorization") ||
			strings.Contains(msg, "too large") {
			break
		}
		if attempt == maxAttempts {
			break
		}
	}
	if err != nil {
		cleanup()
		if strings.Contains(strings.ToLower(err.Error()), "authentication") || strings.Contains(strings.ToLower(err.Error()), "authorization") {
			return CloneResult{}, func() {}, errors.New("private repository without access")
		}
		return CloneResult{}, func() {}, err
	}

	head, err := repo.Head()
	if err != nil {
		cleanup()
		return CloneResult{}, func() {}, err
	}

	if c.maxRepoSizeBytes > 0 {
		sz, err := calcDirSize(tmpDir)
		if err != nil {
			cleanup()
			return CloneResult{}, func() {}, err
		}
		if sz > c.maxRepoSizeBytes {
			cleanup()
			return CloneResult{}, func() {}, errors.New("repository is too large (limit 200MB)")
		}
	}

	return CloneResult{Path: tmpDir, DefaultBranch: head.Name().Short()}, cleanup, nil
}

func calcDirSize(root string) (int64, error) {
	var total int64
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && d.Name() == ".git" {
			return filepath.SkipDir
		}
		if d.IsDir() {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		total += info.Size()
		return nil
	})
	if err != nil {
		return 0, err
	}
	return total, nil
}
