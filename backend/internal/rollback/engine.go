package rollback

import (
	"context"
	"diplom/backend/internal/gitops"
)

type Engine struct {
	gitops *gitops.Engine
}

func NewEngine(ge *gitops.Engine) *Engine {
	return &Engine{gitops: ge}
}

func (e *Engine) Execute(ctx context.Context) error {
	return gitops.RevertLastCommit(ctx, e.gitops.BasePath, e.gitops.RemoteURL, e.gitops.AuthToken)
}
