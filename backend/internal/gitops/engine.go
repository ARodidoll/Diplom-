package gitops

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	gogit "github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/config"
	"github.com/go-git/go-git/v5/plumbing/object"
	httpauth "github.com/go-git/go-git/v5/plumbing/transport/http"
)

type Engine struct {
	BasePath   string
	RemoteURL  string
	AuthToken  string
	AuthorName string
	AuthorMail string
}

type ApplyResult struct {
	CommitHash string
	Path       string
}

func (e *Engine) Apply(ctx context.Context, projectFolder string, files map[string]string, message string) (ApplyResult, error) {
	if e.BasePath == "" {
		return ApplyResult{}, errors.New("gitops base path is required")
	}
	if e.AuthorName == "" {
		e.AuthorName = "Diplom Bot"
	}
	if e.AuthorMail == "" {
		e.AuthorMail = "bot@diplom.local"
	}

	repo, err := openOrInit(ctx, e.BasePath, e.RemoteURL, e.AuthToken)
	if err != nil {
		return ApplyResult{}, err
	}

	if e.RemoteURL != "" {
		_ = ensureRemote(repo, e.RemoteURL)
		if err := syncWithRemote(ctx, repo, e.AuthToken); err != nil {
			if isNonFastForward(err) {
				repo, err = recloneFromRemote(ctx, e.BasePath, e.RemoteURL, e.AuthToken)
				if err != nil {
					return ApplyResult{}, fmt.Errorf("gitops sync failed: %w", err)
				}
			} else {
				return ApplyResult{}, fmt.Errorf("gitops sync failed: %w", err)
			}
		}
	}

	if err := os.MkdirAll(filepath.Join(e.BasePath, projectFolder), 0o755); err != nil {
		return ApplyResult{}, err
	}

	paths := make([]string, 0, len(files))
	for filename := range files {
		paths = append(paths, filename)
	}
	sort.Strings(paths)

	for _, filename := range paths {
		full := filepath.Join(e.BasePath, projectFolder, filename)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			return ApplyResult{}, err
		}
		if err := os.WriteFile(full, []byte(files[filename]), 0o644); err != nil {
			return ApplyResult{}, err
		}
	}

	wt, err := repo.Worktree()
	if err != nil {
		return ApplyResult{}, err
	}

	if _, err := wt.Add(projectFolder); err != nil {
		return ApplyResult{}, err
	}

	commitHash, err := wt.Commit(message, &gogit.CommitOptions{
		Author: &object.Signature{
			Name:  e.AuthorName,
			Email: e.AuthorMail,
			When:  time.Now(),
		},
	})
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "empty commit") {
			return ApplyResult{CommitHash: "", Path: projectFolder}, nil
		}
		return ApplyResult{}, err
	}

	if e.RemoteURL != "" {
		po := &gogit.PushOptions{}
		if e.AuthToken != "" {
			po.Auth = &httpauth.BasicAuth{Username: "oauth2", Password: e.AuthToken}
		}
		if err := pushWithRetry(ctx, repo, po); err != nil {
			return ApplyResult{}, fmt.Errorf("gitops push failed: %w", err)
		}
	}

	return ApplyResult{CommitHash: commitHash.String(), Path: projectFolder}, nil
}

func RevertLastCommit(ctx context.Context, basePath, remoteURL, authToken string) error {
	repo, err := openOrInit(ctx, basePath, remoteURL, authToken)
	if err != nil {
		return err
	}

	if remoteURL != "" {
		_ = ensureRemote(repo, remoteURL)
		if err := syncWithRemote(ctx, repo, authToken); err != nil && !isNonFastForward(err) {
			return err
		}
	}

	wt, err := repo.Worktree()
	if err != nil {
		return err
	}

	head, err := repo.Head()
	if err != nil {
		return err
	}

	commit, err := repo.CommitObject(head.Hash())
	if err != nil {
		return err
	}
	if commit.NumParents() == 0 {
		return errors.New("cannot rollback initial commit")
	}

	parent, err := commit.Parent(0)
	if err != nil {
		return err
	}

	if err := wt.Reset(&gogit.ResetOptions{Commit: parent.Hash, Mode: gogit.HardReset}); err != nil {
		return err
	}

	if remoteURL != "" {
		po := &gogit.PushOptions{Force: true}
		if authToken != "" {
			po.Auth = &httpauth.BasicAuth{Username: "oauth2", Password: authToken}
		}
		if err := repo.PushContext(ctx, po); err != nil && !errors.Is(err, gogit.NoErrAlreadyUpToDate) {
			return fmt.Errorf("gitops rollback push failed: %w", err)
		}
	}

	return nil
}

func openOrInit(ctx context.Context, path, remoteURL, authToken string) (*gogit.Repository, error) {
	repo, err := gogit.PlainOpen(path)
	if err == nil {
		return repo, nil
	}

	if remoteURL != "" {
		opts := &gogit.CloneOptions{URL: remoteURL}
		if authToken != "" {
			opts.Auth = &httpauth.BasicAuth{Username: "oauth2", Password: authToken}
		}

		if cloned, cloneErr := gogit.PlainCloneContext(ctx, path, false, opts); cloneErr == nil {
			return cloned, nil
		}
	}

	if mkErr := os.MkdirAll(path, 0o755); mkErr != nil {
		return nil, mkErr
	}

	return gogit.PlainInit(path, false)
}

func syncWithRemote(ctx context.Context, repo *gogit.Repository, authToken string) error {
	wt, err := repo.Worktree()
	if err != nil {
		return err
	}

	pullOpts := &gogit.PullOptions{RemoteName: "origin"}
	if authToken != "" {
		pullOpts.Auth = &httpauth.BasicAuth{Username: "oauth2", Password: authToken}
	}

	err = wt.PullContext(ctx, pullOpts)
	if err == nil || errors.Is(err, gogit.NoErrAlreadyUpToDate) {
		return nil
	}

	msg := strings.ToLower(err.Error())
	if strings.Contains(msg, "already up-to-date") {
		return nil
	}

	return err
}

func recloneFromRemote(ctx context.Context, path, remoteURL, authToken string) (*gogit.Repository, error) {
	if err := os.RemoveAll(path); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}

	opts := &gogit.CloneOptions{URL: remoteURL}
	if authToken != "" {
		opts.Auth = &httpauth.BasicAuth{Username: "oauth2", Password: authToken}
	}

	return gogit.PlainCloneContext(ctx, path, false, opts)
}

func isNonFastForward(err error) bool {
	if err == nil {
		return false
	}
	s := strings.ToLower(err.Error())
	return strings.Contains(s, "non-fast-forward")
}

func ensureRemote(repo *gogit.Repository, remoteURL string) error {
	_, err := repo.Remote("origin")
	if err == nil {
		return nil
	}
	_, err = repo.CreateRemote(&config.RemoteConfig{Name: "origin", URLs: []string{remoteURL}})
	if err != nil && !strings.Contains(strings.ToLower(err.Error()), "remote already exists") {
		return err
	}
	return nil
}

func pushWithRetry(ctx context.Context, repo *gogit.Repository, opts *gogit.PushOptions) error {
	const maxAttempts = 3
	var lastErr error

	for attempt := 1; attempt <= maxAttempts; attempt++ {
		err := repo.PushContext(ctx, opts)
		if err == nil || errors.Is(err, gogit.NoErrAlreadyUpToDate) {
			return nil
		}

		lastErr = err
		if !isTransientPushError(err) || attempt == maxAttempts {
			return lastErr
		}

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Duration(attempt) * 2 * time.Second):
		}
	}

	return lastErr
}

func isTransientPushError(err error) bool {
	if err == nil {
		return false
	}
	s := strings.ToLower(err.Error())
	return strings.Contains(s, "deadline exceeded") ||
		strings.Contains(s, "context canceled") ||
		strings.Contains(s, "i/o timeout") ||
		strings.Contains(s, "timeout") ||
		strings.Contains(s, "no such host") ||
		strings.Contains(s, "temporary")
}
