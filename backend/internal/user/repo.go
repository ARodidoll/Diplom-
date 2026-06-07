package user

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/jmoiron/sqlx"
)

type Repo struct {
	db *sqlx.DB
}

func NewRepo(db *sqlx.DB) *Repo {
	return &Repo{db: db}
}

func (r *Repo) UpsertByGitHubID(ctx context.Context, githubID int64, username string, email *string, encryptedAccessToken string) (User, error) {
	var u User
	q := `
INSERT INTO users (github_id, username, email, access_token)
VALUES ($1, $2, $3, $4)
ON CONFLICT (github_id) DO UPDATE
SET username = EXCLUDED.username,
    email = EXCLUDED.email,
    access_token = EXCLUDED.access_token
RETURNING id, github_id, username, email, access_token, created_at
`
	cctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := r.db.QueryRowxContext(cctx, q, githubID, username, email, encryptedAccessToken).StructScan(&u); err != nil {
		return User{}, err
	}
	return u, nil
}

func (r *Repo) GetByID(ctx context.Context, id string) (User, error) {
	var u User
	q := `SELECT id, github_id, username, email, access_token, created_at FROM users WHERE id=$1`
	cctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	err := r.db.GetContext(cctx, &u, q, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return User{}, sql.ErrNoRows
		}
		return User{}, err
	}
	return u, nil
}
