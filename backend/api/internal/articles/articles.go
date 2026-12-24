package articles

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type handler struct{ pool *pgxpool.Pool }
type article struct {
	ID        int64     `json:"id"`
	URL       string    `json:"url"`
	Status    string    `json:"status"`
	Title     string    `json:"title"`
	Content   string    `json:"content,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

func New(pool *pgxpool.Pool) http.Handler { return &handler{pool} }
func (h *handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	cookie, err := r.Cookie("link_helper_session")
	if err != nil {
		http.Error(w, `{"error":"unauthorized"}`, 401)
		return
	}
	hash := sha256.Sum256([]byte(cookie.Value))
	var userID int64
	err = h.pool.QueryRow(r.Context(), "SELECT user_id FROM sessions WHERE token_hash=$1 AND expires_at > now()", hash[:]).Scan(&userID)
	if errors.Is(err, pgx.ErrNoRows) {
		http.Error(w, `{"error":"unauthorized"}`, 401)
		return
	}
	if err != nil {
		http.Error(w, `{"error":"internal server error"}`, 500)
		return
	}
	if strings.HasPrefix(r.URL.Path, "/articles/") {
		id, err := strconv.ParseInt(strings.TrimPrefix(r.URL.Path, "/articles/"), 10, 64)
		if err != nil || id < 1 {
			http.NotFound(w, r)
			return
		}
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", "GET")
			http.Error(w, `{"error":"method not allowed"}`, 405)
			return
		}
		var a article
		err = h.pool.QueryRow(r.Context(), "SELECT id,url,status,created_at,title,content FROM articles WHERE id=$1 AND user_id=$2 AND status='ready'", id, userID).Scan(&a.ID, &a.URL, &a.Status, &a.CreatedAt, &a.Title, &a.Content)
		if errors.Is(err, pgx.ErrNoRows) {
			http.NotFound(w, r)
			return
		}
		if err != nil {
			http.Error(w, `{"error":"internal server error"}`, 500)
			return
		}
		_ = json.NewEncoder(w).Encode(a)
		return
	}
	switch r.Method {
	case http.MethodGet:
		rows, err := h.pool.Query(r.Context(), "SELECT id,url,status,created_at,title FROM articles WHERE user_id=$1 ORDER BY created_at DESC,id DESC", userID)
		if err != nil {
			http.Error(w, `{"error":"internal server error"}`, 500)
			return
		}
		defer rows.Close()
		list := []article{}
		for rows.Next() {
			var a article
			if err = rows.Scan(&a.ID, &a.URL, &a.Status, &a.CreatedAt, &a.Title); err != nil {
				http.Error(w, `{"error":"internal server error"}`, 500)
				return
			}
			list = append(list, a)
		}
		if rows.Err() != nil {
			http.Error(w, `{"error":"internal server error"}`, 500)
			return
		}
		_ = json.NewEncoder(w).Encode(list)
	case http.MethodPost:
		if r.Header.Get("X-Requested-With") != "XMLHttpRequest" || !strings.HasPrefix(strings.ToLower(r.Header.Get("Content-Type")), "application/json") {
			http.Error(w, `{"error":"forbidden"}`, 403)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
		dec := json.NewDecoder(r.Body)
		dec.DisallowUnknownFields()
		var input struct {
			URL string `json:"url"`
		}
		if dec.Decode(&input) != nil || dec.Decode(&struct{}{}) != io.EOF || !validURL(input.URL) {
			http.Error(w, `{"error":"invalid url"}`, 400)
			return
		}
		tx, err := h.pool.Begin(r.Context())
		if err != nil {
			http.Error(w, `{"error":"internal server error"}`, 500)
			return
		}
		defer tx.Rollback(r.Context())
		var a article
		err = tx.QueryRow(r.Context(), "INSERT INTO articles (user_id,url) VALUES ($1,$2) RETURNING id,url,status,created_at", userID, input.URL).Scan(&a.ID, &a.URL, &a.Status, &a.CreatedAt)
		if err == nil {
			_, err = tx.Exec(r.Context(), "INSERT INTO article_jobs (article_id) VALUES ($1)", a.ID)
		}
		if err == nil {
			err = tx.Commit(r.Context())
		}
		if err != nil {
			http.Error(w, `{"error":"internal server error"}`, 500)
			return
		}
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(a)
	default:
		w.Header().Set("Allow", "GET, POST")
		http.Error(w, `{"error":"method not allowed"}`, 405)
	}
}
func validURL(raw string) bool {
	if strings.TrimSpace(raw) != raw || strings.ContainsAny(raw, "\r\n\t ") {
		return false
	}
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" || u.User != nil {
		return false
	}
	if port := u.Port(); port != "" {
		n, err := strconv.Atoi(port)
		if err != nil || n > 65535 {
			return false
		}
	}
	return true
}
