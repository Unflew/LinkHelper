package login

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"net/http"
	"time"
)

type Postgres struct{ Pool *pgxpool.Pool }

func (p Postgres) Lookup(ctx context.Context, email string) (int64, string, error) {
	var id int64
	var hash string
	err := p.Pool.QueryRow(ctx, "SELECT id, password_hash FROM users WHERE email=$1", email).Scan(&id, &hash)
	if errors.Is(err, pgx.ErrNoRows) {
		err = ErrNotFound
	}
	return id, hash, err
}
func (p Postgres) CreateSession(ctx context.Context, id int64, hash []byte) error {
	_, err := p.Pool.Exec(ctx, "INSERT INTO sessions (user_id, token_hash, expires_at) VALUES ($1,$2,$3)", id, hash, time.Now().Add(7*24*time.Hour))
	return err
}
func (p Postgres) Me(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	cookie, err := r.Cookie("link_helper_session")
	if err != nil {
		http.Error(w, `{"error":"unauthorized"}`, 401)
		return
	}
	hash := sha256.Sum256([]byte(cookie.Value))
	var id int64
	var email string
	err = p.Pool.QueryRow(r.Context(), "SELECT users.id, users.email FROM sessions JOIN users ON users.id=sessions.user_id WHERE sessions.token_hash=$1 AND sessions.expires_at > now()", hash[:]).Scan(&id, &email)
	if errors.Is(err, pgx.ErrNoRows) {
		http.Error(w, `{"error":"unauthorized"}`, 401)
		return
	}
	if err != nil {
		http.Error(w, `{"error":"internal server error"}`, 500)
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]any{"id": id, "email": email})
}
