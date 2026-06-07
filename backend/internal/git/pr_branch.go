package git

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	gogit "github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/config"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/object"
	httpauth "github.com/go-git/go-git/v5/plumbing/transport/http"
)

func writeAndCommitDockerfile(repoPath, content string) error {
	dockerfilePath := filepath.Join(repoPath, "Dockerfile")
	if err := os.WriteFile(dockerfilePath, []byte(content), 0o644); err != nil {
		return err
	}

	repo, err := gogit.PlainOpen(repoPath)
	if err != nil {
		return err
	}

	wt, err := repo.Worktree()
	if err != nil {
		return err
	}

	if _, err := wt.Add("Dockerfile"); err != nil {
		return err
	}

	if _, err := wt.Commit("chore: add Dockerfile for containerization", &gogit.CommitOptions{
		Author: &object.Signature{Name: "Diplom Bot", Email: "bot@diplom.local", When: time.Now()},
	}); err != nil {
		return err
	}

	return nil
}

func CreateOrUpdateDockerfileOnBranch(ctx context.Context, repoPath, accessToken, targetBranch, content string) error {
	repo, err := gogit.PlainOpen(repoPath)
	if err != nil {
		return err
	}

	wt, err := repo.Worktree()
	if err != nil {
		return err
	}

	branchRef := plumbing.NewBranchReferenceName(targetBranch)
	if err := wt.Checkout(&gogit.CheckoutOptions{Branch: branchRef}); err != nil {
		return err
	}

	if err := writeAndCommitDockerfile(repoPath, content); err != nil {
		return err
	}

	if err := repo.PushContext(ctx, &gogit.PushOptions{
		Auth: &httpauth.BasicAuth{Username: "oauth2", Password: accessToken},
		RefSpecs: []config.RefSpec{
			config.RefSpec(branchRef + ":" + branchRef),
		},
	}); err != nil {
		return err
	}

	return nil
}

func CreateDockerfileBranch(ctx context.Context, repoPath, accessToken, content string) (string, error) {
	repo, err := gogit.PlainOpen(repoPath)
	if err != nil {
		return "", err
	}

	head, err := repo.Head()
	if err != nil {
		return "", err
	}

	branchName := fmt.Sprintf("auto/dockerfile-%d", time.Now().Unix())
	branchRef := plumbing.NewBranchReferenceName(branchName)

	wt, err := repo.Worktree()
	if err != nil {
		return "", err
	}

	if err := wt.Checkout(&gogit.CheckoutOptions{
		Hash:   head.Hash(),
		Branch: branchRef,
		Create: true,
	}); err != nil {
		return "", err
	}

	if err := writeAndCommitDockerfile(repoPath, content); err != nil {
		return "", err
	}

	if err := repo.PushContext(ctx, &gogit.PushOptions{
		Auth: &httpauth.BasicAuth{Username: "oauth2", Password: accessToken},
		RefSpecs: []config.RefSpec{
			config.RefSpec(branchRef + ":" + branchRef),
		},
	}); err != nil {
		return "", err
	}

	return branchName, nil
}
