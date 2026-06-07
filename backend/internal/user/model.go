package user

import "time"

type User struct {
	ID          string    `db:"id" json:"id"`
	GitHubID    int64     `db:"github_id" json:"-"`
	Username    string    `db:"username" json:"username"`
	Email       *string   `db:"email" json:"email"`
	AccessToken string    `db:"access_token" json:"-"`
	CreatedAt   time.Time `db:"created_at" json:"created_at"`
}
