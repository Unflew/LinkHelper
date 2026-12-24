package login

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
)

var ErrNotFound = errors.New("user not found")

type Store interface {
	Lookup(context.Context, string) (int64, string, error)
	CreateSession(context.Context, int64, []byte) error
}
type handler struct {
	store  Store
	verify func(string, string) bool
	secure bool
}

func New(s Store, verify func(string, string) bool, secure bool) http.Handler {
	return &handler{s, verify, secure}
}
func (h *handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", "POST")
		http.Error(w, `{"error":"method not allowed"}`, 405)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	var v struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if dec.Decode(&v) != nil || dec.Decode(&struct{}{}) != io.EOF || v.Email == "" || v.Password == "" {
		http.Error(w, `{"error":"invalid request"}`, 400)
		return
	}
	id, hash, err := h.store.Lookup(r.Context(), strings.ToLower(strings.TrimSpace(v.Email)))
	if err != nil && !errors.Is(err, ErrNotFound) {
		http.Error(w, `{"error":"internal server error"}`, 500)
		return
	}
	notFound := errors.Is(err, ErrNotFound)
	if notFound {
		hash = "$argon2id$v=19$m=19456,t=2,p=1$AAAAAAAAAAAAAAAAAAAAAA$AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"
	}
	valid := h.verify(hash, v.Password)
	if notFound || !valid {
		http.Error(w, `{"error":"invalid credentials"}`, 401)
		return
	}
	token := make([]byte, 32)
	if _, err = rand.Read(token); err != nil {
		http.Error(w, `{"error":"internal server error"}`, 500)
		return
	}
	encoded := base64.RawURLEncoding.EncodeToString(token)
	sum := sha256.Sum256([]byte(encoded))
	if err = h.store.CreateSession(r.Context(), id, sum[:]); err != nil {
		http.Error(w, `{"error":"internal server error"}`, 500)
		return
	}
	http.SetCookie(w, &http.Cookie{Name: "link_helper_session", Value: encoded, Path: "/", HttpOnly: true, Secure: h.secure, SameSite: http.SameSiteLaxMode, MaxAge: 86400 * 7})
	_ = json.NewEncoder(w).Encode(map[string]bool{"authenticated": true})
}
