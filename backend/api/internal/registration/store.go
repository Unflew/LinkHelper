package registration

import (
	"context"
	"github.com/jackc/pgx/v5/pgxpool"
)

func insertUser(ctx context.Context, pool *pgxpool.Pool, email, hash string) (user, error) {
	var u user
	err := pool.QueryRow(ctx, "INSERT INTO users (email, password_hash) VALUES ($1, $2) RETURNING id, email, created_at", email, hash).Scan(&u.ID, &u.Email, &u.CreatedAt)
	return u, err
}
